// Package store guarda as preferências e o histórico de impressões na pasta de configuração do usuário.
package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gabrielfelizardoo/oficinazpl/internal/backup"
	"github.com/gabrielfelizardoo/oficinazpl/internal/fsx"
	"github.com/gabrielfelizardoo/oficinazpl/internal/pdf"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Settings são as preferências da tela.
type Settings struct {
	Printer string `json:"printer"`
	// Preset é o rolo escolhido: "auto" (o do arquivo) ou o ID de um rolo de Sizes.
	Preset string `json:"preset"`
	// Rolos cadastrados pelo usuário (os três padrões vêm prontos e podem ser editados).
	Sizes []LabelSize `json:"sizes"`
	// Calibração de cada impressora com cada rolo (chave: CalibKey).
	Calibration map[string]Calib `json:"calibration"`

	// Campos antigos (até a 0.2.7): "personalizado" e um ajuste único para todas
	// as impressoras. Lidos só para migrar para Sizes/Calibration.
	CustomW   float64           `json:"customW,omitempty"`
	CustomH   float64           `json:"customH,omitempty"`
	CustomCol int               `json:"customCol,omitempty"`
	UpMM      float64           `json:"upMM,omitempty"`
	RightMM   float64           `json:"rightMM,omitempty"`
	Separator zpl.SeparatorMode `json:"separator"`
	PDF       pdf.Layout        `json:"pdf"`
	// Velocidade (pol/s) e densidade (1-15) de impressão; 0 = o que está na impressora.
	Speed    int `json:"speed"`
	Darkness int `json:"darkness"`

	// Impressoras de rede cadastradas (IP + porta, normalmente 9100).
	NetPrinters []NetPrinter `json:"netPrinters"`
	// Linguagem de cada impressora: "zpl" (padrão), "tspl" ou "epl".
	Languages map[string]PrinterLang `json:"languages"`

	// Pasta monitorada: arquivos que chegarem nela são impressos sozinhos.
	WatchEnabled bool   `json:"watchEnabled"`
	WatchDir     string `json:"watchDir"`
	// WatchPDFPrinter é a impressora (pelo driver) dos PDFs que vierem dentro de um .zip,
	// como listas de separação. Vazio = ignorar esses PDFs.
	WatchPDFPrinter string `json:"watchPdfPrinter,omitempty"`

	// Servidor na rede local. O PIN é obrigatório e criado pelo app (6 dígitos
	// aleatórios) quando o servidor liga sem um PIN válido; fica legível porque a
	// tela o mostra. Não deve ir para as cópias de segurança.
	ServerEnabled bool   `json:"serverEnabled"`
	ServerPort    int    `json:"serverPort"`
	ServerPIN     string `json:"serverPin"`

	// Idioma da interface: pt-BR, en, es.
	Language string `json:"language"`
	// Tema: "" (igual ao sistema), "claro" ou "escuro".
	Theme string `json:"theme"`

	// Integração com sites: a ponte em 127.0.0.1 e os sites autorizados a imprimir.
	BridgeEnabled bool     `json:"bridgeEnabled"`
	BridgeOrigins []string `json:"bridgeOrigins"`
	// Modo Browser Print: responde nas portas do Zebra Browser Print (sites autorizados como os de cima).
	BrowserPrintEnabled bool `json:"browserPrintEnabled"`

	// Modo estação: quantidade padrão por leitura.
	StationQty int `json:"stationQty"`
	// Seeded marca até qual pacote de etiquetas prontas já foi colocado na biblioteca.
	Seeded int `json:"seeded,omitempty"`
	// UpdatesOff desliga a procura de versões novas ao abrir o app.
	UpdatesOff bool `json:"updatesOff,omitempty"`
	// BackupExtraDir é o segundo destino das cópias de segurança (Drive, OneDrive, pen drive...).
	BackupExtraDir string `json:"backupExtraDir,omitempty"`
	// NewsSeen é a versão cujas novidades a pessoa já viu ("" = de antes da tela de novidades).
	NewsSeen string `json:"newsSeen,omitempty"`
}

