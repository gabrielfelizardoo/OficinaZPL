// Package backup guarda cópias de segurança da biblioteca e das preferências.
//
// Cada cópia é um pacote .zip com três arquivos:
//
//	biblioteca.json   as etiquetas e as pastas (o mesmo formato de "Exportar")
//	preferencias.json rolos, calibração, impressoras e o resto das configurações
//	indice.json       quando, por quê, versão do app e quantas etiquetas
//
// Tipos de cópia (o tipo vai no nome do arquivo):
//
//	oficinazpl-2026-12-04.zip                           a do dia (fica a última versão do dia)
//	oficinazpl-2026-12-04-181230-alteracao.zip          depois de uma alteração
//	oficinazpl-2026-12-04-181230-antes-de-importar.zip  antes de uma ação arriscada
//
// As cópias antigas do app (biblioteca-AAAA-MM-DD.json) continuam valendo para restaurar.
package backup

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/gabrielfelizardoo/oficinazpl/internal/fsx"
)

// Quantas cópias ficam de cada tipo e o teto de espaço de todas juntas.
const (
	KeepDaily   = 30
	KeepChanges = 10
	KeepSafety  = 10
	// Cópias feitas à mão (Fazer cópia agora) têm cota própria, para as automáticas não as empurrarem para fora.
	KeepManual = 20
	MaxBytes   = 500 << 20
	// Depois de uma alteração, espera este tempo antes de copiar (várias alterações seguidas viram uma cópia).
	Delay = 2 * time.Minute
	// Pasta criada dentro do segundo destino escolhido pela pessoa.
	ExtraSubdir = "OficinaZPL - copias de seguranca"
	Format      = 1
)

// Motivos de uma cópia.
const (
	Daily         = "diaria"
	Change        = "alteracao"
	Manual        = "manual"
	BeforeImport  = "antes-de-importar"
	BeforeRestore = "antes-de-restaurar"
	BeforeFolder  = "antes-de-apagar-pasta"
	Legacy        = "antiga"
)

// Index é o indice.json de um pacote.
type Index struct {
	App        string    `json:"app"`
	Format     int       `json:"formato"`
	Created    time.Time `json:"criada"`
	Reason     string    `json:"motivo"`
	AppVersion string    `json:"versaoApp"`
	Labels     int       `json:"etiquetas"`
	Folders    int       `json:"pastas"`
}

// Entry descreve uma cópia para a tela de restaurar.
type Entry struct {
	Name        string    `json:"name"`
	Path        string    `json:"path"`
	When        time.Time `json:"when"`
	Reason      string    `json:"reason"`
	Labels      int       `json:"labels"`
	Size        int64     `json:"size"`
	HasSettings bool      `json:"hasSettings"`
	Extra       bool      `json:"extra"` // está no segundo destino
}

// Manager faz as cópias. Lê os arquivos do disco (nunca a memória do app), então pode
// rodar ao mesmo tempo que a biblioteca grava.
type Manager struct {
	mu      sync.Mutex
	dataDir string
	dir     string
	version string
	extra   string // segundo destino ("" = nenhum)
	machine string // subpasta deste computador no segundo destino
	timer   *time.Timer
	pending bool
	now     func() time.Time
	limit   int64 // teto de espaço (MaxBytes; menor nos testes)

	// Situação mostrada na tela.
	lastExtraErr string
	lastExtraOK  time.Time
	trimmed      int // cópias apagadas pelo teto de espaço na última limpeza
}

func New(dataDir, appVersion string) *Manager {
	return &Manager{dataDir: dataDir, dir: filepath.Join(dataDir, "copias-de-seguranca"), version: appVersion, machine: machineName(), now: time.Now, limit: MaxBytes}
}

