package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/backup"
)

func lojaTeste(t *testing.T) *Store {
	t.Helper()
	return &Store{dir: t.TempDir()}
}

// Preferências estragadas: vão para um arquivo à parte e voltam da cópia mais nova que as tenha.
func TestPreferenciasEstragadasSaoRecuperadas(t *testing.T) {
	s := lojaTeste(t)
	if err := s.SaveSettings(Settings{Printer: "Elgin"}); err != nil {
		t.Fatal(err)
	}
	if _, err := backup.New(s.dir, "teste").Snapshot(backup.Manual); err != nil {
		t.Fatal(err)
	}
	prefs := filepath.Join(s.dir, "preferencias.json")
	must(t, os.WriteFile(prefs, []byte("{lixo"), 0o600))

	st := s.LoadSettings()
	if st.Printer != "Elgin" {
		t.Fatalf("não recuperou da cópia: %+v", st)
	}
	if !strings.Contains(s.Recovered, "estragadas") {
		t.Fatalf("deveria explicar: %q", s.Recovered)
	}
	bad, _ := filepath.Glob(filepath.Join(s.dir, "preferencias-estragadas-*.json"))
	if len(bad) != 1 {
		t.Fatalf("o arquivo estragado deveria ter sido guardado à parte: %v", bad)
	}
	if data, _ := os.ReadFile(bad[0]); string(data) != "{lixo" {
		t.Fatal("o conteúdo estragado não pode ser alterado")
	}
	// Segunda chamada: não renomeia de novo.
	if st2 := s.LoadSettings(); st2.Printer != "Elgin" {
		t.Fatalf("segunda leitura: %+v", st2)
	}
	if again, _ := filepath.Glob(filepath.Join(s.dir, "preferencias-estragadas-*.json")); len(again) != 1 {
		t.Fatalf("a segunda leitura não pode renomear de novo: %v", again)
	}
}

// Sem cópia com preferências: começa dos padrões, mas o arquivo estragado fica guardado.
func TestPreferenciasVaziasSemCopia(t *testing.T) {
	s := lojaTeste(t)
	must(t, os.WriteFile(filepath.Join(s.dir, "preferencias.json"), nil, 0o600))
	st := s.LoadSettings()
	if st.Preset != "auto" || s.Recovered == "" {
		t.Fatalf("deveria voltar aos padrões e explicar: %+v %q", st, s.Recovered)
	}
	if _, err := os.Stat(filepath.Join(s.dir, "preferencias.json")); err == nil {
		t.Fatal("o arquivo estragado deveria ter saído do lugar")
	}
	s.LoadSettings()
	if bad, _ := filepath.Glob(filepath.Join(s.dir, "preferencias-estragadas-*.json")); len(bad) != 1 {
		t.Fatalf("segunda leitura não pode renomear de novo: %v", bad)
	}
}

// Erro de leitura (não é "não existe"): não grava por cima das preferências do disco.
func TestErroDeLeituraNaoGravaPorCima(t *testing.T) {
	s := lojaTeste(t)
	prefs := filepath.Join(s.dir, "preferencias.json")
	must(t, os.WriteFile(prefs, []byte(`{"printer":"Elgin"}`), 0o600))
	antes := readFile
	defer func() { readFile = antes }()
	readFile = func(name string) ([]byte, error) {
		if filepath.Base(name) == "preferencias.json" {
			return nil, errors.New("acesso negado (teste)")
		}
		return antes(name)
	}
	_ = s.LoadSettings()
	if s.Recovered == "" {
		t.Fatal("deveria explicar que não conseguiu ler")
	}
	if err := s.SaveSettings(Settings{Printer: "Outra"}); err == nil {
		t.Fatal("gravar deveria recusar")
	}
	if data, _ := os.ReadFile(prefs); !strings.Contains(string(data), "Elgin") {
		t.Fatalf("as preferências do disco foram alteradas: %s", data)
	}
	readFile = antes
	// Mesmo lendo de novo, a sessão não grava com preferências vindas dos padrões.
	if err := s.SaveSettings(Settings{Printer: "Outra"}); err == nil {
		t.Fatal("depois de falhar a leitura, só reabrir o app libera a gravação")
	}
}

// Histórico estragado: vai para um arquivo à parte e o aviso fica em Recovered.
func TestHistoricoEstragadoEGuardado(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OFICINAZPL_DADOS", dir)
	must(t, os.WriteFile(filepath.Join(dir, "historico.json"), []byte("{lixo"), 0o600))
	s := Open()
	if !strings.Contains(s.Recovered, "historico-estragado") {
		t.Fatalf("deveria avisar: %q", s.Recovered)
	}
	if _, err := os.Stat(filepath.Join(dir, "historico.json")); err == nil {
		t.Fatal("o histórico estragado deveria ter saído do lugar")
	}
	if bad, _ := filepath.Glob(filepath.Join(dir, "historico-estragado-*.json")); len(bad) != 1 {
		t.Fatalf("guardado à parte: %v", bad)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
