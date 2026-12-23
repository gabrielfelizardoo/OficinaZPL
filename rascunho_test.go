package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
)

func rascunhoDeTeste() DesignDraft {
	return DesignDraft{
		Design: designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
			{ID: "t1", Type: "texto", X: 2, Y: 2, FontMM: 3, Text: "Caneca {{seq}}"},
		}},
		ItemID: "item-1", Name: "Caneca", Tags: "loja", LastSeq: 42,
	}
}

func appDeTeste(t *testing.T) *App {
	t.Helper()
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	return &App{store: store.Open()}
}

// Salvar e abrir devolve o que foi salvo, com has = true.
func TestRascunhoIdaEVolta(t *testing.T) {
	a := appDeTeste(t)
	if err := a.SaveDraft(rascunhoDeTeste()); err != "" {
		t.Fatalf("salvar: %s", err)
	}
	got := a.LoadDraft()
	if !got.Has || got.ItemID != "item-1" || got.Name != "Caneca" || got.Tags != "loja" || got.LastSeq != 42 {
		t.Fatalf("rascunho voltou errado: %+v", got)
	}
	if len(got.Design.Elements) != 1 || got.Design.Elements[0].Text != "Caneca {{seq}}" || got.Design.WidthMM != 50 {
		t.Fatalf("etiqueta voltou errada: %+v", got.Design)
	}
	if got.SavedAt.IsZero() {
		t.Fatal("savedAt deveria vir preenchido")
	}
}

// Sem rascunho: has = false e nada quebra.
func TestRascunhoSemArquivo(t *testing.T) {
	a := appDeTeste(t)
	if got := a.LoadDraft(); got.Has {
		t.Fatalf("não deveria haver rascunho: %+v", got)
	}
}

// Etiqueta sem elementos apaga o rascunho.
func TestRascunhoVazioApaga(t *testing.T) {
	a := appDeTeste(t)
	if err := a.SaveDraft(rascunhoDeTeste()); err != "" {
		t.Fatal(err)
	}
	vazio := rascunhoDeTeste()
	vazio.Design.Elements = nil
	if err := a.SaveDraft(vazio); err != "" {
		t.Fatalf("salvar vazio: %s", err)
	}
	if a.LoadDraft().Has {
		t.Fatal("etiqueta vazia deveria apagar o rascunho")
	}
	if _, err := os.Stat(filepath.Join(a.store.Dir(), "rascunho.json")); !os.IsNotExist(err) {
		t.Fatalf("o arquivo deveria ter sumido: %v", err)
	}
}

// ClearDraft apaga e pode ser chamado sem rascunho.
func TestRascunhoLimpa(t *testing.T) {
	a := appDeTeste(t)
	a.ClearDraft()
	if err := a.SaveDraft(rascunhoDeTeste()); err != "" {
		t.Fatal(err)
	}
	a.ClearDraft()
	if a.LoadDraft().Has {
		t.Fatal("ClearDraft deveria apagar")
	}
}

// Arquivo estragado: has = false, sem erro.
func TestRascunhoEstragadoNaoQuebra(t *testing.T) {
	a := appDeTeste(t)
	if err := os.WriteFile(filepath.Join(a.store.Dir(), "rascunho.json"), []byte("{não é json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if a.LoadDraft().Has {
		t.Fatal("arquivo estragado não pode virar rascunho")
	}
}

// Rascunho sem elementos (arquivo editado à mão) não conta como rascunho.
func TestRascunhoSemElementosNaoConta(t *testing.T) {
	a := appDeTeste(t)
	if err := os.WriteFile(filepath.Join(a.store.Dir(), "rascunho.json"), []byte(`{"design":{"widthMM":50,"heightMM":30,"elements":[]},"itemId":"x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if a.LoadDraft().Has {
		t.Fatal("rascunho sem elementos não conta")
	}
}

// IDs de elementos repetidos ou inválidos são trocados (mesma regra da biblioteca).
func TestRascunhoTrocaIDsRuins(t *testing.T) {
	a := appDeTeste(t)
	d := rascunhoDeTeste()
	d.Design.Elements = append(d.Design.Elements, designer.Element{ID: "t1", Type: "texto", Text: "copia"}, designer.Element{ID: "ruim com espaço", Type: "texto", Text: "x"})
	if err := a.SaveDraft(d); err != "" {
		t.Fatal(err)
	}
	got := a.LoadDraft()
	seen := map[string]bool{}
	for _, e := range got.Design.Elements {
		if !designer.ValidID(e.ID) || seen[e.ID] {
			t.Fatalf("ID ruim continuou: %+v", got.Design.Elements)
		}
		seen[e.ID] = true
	}
}

// Arquivo grande demais (mais de 20 MB): não é lido, has = false.
func TestRascunhoGrandeDemaisNaoLe(t *testing.T) {
	a := appDeTeste(t)
	big := strings.Repeat("x", limiteRascunho+1)
	if err := os.WriteFile(filepath.Join(a.store.Dir(), "rascunho.json"), []byte(big), 0o600); err != nil {
		t.Fatal(err)
	}
	if a.LoadDraft().Has {
		t.Fatal("arquivo acima de 20 MB não pode virar rascunho")
	}
}

// Salvar mais de 20 MB é recusado, com a frase para o usuário.
func TestRascunhoGrandeDemaisNaoSalva(t *testing.T) {
	a := appDeTeste(t)
	d := rascunhoDeTeste()
	d.Design.Elements[0].Image = "data:image/png;base64," + strings.Repeat("A", limiteRascunho)
	msg := a.SaveDraft(d)
	if !strings.Contains(msg, "20 MB") {
		t.Fatalf("quero a recusa por tamanho, veio %q", msg)
	}
}

// Permissão 0600 no arquivo.
func TestRascunhoPermissao(t *testing.T) {
	if os.PathSeparator != '/' {
		t.Skip("permissão de arquivo só se confere em Unix")
	}
	a := appDeTeste(t)
	if err := a.SaveDraft(rascunhoDeTeste()); err != "" {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(a.store.Dir(), "rascunho.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permissão %v; quero 0600", info.Mode().Perm())
	}
}