// machineName é o nome da subpasta deste computador no segundo destino: dois computadores
// que usam a mesma pasta da nuvem não gravam um por cima da cópia do outro.
func machineName() string {
	h, _ := os.Hostname()
	var b strings.Builder
	for _, r := range h {
		switch {
		case r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r)), r == '-', r == '_':
			b.WriteRune(r)
		case r == '.':
			goto fim // só o nome curto (sem domínio)
		}
		if b.Len() >= 40 {
			break
		}
	}
fim:
	if b.Len() == 0 {
		return "este-computador"
	}
	return b.String()
}

// Dir é a pasta das cópias locais.
func (m *Manager) Dir() string { return m.dir }

// SetExtra define o segundo destino (pasta escolhida pela pessoa; "" desliga).
func (m *Manager) SetExtra(dir string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.extra = strings.TrimSpace(dir)
	m.lastExtraErr, m.lastExtraOK = "", time.Time{}
}

// ExtraDir é a pasta onde as cópias vão dentro do segundo destino.
func (m *Manager) ExtraDir() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.extraDirLocked()
}

func (m *Manager) extraDirLocked() string {
	if m.extra == "" {
		return ""
	}
	return filepath.Join(m.extra, ExtraSubdir, m.machine)
}

// extraDirsLocked são as pastas do segundo destino onde procurar cópias para restaurar:
// a de cada computador e a pasta de cima (cópias de versões anteriores do app).
func (m *Manager) extraDirsLocked() []string {
	if m.extra == "" {
		return nil
	}
	root := filepath.Join(m.extra, ExtraSubdir)
	dirs := []string{root}
	entries, _ := os.ReadDir(root)
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, filepath.Join(root, e.Name()))
		}
	}
	return dirs
}

// Changed avisa que algo mudou. A cópia sai depois de Delay, juntando as mudanças desse tempo.
func (m *Manager) Changed() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pending = true
	if m.timer == nil {
		m.timer = time.AfterFunc(Delay, func() { _, _ = m.Flush() })
	}
}

// Flush faz agora a cópia de uma alteração pendente (ao fechar o app, por exemplo).
func (m *Manager) Flush() (Entry, error) {
	m.mu.Lock()
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
	if !m.pending {
		m.mu.Unlock()
		return Entry{}, nil
	}
	m.pending = false
	m.mu.Unlock()
	return m.Snapshot(Change)
}

// EnsureDaily faz a cópia do dia se ela ainda não existe (ao abrir o app).
func (m *Manager) EnsureDaily() {
	if _, err := os.Stat(m.dailyPath(m.dir)); err == nil {
		return
	}
	_, _ = m.Snapshot(Daily)
}

func (m *Manager) dailyPath(dir string) string {
	return filepath.Join(dir, "oficinazpl-"+m.now().Format("2006-01-02")+".zip")
}

// ErrEmpty: não há biblioteca nem preferências em disco, então não há o que copiar.
var ErrEmpty = errors.New("ainda não há nada para copiar")

// Snapshot grava um pacote agora. Toda cópia também atualiza a cópia do dia (local e no segundo destino).
func (m *Manager) Snapshot(reason string) (Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, idx, err := m.packLocked(reason)
	if err != nil {
		return Entry{}, err
	}
	if err := fsx.PrivateDir(m.dir); err != nil {
		return Entry{}, err
	}
	daily := m.dailyPath(m.dir)
	path := daily
	if reason != Daily {
		path = filepath.Join(m.dir, fmt.Sprintf("oficinazpl-%s-%s.zip", idx.Created.Format("2006-01-02-150405"), reason))
		if _, err := os.Stat(path); err == nil { // duas cópias no mesmo segundo
			path = strings.TrimSuffix(path, ".zip") + "-2.zip"
		}
		if err := writeAtomic(path, data); err != nil {
			return Entry{}, err
		}
	}
	// A cópia do dia guarda o estado mais novo do dia. As "antes de" guardam o estado anterior a
	// uma ação, que é o que está em disco agora, então também servem para atualizar a do dia.
	if err := writeAtomic(daily, data); err != nil && reason == Daily {
		return Entry{}, err
	}
	m.copyExtraLocked(data)
	m.pruneLocked()
	e := Entry{Name: filepath.Base(path), Path: path, When: idx.Created, Reason: reason, Labels: idx.Labels, HasSettings: true}
	if st, err := os.Stat(path); err == nil {
		e.Size = st.Size()
	}
	return e, nil
}

