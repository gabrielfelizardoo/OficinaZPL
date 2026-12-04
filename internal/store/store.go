// Package store guarda as preferências e o histórico de impressões na pasta de configuração do usuário.
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gabrielfelizardoo/oficinazpl/internal/pdf"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Settings são as preferências da tela.
type Settings struct {
	Printer   string            `json:"printer"`
	Preset    string            `json:"preset"` // auto, envio, duas, uma, personalizado
	CustomW   float64           `json:"customW"`
	CustomH   float64           `json:"customH"`
	CustomCol int               `json:"customCol"`
	UpMM      float64           `json:"upMM"`
	RightMM   float64           `json:"rightMM"`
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

	// Servidor na rede local.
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

	// Modo estação: quantidade padrão por leitura.
	StationQty int `json:"stationQty"`
	// Seeded marca até qual pacote de etiquetas prontas já foi colocado na biblioteca.
	Seeded int `json:"seeded,omitempty"`
	// UpdatesOff desliga a procura de versões novas ao abrir o app.
	UpdatesOff bool `json:"updatesOff,omitempty"`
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

// Size converte o tamanho escolhido. nil = usar o do arquivo (ou automático).
func (s Settings) Size() *zpl.Size {
	switch s.Preset {
	case "envio":
		return &zpl.Size{WidthMM: 100, HeightMM: 150, Columns: 1}
	case "duas":
		return &zpl.Size{WidthMM: 85, HeightMM: 25, Columns: 2, PitchMM: 41.25}
	case "uma":
		return &zpl.Size{WidthMM: 40, HeightMM: 25, Columns: 1}
	case "personalizado":
		w, h, c := s.CustomW, s.CustomH, s.CustomCol
		if w < 10 {
			w = 10
		}
		if h < 5 {
			h = 5
		}
		if c < 1 {
			c = 1
		}
		return &zpl.Size{WidthMM: w, HeightMM: h, Columns: c}
	}
	return nil
}

// Adjust monta os ajustes aplicados às etiquetas.
func (s Settings) Adjust() zpl.Adjust {
	return zpl.Adjust{Size: s.Size(), UpMM: s.UpMM, RightMM: s.RightMM, Speed: s.Speed, Darkness: s.Darkness}
}

func defaults() Settings {
	return Settings{Preset: "auto", CustomW: 100, CustomH: 150, CustomCol: 1, Separator: zpl.SeparatorNone,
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
}

// Store lê e grava os dados em disco.
type Store struct {
	mu      sync.Mutex
	dir     string
	history []HistoryItem
}

const maxHistory = 200

// Open usa a pasta de configuração do sistema (ex.: ~/Library/Application Support/OficinaZPL).
func Open() *Store {
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "OficinaZPL")
	_ = os.MkdirAll(filepath.Join(dir, "historico"), 0o755)
	s := &Store{dir: dir}
	if data, err := os.ReadFile(filepath.Join(dir, "historico.json")); err == nil {
		_ = json.Unmarshal(data, &s.history)
	}
	return s
}

func (s *Store) LoadSettings() Settings {
	st := defaults()
	if data, err := os.ReadFile(filepath.Join(s.dir, "preferencias.json")); err == nil {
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
	return st
}

func (s *Store) SaveSettings(st Settings) error {
	data, _ := json.MarshalIndent(st, "", "  ")
	return writeAtomic(filepath.Join(s.dir, "preferencias.json"), data)
}

func (s *Store) History() []HistoryItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]HistoryItem{}, s.history...)
}

func (s *Store) jobPath(id string) string { return filepath.Join(s.dir, "historico", id+".zpl") }

// AddHistory grava o conteúdo enviado para permitir reimprimir.
func (s *Store) AddHistory(item HistoryItem, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = os.WriteFile(s.jobPath(item.ID), data, 0o644)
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
// no meio da gravação não deixe o arquivo pela metade.
func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