// NetPrinter é uma impressora acessada direto pela rede.
type NetPrinter struct {
	Name string `json:"name"`
	Host string `json:"host"`
	Port int    `json:"port"`
}

// PrinterLang define a linguagem que a impressora entende.
type PrinterLang struct {
	Lang   string  `json:"lang"`   // zpl, tspl, epl
	Invert bool    `json:"invert"` // inverte preto/branco (algumas TSPL/EPL)
	GapMM  float64 `json:"gapMM"`  // espaço entre etiquetas (TSPL)
}

// LabelSize é um rolo de etiquetas: o tamanho de cada etiqueta, quantas colunas
// e os vãos entre elas, medidos no rolo de verdade.
type LabelSize struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	WidthMM  float64 `json:"widthMM"`  // largura de cada etiqueta
	HeightMM float64 `json:"heightMM"` // altura de cada etiqueta
	Columns  int     `json:"columns"`
	ColGapMM float64 `json:"colGapMM"` // vão entre uma coluna e a outra
	RowGapMM float64 `json:"rowGapMM"` // vão entre uma linha de etiquetas e a próxima
}

// Calib é o ajuste de posição de uma impressora com um rolo, em mm.
// Positivo: para cima / para a direita.
type Calib struct {
	UpMM    float64 `json:"upMM"`
	RightMM float64 `json:"rightMM"`
}

// CalibKey identifica a calibração de uma impressora com um rolo ("auto" = tamanho do arquivo).
func CalibKey(printer, sizeID string) string { return printer + "|" + sizeID }

// DefaultSizes são os rolos que vêm prontos. Os IDs são os nomes antigos do
// "Tamanho / rolo", então quem já usava continua no mesmo rolo.
func DefaultSizes() []LabelSize {
	return []LabelSize{
		{ID: "envio", Name: "Envio", WidthMM: 100, HeightMM: 150, Columns: 1, RowGapMM: 3},
		{ID: "duas", Name: "Produto 2 colunas", WidthMM: 40, HeightMM: 25, Columns: 2, ColGapMM: 1.25, RowGapMM: 2},
		{ID: "uma", Name: "Produto 1 coluna", WidthMM: 40, HeightMM: 25, Columns: 1, RowGapMM: 2},
	}
}

// ZPL converte o rolo no tamanho de uma linha inteira (todas as colunas).
func (l LabelSize) ZPL() zpl.Size {
	c := l.Columns
	if c < 1 {
		c = 1
	}
	pitch := l.WidthMM + l.ColGapMM
	return zpl.Size{WidthMM: pitch*float64(c-1) + l.WidthMM, HeightMM: l.HeightMM, Columns: c, PitchMM: pitch}
}

// FindSize devolve o rolo com esse ID.
func (s Settings) FindSize(id string) (LabelSize, bool) {
	sizes := s.Sizes
	if sizes == nil { // preferências ainda não migradas: valem os rolos padrão
		sizes = DefaultSizes()
	}
	for _, l := range sizes {
		if l.ID == id {
			return l, true
		}
	}
	return LabelSize{}, false
}

// Roll devolve o rolo escolhido (false = automático).
func (s Settings) Roll() (LabelSize, bool) { return s.FindSize(s.Preset) }

// Size converte o rolo escolhido. nil = usar o do arquivo (automático).
func (s Settings) Size() *zpl.Size {
	if l, ok := s.Roll(); ok {
		z := l.ZPL()
		return &z
	}
	return nil
}

// CalibFor devolve a calibração de uma impressora com um rolo.
func (s Settings) CalibFor(printer, sizeID string) Calib {
	return s.Calibration[CalibKey(printer, sizeID)]
}