// copyExtraLocked grava a cópia do dia no segundo destino. Se a pasta sumiu (pen drive fora,
// nuvem desconectada), guarda o erro para a tela e tenta de novo na próxima cópia.
func (m *Manager) copyExtraLocked(data []byte) {
	dir := m.extraDirLocked()
	if dir == "" {
		return
	}
	if _, err := os.Stat(m.extra); err != nil {
		m.lastExtraErr = "a pasta não está disponível (pen drive desconectado ou nuvem fora do ar?)"
		return
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		m.lastExtraErr = "não consegui criar a pasta das cópias lá: " + err.Error()
		return
	}
	if err := writeAtomic(m.dailyPath(dir), data); err != nil {
		m.lastExtraErr = "não consegui gravar lá: " + err.Error()
		return
	}
	m.lastExtraErr, m.lastExtraOK = "", m.now()
	files, _ := filepath.Glob(filepath.Join(dir, "oficinazpl-????-??-??.zip"))
	sort.Strings(files)
	for len(files) > KeepDaily {
		_ = os.Remove(files[0])
		files = files[1:]
	}
}

// packLocked monta o .zip com o que está em disco agora.
func (m *Manager) packLocked(reason string) ([]byte, Index, error) {
	lib, libErr := os.ReadFile(filepath.Join(m.dataDir, "biblioteca.json"))
	prefs, prefErr := os.ReadFile(filepath.Join(m.dataDir, "preferencias.json"))
	idx := Index{App: "OficinaZPL", Format: Format, Created: m.now(), Reason: reason, AppVersion: m.version}
	if libErr == nil {
		n, f, err := CountLibrary(lib)
		if err != nil {
			// Biblioteca estragada: não grava por cima das cópias boas.
			return nil, idx, fmt.Errorf("a biblioteca em disco não está legível: %w", err)
		}
		idx.Labels, idx.Folders = n, f
	}
	if libErr != nil && prefErr != nil {
		return nil, idx, ErrEmpty
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, data []byte) error {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: idx.Created})
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}
	ij, _ := json.MarshalIndent(idx, "", "  ")
	if err := add("indice.json", ij); err != nil {
		return nil, idx, err
	}
	if libErr == nil {
		if err := add("biblioteca.json", lib); err != nil {
			return nil, idx, err
		}
	}
	if prefErr == nil {
		if clean, err := withoutSecrets(prefs); err == nil {
			if err := add("preferencias.json", clean); err != nil {
				return nil, idx, err
			}
		}
	}
	if err := zw.Close(); err != nil {
		return nil, idx, err
	}
	return buf.Bytes(), idx, nil
}

// SecretSettings são os campos de preferencias.json que nunca vão para uma cópia
// (a cópia pode ir para a nuvem ou para um pen drive). Restaurar também não os traz.
var SecretSettings = []string{"serverPin"}

// withoutSecrets tira de preferencias.json os campos de SecretSettings.
func withoutSecrets(prefs []byte) ([]byte, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(prefs, &m); err != nil {
		return nil, err
	}
	for _, k := range SecretSettings {
		delete(m, k)
	}
	return json.MarshalIndent(m, "", "  ")
}

