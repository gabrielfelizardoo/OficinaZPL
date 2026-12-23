package backup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Cópia feita à mão tem cota própria: as automáticas não a empurram para fora.
func TestManualTemCotaPropria(t *testing.T) {
	m, _, now := setup(t)
	for i := 0; i < KeepManual+5; i++ {
		*now = now.Add(time.Minute)
		_, err := m.Snapshot(Manual)
		must(t, err)
	}
	for i := 0; i < KeepChanges+5; i++ {
		*now = now.Add(time.Minute)
		_, err := m.Snapshot(Change)
		must(t, err)
	}
	count := map[string]int{}
	for _, f := range m.files(m.Dir()) {
		count[kind(filepath.Base(f))]++
	}
	if count[Manual] != KeepManual || count[Change] != KeepChanges {
		t.Fatalf("limites errados: %v", count)
	}
}

// Sem espaço: apaga primeiro as automáticas, mesmo que a cópia à mão seja a mais antiga.
func TestTetoApagaAutomaticasAntesDaManual(t *testing.T) {
	m, _, now := setup(t)
	*now = now.Add(time.Minute)
	first, err := m.Snapshot(Manual)
	must(t, err)
	one := first.Size
	for i := 0; i < 3; i++ {
		*now = now.Add(time.Minute)
		_, err := m.Snapshot(Change)
		must(t, err)
	}
	m.limit = one*2 + one/2 // cabem duas cópias, não três
	*now = now.Add(time.Minute)
	_, err = m.Snapshot(Change)
	must(t, err)
	if _, err := os.Stat(first.Path); err != nil {
		t.Fatal("a cópia à mão não pode sair antes das automáticas")
	}
	if s := m.Status(); s.TotalBytes > m.limit || s.Trimmed == 0 {
		t.Fatalf("o teto não foi aplicado: %+v", s)
	}
	// A cópia do dia tem sempre o estado mais novo: é ela que não pode sair.
	if _, err := os.Stat(m.dailyPath(m.Dir())); err != nil {
		t.Fatal("a mais nova nunca pode sair")
	}
}

// Só é cópia antiga o arquivo biblioteca-DATA.json (ou DATA-HORA); o nome sugerido ao exportar não é.
func TestBibliotecaExportadaNaoEhCopiaAntiga(t *testing.T) {
	cases := map[string]string{
		"biblioteca-2026-12-04.json":          Legacy,
		"biblioteca-2026-12-04-181230.json":   Legacy,
		"biblioteca-oficinazpl.json":          "",
		"biblioteca-2026-12-04-extra.json":    "",
		"biblioteca-2026-12-04-181230-2.json": "",
		"biblioteca-2026-13-45.json":          "",
	}
	for name, want := range cases {
		if got := kind(name); got != want {
			t.Errorf("kind(%q) = %q, esperava %q", name, got, want)
		}
	}
}

func TestExportadaNaPastaDeCopiasNaoSomeNaLimpeza(t *testing.T) {
	m, _, now := setup(t)
	_, err := m.Snapshot(Daily)
	must(t, err)
	exportada := filepath.Join(m.Dir(), "biblioteca-oficinazpl.json")
	must(t, os.WriteFile(exportada, []byte(`{"app":"OficinaZPL"}`), 0o644))
	for i := 0; i < KeepChanges+2; i++ {
		*now = now.Add(time.Minute)
		_, err := m.Snapshot(Change)
		must(t, err)
	}
	if _, err := os.Stat(exportada); err != nil {
		t.Fatal("a biblioteca exportada não é cópia antiga e não pode ser apagada")
	}
	for _, e := range m.List() {
		if e.Name == "biblioteca-oficinazpl.json" {
			t.Fatal("a biblioteca exportada não deveria aparecer como cópia")
		}
	}
}

// LatestSettings devolve as preferências da cópia mais nova que as tenha.
func TestLatestSettingsAchaPreferencias(t *testing.T) {
	m, dir, _ := setup(t)
	_, err := m.Snapshot(Manual)
	must(t, err)
	must(t, os.WriteFile(filepath.Join(dir, "preferencias.json"), []byte("{lixo"), 0o644))
	data, from := LatestSettings(dir)
	if data == nil || from == "" {
		t.Fatal("deveria achar as preferências da cópia")
	}
	if string(data) == "{lixo" || !json.Valid(data) {
		t.Fatalf("preferências recuperadas inválidas: %q", data)
	}
	if none, _ := LatestSettings(t.TempDir()); none != nil {
		t.Fatal("sem cópias não deve haver preferências")
	}
}