// Migrate traz preferências de versões antigas para o formato de rolos e calibração.
func (s *Settings) Migrate() {
	if s.Calibration == nil {
		s.Calibration = map[string]Calib{}
	}
	if s.Sizes == nil {
		s.Sizes = DefaultSizes()
		if s.Preset == "personalizado" {
			c := s.CustomCol
			if c < 1 {
				c = 1
			}
			w, h := s.CustomW, s.CustomH
			if w < 10 {
				w = 10
			}
			if h < 5 {
				h = 5
			}
			s.Sizes = append(s.Sizes, LabelSize{ID: "personalizado", Name: "Personalizado", WidthMM: w / float64(c), HeightMM: h, Columns: c, RowGapMM: 2})
		}
	}
	if s.UpMM != 0 || s.RightMM != 0 {
		// O ajuste antigo valia para tudo: passa a ser o da impressora e rolo escolhidos.
		key := CalibKey(s.Printer, s.presetOrAuto())
		if _, exists := s.Calibration[key]; !exists {
			s.Calibration[key] = Calib{UpMM: s.UpMM, RightMM: s.RightMM}
		}
	}
	s.UpMM, s.RightMM, s.CustomW, s.CustomH, s.CustomCol = 0, 0, 0, 0, 0
	if _, ok := s.FindSize(s.Preset); !ok {
		s.Preset = "auto"
	}
}

func (s Settings) presetOrAuto() string {
	if _, ok := s.FindSize(s.Preset); ok {
		return s.Preset
	}
	return "auto"
}

// Adjust monta os ajustes aplicados às etiquetas.
func (s Settings) Adjust() zpl.Adjust {
	return s.AdjustFor(s.Printer)
}

// AdjustFor monta os ajustes com a calibração de uma impressora para o rolo escolhido.
func (s Settings) AdjustFor(printer string) zpl.Adjust {
	c := s.CalibFor(printer, s.presetOrAuto())
	return zpl.Adjust{Size: s.Size(), UpMM: c.UpMM, RightMM: c.RightMM, Speed: s.Speed, Darkness: s.Darkness}
}

func defaults() Settings {
	return Settings{Preset: "auto", Separator: zpl.SeparatorNone,
		PDF: pdf.Layout{Mode: "etiqueta", WidthMM: 100, HeightMM: 150}, ServerPort: 8787, Language: "pt-BR", StationQty: 1,
		NetPrinters: []NetPrinter{}, Languages: map[string]PrinterLang{}}
}

// HistoryItem é uma impressão feita.
type HistoryItem struct {
	ID      string    `json:"id"`
	Date    time.Time `json:"date"`
	Name    string    `json:"name"`
	Labels  int       `json:"labels"`
	Copies  int       `json:"copies"`
	Printer string    `json:"printer"`
	// Como saiu: velocidade, densidade (0 = a da impressora) e separador.
	Speed     int               `json:"speed,omitempty"`
	Darkness  int               `json:"darkness,omitempty"`
	Separator zpl.SeparatorMode `json:"separator,omitempty"`
	// Ajuste de posição (mm) com que saiu. Nil nas impressões antigas.
	UpMM    *float64 `json:"upMM,omitempty"`
	RightMM *float64 `json:"rightMM,omitempty"`
}

// Store lê e grava os dados em disco.
type Store struct {
	mu      sync.Mutex
	dir     string
	history []HistoryItem
	onSave  func()
	// Recovered explica o que foi recuperado ou guardado à parte (arquivo estragado).
	Recovered string
	// settingsBlocked: as preferências existem mas não puderam ser lidas. Nada é gravado por cima.
	settingsBlocked bool
	// settingsRecoverTried: já se tentou recuperar um preferencias.json estragado (não renomear de novo).
	settingsRecoverTried bool
}

// readFile e retryPause existem para os testes simularem leitura que falha.
var (
	readFile   = os.ReadFile
	retryPause = 150 * time.Millisecond
)

// readRetry tenta ler de novo algumas vezes (antivírus ou outro programa podem segurar o arquivo).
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

var errPrefsNaoLidas = errors.New("as preferências não puderam ser lidas ao abrir o app; para não apagar, nada foi gravado. Feche o app e abra de novo")

// SetOnSave registra quem deve saber que as preferências foram gravadas (as cópias de segurança).
func (s *Store) SetOnSave(fn func()) { s.onSave = fn }

const maxHistory = 200

