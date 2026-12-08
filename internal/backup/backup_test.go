package backup

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const lib1 = `{"app":"OficinaZPL","version":1,"items":[{"id":"a","name":"A","zpl":"^XA^XZ"}],"folders":["Produtos"]}`
const prefs1 = `{"printer":"Teste","serverPin":"1234","sizes":[]}`

func setup(t *testing.T) (*Manager, string, *time.Time) {
	t.Helper()
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "biblioteca.json"), []byte(lib1), 0o644))
	must(t, os.WriteFile(filepath.Join(dir, "preferencias.json"), []byte(prefs1), 0o644))
	m := New(dir, "9.9.9")
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.Local)
	m.now = func() time.Time { return now }
	return m, dir, &now
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestPackageRoundTrip(t *testing.T) {
	m, _, _ := setup(t)
	e, err := m.Snapshot(BeforeImport)
	must(t, err)
	if e.Labels != 1 || !strings.HasSuffix(e.Name, "-antes-de-importar.zip") {
		t.Fatalf("entrada: %+v", e)
	}
	p, err := Open(e.Path)
	must(t, err)
	if string(p.Library) != lib1 || !strings.Contains(string(p.Settings), `"printer": "Teste"`) {
		t.Fatalf("o conteúdo não voltou igual: %s", p.Settings)
	}
	if strings.Contains(string(p.Settings), "serverPin") {
		t.Fatal("o PIN do servidor não pode ir para a cópia")
	}
	if p.Index.AppVersion != "9.9.9" || p.Index.Labels != 1 || p.Index.Folders != 1 || p.Index.Reason != BeforeImport {
		t.Fatalf("índice: %+v", p.Index)
	}
	// Toda cópia também atualiza a do dia.
	if _, err := os.Stat(filepath.Join(m.Dir(), "oficinazpl-2026-12-04.zip")); err != nil {
		t.Fatal("a cópia do dia deveria existir")
	}
	// A do dia tem o mesmo conteúdo: a lista mostra uma só.
	list := m.List()
	if len(list) != 1 || list[0].Reason != BeforeImport {
		t.Fatalf("esperava 1 cópia (a antes de importar), veio %+v", list)
	}
}

func TestBrokenLibraryIsNotCopied(t *testing.T) {
	m, dir, _ := setup(t)
	_, err := m.Snapshot(Daily)
	must(t, err)
	good, _ := os.ReadFile(filepath.Join(m.Dir(), "oficinazpl-2026-12-04.zip"))
	must(t, os.WriteFile(filepath.Join(dir, "biblioteca.json"), []byte("{lixo"), 0o644))
	if _, err := m.Snapshot(Change); err == nil {
		t.Fatal("biblioteca estragada não pode virar cópia")
	}
	now, _ := os.ReadFile(filepath.Join(m.Dir(), "oficinazpl-2026-12-04.zip"))
	if string(good) != string(now) {
		t.Fatal("a cópia boa do dia foi sobrescrita")
	}
}

func TestRetentionPerKind(t *testing.T) {
	m, _, now := setup(t)
	for i := 0; i < 40; i++ { // 40 dias com uma alteração e uma ação arriscada cada
		*now = now.Add(24 * time.Hour)
		_, err := m.Snapshot(Change)
		must(t, err)
		_, err = m.Snapshot(BeforeFolder)
		must(t, err)
	}
	count := map[string]int{}
	for _, f := range m.files(m.Dir()) {
		count[kind(filepath.Base(f))]++
	}
	if count[Daily] != KeepDaily || count[Change] != KeepChanges || count[BeforeFolder] != KeepSafety {
		t.Fatalf("limites errados: %v", count)
	}
	// A mais nova de cada tipo ficou.
	last := "oficinazpl-" + now.Format("2006-01-02")
	for _, f := range []string{last + ".zip", last + "-100000-alteracao.zip", last + "-100000-antes-de-apagar-pasta.zip"} {
		if _, err := os.Stat(filepath.Join(m.Dir(), f)); err != nil {
			t.Fatalf("faltou %s", f)
		}
	}
}

func TestSizeCap(t *testing.T) {
	m, _, now := setup(t)
	m.limit = 2500 // cada pacote tem uns 700 bytes
	for i := 0; i < 8; i++ {
		*now = now.Add(time.Minute)
		_, err := m.Snapshot(Change)
		must(t, err)
	}
	s := m.Status()
	if s.TotalBytes > m.limit || s.Count < 1 {
		t.Fatalf("passou do teto: %+v", s)
	}
	if s.Trimmed == 0 {
		t.Fatal("deveria avisar que apagou cópias pelo teto")
	}
	newest := fmt.Sprintf("oficinazpl-%s-alteracao.zip", now.Format("2006-01-02-150405"))
	if _, err := os.Stat(filepath.Join(m.Dir(), newest)); err != nil {
		t.Fatal("a cópia mais nova nunca pode ser apagada pelo teto")
	}
}

