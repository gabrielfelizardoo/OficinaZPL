// Package library guarda etiquetas usadas com frequência (produtos, avisos), com nome e tags.
package library

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gabrielfelizardoo/oficinazpl/internal/backup"
	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/fsx"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Item é uma etiqueta salva (sempre uma etiqueta individual, já separada da coluna).
type Item struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Tags     []string `json:"tags"`
	Raw      string   `json:"zpl"`
	Key      string   `json:"key"`
	WidthMM  float64  `json:"widthMM"`
	HeightMM float64  `json:"heightMM"`
	// Formato do rolo de onde a etiqueta veio (usado quando o tamanho está em "automático").
	Columns   int       `json:"columns"`
	PitchMM   float64   `json:"pitchMM"`
	CreatedAt time.Time `json:"createdAt"`
	// Design existe quando a etiqueta foi feita no Criador (pode ter variáveis).
	Design *designer.Design `json:"design,omitempty"`
	// LastSeq guarda o último {{seq}} impresso, para continuar a numeração.
	LastSeq int `json:"lastSeq,omitempty"`
	// Folder é a pasta da etiqueta, com subpastas separadas por "/" (vazio = sem pasta).
	Folder string `json:"folder,omitempty"`
}

// keyFor calcula a chave de duplicidade. Etiquetas do Criador usam o modelo com as variáveis escritas.
func keyFor(it Item) string {
	if it.Design != nil {
		tpl, _ := designer.Generate(*it.Design, designer.Values{Template: true})
		return zpl.ContentKey(tpl)
	}
	return zpl.ContentKey(it.Raw)
}

func fromDesign(it *Item, d designer.Design) {
	dc := d
	dc.Elements = append([]designer.Element(nil), d.Elements...)
	dc.CleanIDs()
	it.Design = &dc
	it.Raw, _ = designer.Generate(d, designer.Sample(d, designer.Values{}))
	it.WidthMM, it.HeightMM = d.WidthMM, d.HeightMM
	sz := d.Size()
	it.Columns, it.PitchMM = sz.Columns, sz.PitchMM
	it.Key = keyFor(*it)
}

// AddDesign salva uma etiqueta feita no Criador.
func (l *Library) AddDesign(name string, tags []string, d designer.Design) (Item, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Item{}, errors.New("dê um nome para a etiqueta")
	}
	it := Item{ID: newID(), Name: name, Tags: CleanTags(tags), CreatedAt: time.Now()}
	fromDesign(&it, d)
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.antesDeMudarLocked(); err != nil {
		return Item{}, err
	}
	if ex, ok := l.findByKeyLocked(it.Key); ok {
		return Item{}, ErrDuplicate{Existing: ex}
	}
	items, folders := l.copiaLocked()
	l.items = append(l.items, it)
	return it, l.gravaOuDesfazLocked(items, folders)
}

// UpdateDesign troca o desenho, o nome e as tags de uma etiqueta do Criador.
func (l *Library) UpdateDesign(id, name string, tags []string, d designer.Design) (Item, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Item{}, errors.New("o nome não pode ficar vazio")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.antesDeMudarLocked(); err != nil {
		return Item{}, err
	}
	for i := range l.items {
		if l.items[i].ID != id {
			continue
		}
		it := l.items[i]
		fromDesign(&it, d)
		for _, o := range l.items {
			if o.Key == it.Key && o.ID != id {
				return Item{}, ErrDuplicate{Existing: o}
			}
		}
		it.Name, it.Tags = name, CleanTags(tags)
		items, folders := l.copiaLocked()
		l.items[i] = it
		return it, l.gravaOuDesfazLocked(items, folders)
	}
	return Item{}, errors.New("etiqueta não encontrada")
}

// SetLastSeq guarda o último número sequencial usado. Só sobe: refazer uma etiqueta antiga
// não pode fazer a próxima numeração voltar (para voltar de propósito, use ResetSeq).
func (l *Library) SetLastSeq(id string, n int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.items {
		if l.items[i].ID == id {
			if n > l.items[i].LastSeq {
				l.items[i].LastSeq = n
				_ = l.saveLocked()
			}
			return
		}
	}
}