// testDataDir troca a pasta de dados em compilações de teste
// (-ldflags "-X github.com/gabrielfelizardoo/oficinazpl/internal/store.testDataDir=/pasta").
var testDataDir string

// Open usa a pasta de configuração do sistema (ex.: ~/Library/Application Support/OficinaZPL).
// OFICINAZPL_DADOS troca essa pasta (para testar sem mexer nas preferências e na biblioteca de verdade).
func Open() *Store {
	var dir string
	if base, err := os.UserConfigDir(); err == nil {
		dir = filepath.Join(base, "OficinaZPL")
	}
	if d := os.Getenv("OFICINAZPL_DADOS"); d != "" {
		dir = d
	} else if testDataDir != "" {
		dir = testDataDir
	}
	if dir == "" {
		// Sem pasta de configuração (nem $HOME): uma pasta temporária só deste usuário,
		// nunca uma pasta fixa em /tmp que outro usuário poderia criar antes.
		if d, err := os.MkdirTemp("", "OficinaZPL-"); err == nil {
			dir = d
		} else {
			dir = filepath.Join(os.TempDir(), "OficinaZPL")
		}
	}
	// Os dados (preferências, biblioteca, histórico com dados de clientes) ficam só para o usuário.
	_ = fsx.PrivateDir(dir)
	_ = fsx.PrivateDir(filepath.Join(dir, "historico"))
	s := &Store{dir: dir}
	if data, err := os.ReadFile(filepath.Join(dir, "historico.json")); err == nil {
		if len(bytes.TrimSpace(data)) == 0 || !json.Valid(data) {
			// Estragado: sai do lugar sem ser apagado, para o próximo salvar não o substituir.
			bad := filepath.Join(dir, "historico-estragado-"+time.Now().Format("2006-01-02-150405")+".json")
			if os.Rename(filepath.Join(dir, "historico.json"), bad) == nil {
				s.Recovered = "o histórico de impressões estava estragado e foi guardado como " + filepath.Base(bad) + "."
			} else {
				s.Recovered = "o histórico de impressões está estragado e não consegui guardá-lo à parte."
			}
		} else {
			_ = json.Unmarshal(data, &s.history)
		}
	}
	return s
}

// recuperaPreferencias tira o preferencias.json estragado do lugar (guardado com outro nome) e, se
// houver, põe no lugar as preferências da cópia de segurança mais nova. Devolve essas preferências
// (nil se não achou nenhuma). Chamada só pelo LoadSettings, com s.mu travado.
func (s *Store) recuperaPreferencias(path string) []byte {
	bad := filepath.Join(s.dir, "preferencias-estragadas-"+time.Now().Format("2006-01-02-150405")+".json")
	if err := os.Rename(path, bad); err != nil {
		// Sem conseguir guardar, não dá para substituir: o arquivo estragado continua no lugar.
		s.settingsBlocked = true
		s.aviso("as preferências estão estragadas e não consegui guardá-las à parte (" + err.Error() + "). Elas não serão gravadas por cima.")
		return nil
	}
	msg := "as preferências estavam estragadas e foram guardadas como " + filepath.Base(bad) + "."
	data, from := backup.LatestSettings(s.dir)
	if data == nil {
		s.aviso(msg + " Não havia cópia com preferências: o app começou com os padrões.")
		return nil
	}
	_ = writeAtomic(path, data)
	s.aviso(msg + " As preferências foram recuperadas da cópia " + from + ".")
	return data
}

// aviso acrescenta uma explicação em Recovered (sem apagar a que já houver, como a do histórico).
func (s *Store) aviso(msg string) {
	if s.Recovered == "" {
		s.Recovered = msg
		return
	}
	s.Recovered += " " + msg
}