// CountLibrary confere se o conteúdo é uma biblioteca da OficinaZPL e conta etiquetas e pastas.
func CountLibrary(data []byte) (labels, folders int, err error) {
	var f struct {
		App     string            `json:"app"`
		Items   []json.RawMessage `json:"items"`
		Folders []string          `json:"folders"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return 0, 0, err
	}
	if f.App != "OficinaZPL" {
		return 0, 0, errors.New("não é uma biblioteca da OficinaZPL")
	}
	return len(f.Items), len(f.Folders), nil
}

// kind diz o tipo de cópia pelo nome do arquivo ("" = não é uma cópia).
func kind(name string) string {
	switch {
	case strings.HasPrefix(name, "biblioteca-") && strings.HasSuffix(name, ".json"):
		// Só cópia antiga se depois do prefixo vier a data (com ou sem a hora) e nada mais.
		// Assim a biblioteca exportada ("biblioteca-oficinazpl.json") não é apagada.
		if legacyStamp(strings.TrimSuffix(strings.TrimPrefix(name, "biblioteca-"), ".json")) {
			return Legacy
		}
		return ""
	case !strings.HasPrefix(name, "oficinazpl-") || !strings.HasSuffix(name, ".zip"):
		return ""
	}
	rest := strings.TrimSuffix(strings.TrimPrefix(name, "oficinazpl-"), ".zip")
	if len(rest) == len("2006-01-02") {
		return Daily
	}
	if len(rest) > len("2006-01-02-150405-") { // 2006-01-02-150405-motivo[-2]
		return strings.TrimSuffix(rest[len("2006-01-02-150405-"):], "-2")
	}
	return ""
}

// legacyStamp diz se s é exatamente AAAA-MM-DD ou AAAA-MM-DD-HHMMSS.
func legacyStamp(s string) bool {
	switch len(s) {
	case len("2006-01-02"):
		_, err := time.ParseInLocation("2006-01-02", s, time.Local)
		return err == nil
	case len("2006-01-02-150405"):
		_, err := time.ParseInLocation("2006-01-02-150405", s, time.Local)
		return err == nil
	}
	return false
}

// whenFromName lê a data/hora do nome do arquivo.
func whenFromName(name string) time.Time {
	s := strings.TrimPrefix(strings.TrimPrefix(name, "oficinazpl-"), "biblioteca-")
	if len(s) >= len("2006-01-02-150405") {
		if t, err := time.ParseInLocation("2006-01-02-150405", s[:len("2006-01-02-150405")], time.Local); err == nil {
			return t
		}
	}
	if len(s) >= len("2006-01-02") {
		if t, err := time.ParseInLocation("2006-01-02", s[:10], time.Local); err == nil {
			return t
		}
	}
	return time.Time{}
}

func (m *Manager) files(dir string) []string {
	if dir == "" {
		return nil
	}
	var out []string
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !e.IsDir() && kind(e.Name()) != "" {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

// pruneLocked apaga as cópias além do limite de cada tipo e, se passar do teto de espaço,
// as mais antigas (nunca a mais nova de todas).
func (m *Manager) pruneLocked() {
	groups := map[string][]string{}
	for _, f := range m.files(m.dir) {
		switch kind(filepath.Base(f)) {
		case Daily, Legacy:
			groups[Daily] = append(groups[Daily], f)
		case Change:
			groups[Change] = append(groups[Change], f)
		case Manual:
			groups[Manual] = append(groups[Manual], f)
		default:
			groups["antes"] = append(groups["antes"], f)
		}
	}
	keep := map[string]int{Daily: KeepDaily, Change: KeepChanges, Manual: KeepManual, "antes": KeepSafety}
	for g, files := range groups {
		sortByTime(files)
		for len(files) > keep[g] {
			_ = os.Remove(files[0])
			files = files[1:]
		}
	}
	all := m.files(m.dir)
	sortByTime(all)
	var total int64
	sizes := make(map[string]int64, len(all))
	for _, f := range all {
		if st, err := os.Stat(f); err == nil {
			sizes[f] = st.Size()
			total += st.Size()
		}
	}
	// Pelo teto de espaço: primeiro as automáticas (das mais antigas), depois as "antes de",
	// e só por último as feitas à mão. A mais nova de todas nunca sai.
	var order []string
	if len(all) > 0 {
		order = append(order, all[:len(all)-1]...)
	}
	sort.SliceStable(order, func(i, j int) bool {
		return trimRank(order[i]) < trimRank(order[j])
	})
	m.trimmed = 0
	for _, f := range order {
		if total <= m.limit {
			break
		}
		if os.Remove(f) == nil {
			total -= sizes[f]
			m.trimmed++
		}
	}
}

// trimRank diz a ordem de apagar pelo teto de espaço (menor sai primeiro).
func trimRank(path string) int {
	switch kind(filepath.Base(path)) {
	case Change:
		return 0
	case Daily, Legacy:
		return 1
	case Manual:
		return 3
	}
	return 2
}

// sortByTime põe da mais antiga para a mais nova. No mesmo dia, a cópia do dia (sem hora)
// fica por último, porque guarda a versão final do dia.
func sortByTime(files []string) {
	sort.SliceStable(files, func(i, j int) bool {
		a, b := filepath.Base(files[i]), filepath.Base(files[j])
		ta, tb := whenFromName(a), whenFromName(b)
		da, db := ta.Format("2006-01-02"), tb.Format("2006-01-02")
		if da != db {
			return da < db
		}
		ka, kb := kind(a) == Daily, kind(b) == Daily
		if ka != kb {
			return kb
		}
		return ta.Before(tb)
	})
}

// List devolve as cópias (locais e do segundo destino), da mais nova para a mais antiga.
func (m *Manager) List() []Entry {
	m.mu.Lock()
	extraDirs := m.extraDirsLocked()
	m.mu.Unlock()
	var out []Entry
	add := func(dir string, extra bool) {
		for _, f := range m.files(dir) {
			if e, err := Inspect(f); err == nil {
				e.Extra = extra
				out = append(out, e)
			}
		}
	}
	add(m.dir, false)
	for _, d := range extraDirs {
		add(d, true)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].When.After(out[j].When) })
	return dedupe(out)
}

// dedupe esconde cópias iguais: cada alteração grava a cópia "depois de uma mudança" e atualiza a
// do dia com o mesmo conteúdo (e a do segundo destino também). Fica uma só, a mais útil de mostrar.
func dedupe(list []Entry) []Entry {
	rank := func(e Entry) int {
		switch {
		case e.Extra:
			return 2
		case e.Reason == Daily:
			return 1
		}
		return 0
	}
	type key struct {
		sec    int64
		labels int
	}
	best := map[key]int{}
	var out []Entry
	for _, e := range list {
		k := key{e.When.Unix(), e.Labels}
		if i, ok := best[k]; ok {
			if rank(e) < rank(out[i]) {
				out[i] = e
			}
			continue
		}
		best[k] = len(out)
		out = append(out, e)
	}
	return out
}

// Inspect lê o resumo de uma cópia (pacote .zip ou biblioteca .json antiga/exportada).
func Inspect(path string) (Entry, error) {
	st, err := os.Stat(path)
	if err != nil {
		return Entry{}, err
	}
	name := filepath.Base(path)
	e := Entry{Name: name, Path: path, Size: st.Size(), Reason: kind(name), When: whenFromName(name)}
	if e.When.IsZero() || e.Reason == Legacy {
		e.When = st.ModTime()
	}
	idx, hasSettings, err := peek(path)
	if err != nil {
		return Entry{}, err
	}
	// A data de dentro do arquivo só vale se não estiver no futuro: uma cópia com data
	// inventada não pode aparecer no topo da lista como a mais nova.
	if !idx.Created.IsZero() && idx.Created.Before(time.Now().Add(24*time.Hour)) {
		e.When = idx.Created
	}
	if e.When.After(time.Now().Add(24 * time.Hour)) {
		e.When = st.ModTime()
	}
	if idx.Reason != "" {
		e.Reason = idx.Reason
	}
	e.Labels = idx.Labels
	e.HasSettings = hasSettings
	return e, nil
}

// peek lê só o resumo de uma cópia, sem abrir a biblioteca inteira (a lista de cópias
// abre rápido e sem gastar memória, mesmo com cópias grandes ou estragadas).
func peek(path string) (Index, bool, error) {
	if strings.EqualFold(filepath.Ext(path), ".json") {
		p, err := Open(path)
		return p.Index, false, err
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		return Index{}, false, errors.New("este arquivo não é uma cópia da OficinaZPL (ou está estragado)")
	}
	defer zr.Close()
	if err := checkNames(zr.File); err != nil {
		return Index{}, false, err
	}
	var idx Index
	var hasLib, hasSettings bool
	for _, f := range zr.File {
		switch f.Name {
		case "indice.json":
			data, err := readZipFile(f, maxIndex)
			if err != nil || json.Unmarshal(data, &idx) != nil {
				return idx, false, errors.New("a cópia está estragada (indice.json)")
			}
		case "biblioteca.json":
			hasLib = true
		case "preferencias.json":
			hasSettings = true
		}
	}
	switch {
	case idx.App != "OficinaZPL":
		return idx, false, errors.New("este arquivo não é uma cópia da OficinaZPL")
	case !hasLib && !hasSettings:
		return idx, false, errors.New("a cópia está vazia")
	}
	return idx, hasSettings, nil
}

// checkNames recusa pacotes com arquivos demais ou com o mesmo nome repetido.
func checkNames(files []*zip.File) error {
	if len(files) > maxZipFiles {
		return errors.New("a cópia está estragada (arquivos demais dentro dela)")
	}
	seen := map[string]bool{}
	for _, f := range files {
		if seen[f.Name] {
			return fmt.Errorf("a cópia está estragada (%s repetido)", f.Name)
		}
		seen[f.Name] = true
	}
	return nil
}

// Package é o conteúdo de uma cópia aberta.
type Package struct {
	Index    Index
	Library  []byte // nil se a cópia não tem biblioteca
	Settings []byte // nil se a cópia não tem preferências (cópias antigas e exportações)
}

// Open lê uma cópia: pacote .zip ou biblioteca .json (cópias antigas e arquivos exportados).
func Open(path string) (Package, error) {
	var p Package
	if strings.EqualFold(filepath.Ext(path), ".json") {
		if st, err := os.Stat(path); err == nil && st.Size() > maxLibrary {
			return p, errors.New("este arquivo é grande demais para ser uma biblioteca da OficinaZPL")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return p, err
		}
		n, f, err := CountLibrary(data)
		if err != nil {
			return p, errors.New("este arquivo não é uma biblioteca da OficinaZPL")
		}
		p.Library = data
		p.Index = Index{App: "OficinaZPL", Reason: Legacy, Labels: n, Folders: f}
		return p, nil
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		return p, errors.New("este arquivo não é uma cópia da OficinaZPL (ou está estragado)")
	}
	defer zr.Close()
	if err := checkNames(zr.File); err != nil {
		return p, err
	}
	for _, f := range zr.File {
		limit := int64(maxSmall)
		switch f.Name {
		case "indice.json":
			limit = maxIndex
		case "biblioteca.json":
			limit = maxLibrary
		case "preferencias.json":
		default:
			continue
		}
		data, err := readZipFile(f, limit)
		if err != nil {
			return p, fmt.Errorf("a cópia está estragada (%s)", f.Name)
		}
		switch f.Name {
		case "indice.json":
			_ = json.Unmarshal(data, &p.Index)
		case "biblioteca.json":
			if _, _, err := CountLibrary(data); err != nil {
				return p, errors.New("a biblioteca dentro da cópia está estragada")
			}
			p.Library = data
		case "preferencias.json":
			if !json.Valid(data) {
				return p, errors.New("as preferências dentro da cópia estão estragadas")
			}
			p.Settings = data
		}
	}
	if p.Index.App != "OficinaZPL" {
		return p, errors.New("este arquivo não é uma cópia da OficinaZPL")
	}
	if p.Index.Format > Format {
		return p, errors.New("esta cópia foi feita por uma versão mais nova do app; atualize o app para restaurar")
	}
	if p.Library == nil && p.Settings == nil {
		return p, errors.New("a cópia está vazia")
	}
	return p, nil
}

// Tamanho máximo de cada arquivo dentro de uma cópia, já descompactado. A biblioteca pode
// ser grande (logos e imagens), mas nada além disso é lido para a memória.
const (
	maxLibrary  = 256 << 20
	maxSmall    = 4 << 20 // preferencias.json
	maxIndex    = 64 << 10
	maxZipFiles = 32
)

// readZipFile lê um arquivo do pacote sem passar de limit bytes, conte o cabeçalho o que contar.
func readZipFile(f *zip.File, limit int64) ([]byte, error) {
	if f.UncompressedSize64 > uint64(limit) {
		return nil, errors.New("arquivo grande demais")
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("arquivo grande demais")
	}
	return data, nil
}

// LatestLibrary devolve a biblioteca da cópia mais nova que esteja legível (para recuperar
// um arquivo estragado ao abrir o app) e o nome da cópia.
func LatestLibrary(dataDir string) ([]byte, string) {
	m := New(dataDir, "")
	for _, e := range m.List() {
		if p, err := Open(e.Path); err == nil && p.Library != nil {
			return p.Library, e.Name
		}
	}
	return nil, ""
}

// LatestSettings devolve as preferências da cópia mais nova que tenha um preferencias.json válido
// (para recuperar preferências estragadas ao abrir o app) e o nome da cópia.
func LatestSettings(dataDir string) ([]byte, string) {
	m := New(dataDir, "")
	for _, e := range m.List() {
		if data := settingsFrom(e.Path); data != nil {
			return data, e.Name
		}
	}
	return nil, ""
}

// settingsFrom lê só o preferencias.json de um pacote .zip (nil se não houver um válido).
func settingsFrom(path string) []byte {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil
	}
	defer zr.Close()
	if checkNames(zr.File) != nil {
		return nil
	}
	for _, f := range zr.File {
		if f.Name != "preferencias.json" {
			continue
		}
		data, err := readZipFile(f, maxSmall)
		if err == nil && len(bytes.TrimSpace(data)) > 0 && json.Valid(data) {
			return data
		}
	}
	return nil
}

// Status resume a situação para a tela.
type Status struct {
	Dir        string    `json:"dir"`
	Count      int       `json:"count"`
	TotalBytes int64     `json:"totalBytes"`
	LimitBytes int64     `json:"limitBytes"`
	Last       time.Time `json:"last"`
	Pending    bool      `json:"pending"`
	ExtraDir   string    `json:"extraDir"`
	ExtraOK    time.Time `json:"extraOK"`
	ExtraError string    `json:"extraError"`
	Trimmed    int       `json:"trimmed"`
}

func (m *Manager) Status() Status {
	files := m.files(m.dir)
	m.mu.Lock()
	defer m.mu.Unlock()
	s := Status{Dir: m.dir, Count: len(files), Pending: m.pending, ExtraDir: m.extraDirLocked(),
		ExtraOK: m.lastExtraOK, ExtraError: m.lastExtraErr, Trimmed: m.trimmed, LimitBytes: m.limit}
	for _, f := range files {
		if st, err := os.Stat(f); err == nil {
			s.TotalBytes += st.Size()
			if st.ModTime().After(s.Last) {
				s.Last = st.ModTime()
			}
		}
	}
	return s
}

func writeAtomic(path string, data []byte) error {
	return fsx.WriteAtomic(path, data, 0o600)
}