func TestExtraDestination(t *testing.T) {
	m, _, _ := setup(t)
	extra := t.TempDir()
	m.SetExtra(extra)
	_, err := m.Snapshot(Change)
	must(t, err)
	if _, err := os.Stat(filepath.Join(extra, ExtraSubdir, m.machine, "oficinazpl-2026-12-04.zip")); err != nil {
		t.Fatal("a cópia do dia deveria ir para o segundo destino, na pasta deste computador")
	}
	if st := m.Status(); st.ExtraError != "" || st.ExtraOK.IsZero() {
		t.Fatalf("situação: %+v", st)
	}
	extraCount := 0
	for _, e := range m.List() {
		if e.Extra {
			extraCount++
		}
	}
	if extraCount != 0 {
		t.Fatalf("a cópia do segundo destino igual à local não deveria repetir na lista: %d", extraCount)
	}
	// Pen drive tirado: a cópia local continua e o erro aparece.
	m.SetExtra(filepath.Join(extra, "nao-existe"))
	_, err = m.Snapshot(Change)
	must(t, err)
	if m.Status().ExtraError == "" {
		t.Fatal("deveria avisar que o segundo destino sumiu")
	}
}

func TestLegacyAndFlush(t *testing.T) {
	m, dir, _ := setup(t)
	must(t, os.MkdirAll(m.Dir(), 0o755))
	must(t, os.WriteFile(filepath.Join(m.Dir(), "biblioteca-2026-11-30.json"), []byte(lib1), 0o644))
	list := m.List()
	if len(list) != 1 || list[0].Reason != Legacy || list[0].Labels != 1 || list[0].HasSettings {
		t.Fatalf("cópia antiga: %+v", list)
	}
	if data, from := LatestLibrary(dir); string(data) != lib1 || from == "" {
		t.Fatal("deveria recuperar da cópia antiga")
	}
	if e, _ := m.Flush(); e.Name != "" {
		t.Fatal("sem alteração pendente, não copia")
	}
	m.Changed()
	if !m.Status().Pending {
		t.Fatal("deveria marcar como pendente")
	}
	e, err := m.Flush()
	must(t, err)
	if e.Reason != Change || m.Status().Pending {
		t.Fatalf("flush: %+v", e)
	}
}

func TestOpenRejectsForeign(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "x.json")
	must(t, os.WriteFile(p, []byte(`{"app":"Outro"}`), 0o644))
	if _, err := Open(p); err == nil {
		t.Fatal("arquivo de outro app não pode ser aceito")
	}
	z := filepath.Join(dir, "x.zip")
	must(t, os.WriteFile(z, []byte("não é zip"), 0o644))
	if _, err := Open(z); err == nil {
		t.Fatal("zip inválido não pode ser aceito")
	}
}

// Outro computador usando a mesma pasta da nuvem: cada um grava na sua subpasta e as cópias
// do outro aparecem para restaurar.
func TestExtraOtherMachine(t *testing.T) {
	m, _, _ := setup(t)
	extra := t.TempDir()
	m.SetExtra(extra)
	other, _, _ := setup(t) // outro computador, com os próprios dados
	other.machine = "outro-pc"
	other.SetExtra(extra)
	_, err := other.Snapshot(Manual)
	must(t, err)
	found := false
	for _, e := range m.List() {
		if e.Extra && strings.Contains(e.Path, "outro-pc") {
			found = true
		}
	}
	if !found {
		t.Fatal("a cópia do outro computador deveria aparecer")
	}
}

// Pacotes feitos à mão: nomes repetidos, arquivos enormes ou data no futuro.
func TestHostilePackages(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, files ...[2]string) string {
		p := filepath.Join(dir, name)
		f, err := os.Create(p)
		must(t, err)
		zw := zip.NewWriter(f)
		for _, x := range files {
			w, err := zw.Create(x[0])
			must(t, err)
			_, err = w.Write([]byte(x[1]))
			must(t, err)
		}
		must(t, zw.Close())
		must(t, f.Close())
		return p
	}
	idx := `{"app":"OficinaZPL","formato":1,"criada":"2026-12-01T10:00:00Z","etiquetas":1}`
	dup := write("oficinazpl-2026-12-01.zip", [2]string{"indice.json", idx}, [2]string{"biblioteca.json", lib1}, [2]string{"biblioteca.json", lib1})
	if _, err := Open(dup); err == nil {
		t.Fatal("nome repetido deveria ser recusado")
	}
	if _, err := Inspect(dup); err == nil {
		t.Fatal("nome repetido deveria ser recusado na lista também")
	}
	big := write("oficinazpl-2026-12-02.zip", [2]string{"indice.json", idx}, [2]string{"preferencias.json", "{" + strings.Repeat(" ", maxSmall+10) + "}"})
	if _, err := Open(big); err == nil {
		t.Fatal("preferências enormes deveriam ser recusadas")
	}
	future := write("oficinazpl-2026-12-03.zip", [2]string{"indice.json", `{"app":"OficinaZPL","formato":1,"criada":"2099-01-01T00:00:00Z","etiquetas":1}`}, [2]string{"biblioteca.json", lib1})
	e, err := Inspect(future)
	must(t, err)
	if e.When.Year() == 2099 {
		t.Fatal("data no futuro não pode valer")
	}
}