// ResetSeq grava exatamente o último número usado, inclusive um número menor (ou 0: a próxima é 1).
func (l *Library) ResetSeq(id string, last int) error {
	if last < 0 {
		return errors.New("o número não pode ser negativo")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.items {
		if l.items[i].ID != id {
			continue
		}
		antes := l.items[i].LastSeq
		l.items[i].LastSeq = last
		if err := l.saveLocked(); err != nil {
			// A gravação pode ter relido o disco e mudado a ordem: procura pelo ID de novo.
			for j := range l.items {
				if l.items[j].ID == id {
					l.items[j].LastSeq = antes
				}
			}
			return err
		}
		return nil
	}
	return errors.New("etiqueta não encontrada")
}

// ErrDuplicate é devolvido ao tentar salvar uma etiqueta que já existe.
type ErrDuplicate struct{ Existing Item }

func (e ErrDuplicate) Error() string {
	return fmt.Sprintf("esta etiqueta já está salva como %q", e.Existing.Name)
}

// Library é a coleção salva em disco.
type Library struct {
	mu    sync.Mutex
	path  string
	items []Item
	// folders guarda as pastas criadas, inclusive as vazias.
	folders []string
	// Recovered explica o que aconteceu quando o arquivo estava estragado e foi recuperado de uma cópia.
	Recovered string
	// Fresh indica que a biblioteca ainda não existia (primeira vez que o app abre).
	Fresh bool
	// blocked: o arquivo existe mas não pôde ser lido ao abrir. Antes de gravar, tenta ler de novo
	// e junta o que está no disco (ver saveLocked).
	blocked bool
	// onSave é avisado depois de cada gravação.
	onSave func()
}

// Formato do arquivo (o mesmo usado para exportar e importar).
type fileFormat struct {
	App     string   `json:"app"`
	Version int      `json:"version"`
	Items   []Item   `json:"items"`
	Folders []string `json:"folders,omitempty"`
}

// readFile e retryPause existem para os testes simularem leitura que falha.
var (
	readFile   = os.ReadFile
	retryPause = 150 * time.Millisecond
)

// readRetry tenta ler de novo algumas vezes: antivírus ou outro programa podem segurar o arquivo por um instante.
func readRetry(path string) ([]byte, error) {
	var data []byte
	var err error
	for i := 0; i < 3; i++ {
		if i > 0 {
			time.Sleep(retryPause)
		}
		if data, err = readFile(path); err == nil || errors.Is(err, os.ErrNotExist) {
			return data, err
		}
	}
	return nil, err
}

// Open carrega a biblioteca da pasta indicada. Se o arquivo estiver estragado, ele é guardado
// à parte (nunca sobrescrito) e a biblioteca volta da cópia de segurança mais recente.
// Se o arquivo existe mas não pode ser lido, a biblioteca fica bloqueada: nada é gravado por cima.
func Open(dir string) *Library {
	l := &Library{path: filepath.Join(dir, "biblioteca.json")}
	data, err := readRetry(l.path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		l.Fresh = true
	case err != nil:
		l.blocked = true
		l.Recovered = "não consegui ler a biblioteca: " + fsx.Reason(err) + ". Ela não será gravada por cima até o app conseguir lê-la."
	default:
		if items, perr := parse(data); perr == nil {
			l.items = items
			l.folders = parseFolders(data)
		} else {
			bad := filepath.Join(dir, "biblioteca-estragada-"+time.Now().Format("2006-01-02-150405")+".json")
			_ = os.Rename(l.path, bad)
			l.Recovered = "o arquivo da biblioteca estava estragado e foi guardado como " + filepath.Base(bad) + "."
			if data, from := backup.LatestLibrary(dir); from != "" {
				if items, err := parse(data); err == nil {
					l.items = items
					l.folders = parseFolders(data)
					l.Recovered += " As etiquetas foram recuperadas da cópia " + from + "."
					_ = l.saveLocked()
				}
			}
		}
	}
	return l
}

func parse(data []byte) ([]Item, error) {
	var f fileFormat
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	if f.App != "OficinaZPL" {
		return nil, errors.New("arquivo não é da OficinaZPL")
	}
	cleanIDs(f.Items)
	rekeyAll(f.Items)
	return f.Items, nil
}

// rekeyAll recalcula as chaves: as salvas em disco podem ter sido feitas por uma versão antiga,
// com outra regra de comparação. O arquivo não é regravado só por isso.
func rekeyAll(items []Item) {
	for i := range items {
		items[i].Key = keyFor(items[i])
	}
}

// cleanIDs garante que os IDs vindos do disco ou de uma cópia sejam seguros para a janela
// do app (só letras, números, "_" e "-") e não se repitam. Os inválidos ganham ID novo.
func cleanIDs(items []Item) {
	seen := make(map[string]bool, len(items))
	for i := range items {
		if !designer.ValidID(items[i].ID) || seen[items[i].ID] {
			items[i].ID = newID()
		}
		seen[items[i].ID] = true
		if items[i].Design != nil {
			items[i].Design.CleanIDs()
		}
	}
}

// SetOnSave registra quem deve saber que a biblioteca foi gravada (as cópias de segurança).
func (l *Library) SetOnSave(fn func()) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.onSave = fn
}