// LoadSettings lê as preferências. Se o arquivo estiver estragado, ele é guardado à parte e as
// preferências voltam da cópia mais nova que as tenha. Se não der para ler, não é estragado:
// nada é gravado por cima até o app conseguir lê-lo (ver SaveSettings).
func (s *Store) LoadSettings() Settings {
	st := defaults()
	path := filepath.Join(s.dir, "preferencias.json")
	data, err := readRetry(path)
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case err == nil && (len(bytes.TrimSpace(data)) == 0 || !json.Valid(data)):
		if s.settingsRecoverTried {
			data, s.settingsBlocked = nil, true
		} else {
			s.settingsRecoverTried = true
			data = s.recuperaPreferencias(path)
		}
	case err == nil:
		s.settingsBlocked = false
	case errors.Is(err, os.ErrNotExist):
		data = nil
	default:
		s.settingsBlocked = true
		s.aviso("não consegui ler as preferências: " + fsx.Reason(err) + ". Elas não serão gravadas por cima até o app conseguir lê-las.")
		data = nil
	}
	if data != nil {
		_ = json.Unmarshal(data, &st)
	}
	if st.NetPrinters == nil {
		st.NetPrinters = []NetPrinter{}
	}
	if st.Languages == nil {
		st.Languages = map[string]PrinterLang{}
	}
	if st.ServerPort == 0 {
		st.ServerPort = 8787
	}
	if st.StationQty < 1 {
		st.StationQty = 1
	}
	st.Migrate()
	return st
}

// HasSettings diz se as preferências já foram gravadas alguma vez (o app já foi usado aqui).
func (s *Store) HasSettings() bool {
	_, err := os.Stat(filepath.Join(s.dir, "preferencias.json"))
	return err == nil
}

func (s *Store) SaveSettings(st Settings) error {
	path := filepath.Join(s.dir, "preferencias.json")
	s.mu.Lock()
	blocked := s.settingsBlocked
	s.mu.Unlock()
	if blocked {
		// As preferências em memória podem ter vindo dos padrões: gravar apagaria as do disco.
		// Só grava se o arquivo não existe mais; se ele pode ser lido, é preciso reabrir o app.
		if _, err := readRetry(path); !errors.Is(err, os.ErrNotExist) {
			return errPrefsNaoLidas
		}
		s.mu.Lock()
		s.settingsBlocked = false
		s.mu.Unlock()
	}
	data, _ := json.MarshalIndent(st, "", "  ")
	if err := writeAtomic(path, data); err != nil {
		return err
	}
	if s.onSave != nil {
		s.onSave()
	}
	return nil
}

func (s *Store) History() []HistoryItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]HistoryItem{}, s.history...)
}

// jobPath é o arquivo de uma impressão do histórico. O ID nunca sai da pasta do histórico.
func (s *Store) jobPath(id string) string {
	if id == "" || strings.ContainsAny(id, `/\:`) || strings.Contains(id, "..") {
		id = "_"
	}
	return filepath.Join(s.dir, "historico", id+".zpl")
}

// AddHistory grava o conteúdo enviado para permitir reimprimir.
func (s *Store) AddHistory(item HistoryItem, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = fsx.WriteAtomic(s.jobPath(item.ID), data, 0o600)
	s.history = append([]HistoryItem{item}, s.history...)
	for len(s.history) > maxHistory {
		old := s.history[len(s.history)-1]
		_ = os.Remove(s.jobPath(old.ID))
		s.history = s.history[:len(s.history)-1]
	}
	s.save()
}

func (s *Store) JobData(id string) ([]byte, error) { return os.ReadFile(s.jobPath(id)) }

func (s *Store) Find(id string) (HistoryItem, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, h := range s.history {
		if h.ID == id {
			return h, true
		}
	}
	return HistoryItem{}, false
}

func (s *Store) ClearHistory() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, h := range s.history {
		_ = os.Remove(s.jobPath(h.ID))
	}
	s.history = nil
	s.save()
}

func (s *Store) save() {
	data, _ := json.Marshal(s.history)
	_ = writeAtomic(filepath.Join(s.dir, "historico.json"), data)
}

// Dir é a pasta onde ficam os dados do app.
func (s *Store) Dir() string { return s.dir }

// writeAtomic grava num arquivo temporário e troca de nome, para que uma queda de energia
// no meio da gravação não deixe o arquivo pela metade. Só o usuário lê.
func writeAtomic(path string, data []byte) error {
	return fsx.WriteAtomic(path, data, 0o600)
}