var errNaoLida = errors.New("a biblioteca não pôde ser lida ao abrir o app; para não apagar as etiquetas, nada foi gravado. Feche o app, confira a pasta e abra de novo")

func (l *Library) saveLocked() error {
	if l.blocked {
		// Antes de gravar por cima, lê o disco de novo: se não der, não grava nada.
		if err := l.juntaDoDiscoLocked(); err != nil {
			return errNaoLida
		}
	}
	data, err := json.MarshalIndent(fileFormat{App: "OficinaZPL", Version: 1, Items: l.items, Folders: l.folders}, "", "  ")
	if err != nil {
		return err
	}
	if err := fsx.WriteAtomic(l.path, data, 0o600); err != nil {
		return err
	}
	l.blocked = false
	if l.onSave != nil {
		l.onSave()
	}
	return nil
}

// antesDeMudarLocked: numa biblioteca bloqueada, relê o disco antes de conferir duplicatas, para a
// etiqueta nova ser comparada com o que já está salvo (senão a junção no salvar a descartaria).
func (l *Library) antesDeMudarLocked() error {
	if !l.blocked {
		return nil
	}
	if err := l.juntaDoDiscoLocked(); err != nil {
		return errNaoLida
	}
	return nil
}

// juntaDoDiscoLocked relê a biblioteca bloqueada e põe nela as etiquetas desta sessão que não
// existem no disco (pela chave). Se o arquivo sumiu, não há o que juntar.
func (l *Library) juntaDoDiscoLocked() error {
	data, err := readRetry(l.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	disco, err := parse(data)
	if err != nil {
		return err
	}
	sessao, pastas := l.items, l.folders
	l.items = disco
	for _, it := range sessao {
		if _, ok := l.findByKeyLocked(it.Key); !ok {
			l.items = append(l.items, it)
		}
	}
	l.folders = parseFolders(data)
	for _, f := range pastas {
		l.addFolderLocked(f)
	}
	for _, it := range l.items {
		if it.Folder != "" {
			l.addFolderLocked(it.Folder)
		}
	}
	return nil
}

// copiaLocked guarda o estado atual, para desfazer a mudança se a gravação falhar.
func (l *Library) copiaLocked() ([]Item, []string) {
	return append([]Item{}, l.items...), append([]string{}, l.folders...)
}

// gravaOuDesfazLocked grava. Se falhar, a memória volta ao que era antes (o disco ficou como estava).
func (l *Library) gravaOuDesfazLocked(items []Item, folders []string) error {
	if err := l.saveLocked(); err != nil {
		l.items, l.folders = items, folders
		return err
	}
	return nil
}

// Items devolve as etiquetas em ordem alfabética.
func (l *Library) Items() []Item {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := append([]Item{}, l.items...)
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// Get busca pelo id.
func (l *Library) Get(id string) (Item, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, it := range l.items {
		if it.ID == id {
			return it, true
		}
	}
	return Item{}, false
}

// FindByKey diz se já existe uma etiqueta com o mesmo conteúdo.
func (l *Library) FindByKey(key string) (Item, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.findByKeyLocked(key)
}

func (l *Library) findByKeyLocked(key string) (Item, bool) {
	for _, it := range l.items {
		if it.Key == key {
			return it, true
		}
	}
	// Etiqueta de 2+ colunas guardada como a linha inteira: compara também com cada coluna,
	// senão a mesma etiqueta aberta de um arquivo (já separada) parece nova.
	for _, it := range l.items {
		for _, k := range columnKeys(it) {
			if k == key {
				return it, true
			}
		}
	}
	return Item{}, false
}

// columnKeys devolve a chave de cada coluna de uma etiqueta guardada como linha de 2+ colunas.
// As chaves dependem só do conteúdo, então ficam guardadas pela chave da linha.
var colKeyCache sync.Map // string -> []string

func columnKeys(it Item) []string {
	if it.Columns < 2 || it.Design != nil {
		return nil
	}
	pitch := it.PitchMM
	if pitch <= 0 {
		pitch = it.WidthMM
	}
	cacheKey := fmt.Sprintf("%s|%d|%.2f", it.Key, it.Columns, pitch)
	if v, ok := colKeyCache.Load(cacheKey); ok {
		return v.([]string)
	}
	dots := zpl.Dots(pitch)
	var keys []string
	for _, u := range zpl.Split(it.Raw, zpl.Columns{Count: it.Columns, Boundary: dots, Pitch: dots}) {
		if u.Splittable && u.Key != it.Key {
			keys = append(keys, u.Key)
		}
	}
	colKeyCache.Store(cacheKey, keys)
	return keys
}

// Add salva uma etiqueta nova. Recusa duplicadas (mesmo conteúdo) e nomes vazios.
func (l *Library) Add(name string, tags []string, raw string, wmm, hmm float64, cols int, pitchMM float64) (Item, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Item{}, errors.New("dê um nome para a etiqueta")
	}
	key := zpl.ContentKey(raw)
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.antesDeMudarLocked(); err != nil {
		return Item{}, err
	}
	if ex, ok := l.findByKeyLocked(key); ok {
		return Item{}, ErrDuplicate{Existing: ex}
	}
	it := Item{ID: newID(), Name: name, Tags: CleanTags(tags), Raw: raw, Key: key, WidthMM: wmm, HeightMM: hmm, Columns: cols, PitchMM: pitchMM, CreatedAt: time.Now()}
	items, folders := l.copiaLocked()
	l.items = append(l.items, it)
	return it, l.gravaOuDesfazLocked(items, folders)
}

// Update muda nome e tags.
func (l *Library) Update(id, name string, tags []string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("o nome não pode ficar vazio")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.items {
		if l.items[i].ID == id {
			items, folders := l.copiaLocked()
			l.items[i].Name = name
			l.items[i].Tags = CleanTags(tags)
			return l.gravaOuDesfazLocked(items, folders)
		}
	}
	return errors.New("etiqueta não encontrada")
}

// UpdateContent troca o ZPL de uma etiqueta (edição de textos), recusando se ficar igual a outra.
func (l *Library) UpdateContent(id, raw string) (Item, error) {
	key := zpl.ContentKey(raw)
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.antesDeMudarLocked(); err != nil {
		return Item{}, err
	}
	for _, it := range l.items {
		if it.Key == key && it.ID != id {
			return Item{}, ErrDuplicate{Existing: it}
		}
	}
	for i := range l.items {
		if l.items[i].ID == id {
			items, folders := l.copiaLocked()
			l.items[i].Raw = raw
			l.items[i].Key = key
			out := l.items[i]
			return out, l.gravaOuDesfazLocked(items, folders)
		}
	}
	return Item{}, errors.New("etiqueta não encontrada")
}

// Delete apaga uma etiqueta salva.
func (l *Library) Delete(id string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.items {
		if l.items[i].ID == id {
			items, folders := l.copiaLocked()
			l.items = append(l.items[:i], l.items[i+1:]...)
			return l.gravaOuDesfazLocked(items, folders)
		}
	}
	return errors.New("etiqueta não encontrada")
}

// Tags devolve todas as tags usadas, em ordem alfabética.
func (l *Library) Tags() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	set := map[string]bool{}
	for _, it := range l.items {
		for _, t := range it.Tags {
			set[t] = true
		}
	}
	out := make([]string, 0, len(set))
	for t := range set {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// Export grava todas as etiquetas em um arquivo para levar a outro computador.
func (l *Library) Export(path string) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	data, err := json.MarshalIndent(fileFormat{App: "OficinaZPL", Version: 1, Items: l.items, Folders: l.folders}, "", "  ")
	if err != nil {
		return 0, err
	}
	return len(l.items), os.WriteFile(path, data, 0o644)
}

// ImportResult resume uma importação.
type ImportResult struct {
	Added      int      `json:"added"`
	Duplicates []string `json:"duplicates"`
}

// Import adiciona as etiquetas de um arquivo exportado, pulando as que já existem.
func (l *Library) Import(path string) (ImportResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ImportResult{}, fmt.Errorf("não consegui ler o arquivo")
	}
	return l.ImportData(data)
}

// ImportData é o Import a partir do conteúdo (usado ao restaurar uma cópia "trazendo só o que falta").
func (l *Library) ImportData(data []byte) (ImportResult, error) {
	return l.importa(data, false)
}

// RestoreMissing traz de uma cópia só o que falta. Igual ao ImportData, mas as etiquetas cujo ID
// já existe são puladas (a versão editada fica), e as que entram mantêm o ID original.
func (l *Library) RestoreMissing(data []byte) (ImportResult, error) {
	return l.importa(data, true)
}

func (l *Library) importa(data []byte, mantemIDs bool) (ImportResult, error) {
	var res ImportResult
	var f fileFormat
	if err := json.Unmarshal(data, &f); err != nil || f.App != "OficinaZPL" {
		return res, errors.New("este arquivo não é uma biblioteca da OficinaZPL")
	}
	if mantemIDs {
		// IDs inválidos ou repetidos na cópia ganham ID novo; os bons são mantidos.
		cleanIDs(f.Items)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.antesDeMudarLocked(); err != nil {
		return res, err
	}
	items, folders := l.copiaLocked()
	for _, fo := range f.Folders {
		if c := CleanFolder(fo); c != "" {
			l.addFolderLocked(c)
		}
	}
	for _, it := range f.Items {
		if strings.TrimSpace(it.Raw) == "" && it.Design == nil {
			continue
		}
		if it.Design != nil {
			fromDesign(&it, *it.Design)
		} else {
			it.Key = zpl.ContentKey(it.Raw)
		}
		if mantemIDs {
			if ex, ok := l.porIDLocked(it.ID); ok {
				res.Duplicates = append(res.Duplicates, fmt.Sprintf("%s (já salva como %q)", it.Name, ex.Name))
				continue
			}
		}
		if ex, ok := l.findByKeyLocked(it.Key); ok {
			res.Duplicates = append(res.Duplicates, fmt.Sprintf("%s (já salva como %q)", it.Name, ex.Name))
			continue
		}
		if !mantemIDs {
			it.ID = newID()
		}
		it.Tags = CleanTags(it.Tags)
		it.Folder = CleanFolder(it.Folder)
		if it.Folder != "" {
			l.addFolderLocked(it.Folder)
		}
		if it.CreatedAt.IsZero() {
			it.CreatedAt = time.Now()
		}
		l.items = append(l.items, it)
		res.Added++
	}
	return res, l.gravaOuDesfazLocked(items, folders)
}

// porIDLocked busca pelo ID (ao restaurar, o ID de uma etiqueta igual não pode repetir).
func (l *Library) porIDLocked(id string) (Item, bool) {
	for _, it := range l.items {
		if it.ID == id {
			return it, true
		}
	}
	return Item{}, false
}

// Replace troca a biblioteca inteira pelo conteúdo de uma cópia ("voltar tudo para aquele momento").
// Antes, o arquivo atual é guardado ao lado com outro nome.
func (l *Library) Replace(data []byte) (int, error) {
	items, err := parse(data)
	if err != nil {
		return 0, errors.New("a biblioteca da cópia está estragada")
	}
	if items == nil {
		items = []Item{}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	aside, err := l.guardaAtualLocked()
	if err != nil {
		return 0, err
	}
	oldItems, oldFolders := l.copiaLocked()
	l.items = items
	l.folders = parseFolders(data)
	for _, it := range l.items {
		if it.Folder != "" {
			l.addFolderLocked(it.Folder)
		}
	}
	if err := l.gravaOuDesfazLocked(oldItems, oldFolders); err != nil {
		if aside != "" {
			_ = os.Rename(aside, l.path) // volta o arquivo que foi posto de lado
		}
		return 0, err
	}
	return len(items), nil
}

// guardaAtualLocked põe o arquivo atual de lado (com outro nome), antes de uma troca feita pela
// pessoa. Devolve o novo nome ("" se não havia arquivo).
func (l *Library) guardaAtualLocked() (string, error) {
	base := filepath.Join(filepath.Dir(l.path), "biblioteca-antes-de-restaurar-"+time.Now().Format("2006-01-02-150405"))
	aside := base + ".json"
	for n := 2; ; n++ { // não sobrescreve a guardada no mesmo segundo
		if _, err := os.Stat(aside); errors.Is(err, os.ErrNotExist) {
			break
		}
		aside = fmt.Sprintf("%s-%d.json", base, n)
	}
	err := os.Rename(l.path, aside)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", errors.New("não consegui guardar a biblioteca atual antes de restaurar; nada foi trocado: " + err.Error())
	}
	return aside, nil
}

// CleanTags tira espaços, repetidas e vazias; tags ficam em minúsculas.
func CleanTags(tags []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, t := range tags {
		for _, part := range strings.Split(t, ",") {
			p := strings.ToLower(strings.TrimSpace(part))
			if p != "" && !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	sort.Strings(out)
	return out
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
