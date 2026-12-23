package library

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

const etiquetaOi = "^XA^FO10,10^FDOi^FS^XZ"

func isDuplicate(err error) bool {
	_, ok := err.(ErrDuplicate)
	return ok
}

// Biblioteca gravada com chave de uma versão antiga: ao abrir, a chave é recalculada,
// acha duplicatas, e o arquivo não é regravado só por isso.
func TestOpenRecalculaChaves(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "biblioteca.json")
	conteudo := []byte(`{"app":"OficinaZPL","version":1,"items":[{"id":"a1","name":"Aviso","tags":[],"zpl":"` + etiquetaOi + `","key":"chave-velha"}]}`)
	if err := os.WriteFile(path, conteudo, 0o600); err != nil {
		t.Fatal(err)
	}
	l := Open(dir)
	if got := l.Items()[0].Key; got != zpl.ContentKey(etiquetaOi) {
		t.Fatalf("chave não foi recalculada: %q", got)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(after, conteudo) {
		t.Fatal("abrir não pode regravar o arquivo")
	}
	if _, err := l.Add("Outro nome", nil, etiquetaOi, 40, 25, 1, 0); !isDuplicate(err) {
		t.Fatalf("a mesma etiqueta deveria ser achada como duplicata: %v", err)
	}
}

// Restaurar uma cópia com chaves antigas também recalcula as chaves.
func TestReplaceRecalculaChaves(t *testing.T) {
	cópia := []byte(`{"app":"OficinaZPL","version":1,"items":[{"id":"a1","name":"Aviso","tags":[],"zpl":"` + etiquetaOi + `","key":"chave-velha"}]}`)
	l := Open(t.TempDir())
	if _, err := l.Replace(cópia); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Add("Outro", nil, etiquetaOi, 40, 25, 1, 0); !isDuplicate(err) {
		t.Fatalf("depois de restaurar, a duplicata deveria ser achada: %v", err)
	}
}

// Numeração: SetLastSeq só sobe; ResetSeq grava exatamente o valor pedido.
func TestSetLastSeqNaoVoltaAtras(t *testing.T) {
	l := Open(t.TempDir())
	it, _ := l.Add("Serie", nil, "^XA^FDSerie^FS^XZ", 40, 25, 1, 0)
	l.SetLastSeq(it.ID, 500)
	l.SetLastSeq(it.ID, 120)
	if got, _ := l.Get(it.ID); got.LastSeq != 500 {
		t.Fatalf("LastSeq voltou para %d, esperava 500", got.LastSeq)
	}
}

func TestResetSeqGravaExato(t *testing.T) {
	dir := t.TempDir()
	l := Open(dir)
	it, _ := l.Add("Serie", nil, "^XA^FDSerie^FS^XZ", 40, 25, 1, 0)
	l.SetLastSeq(it.ID, 500)
	if err := l.ResetSeq(it.ID, 120); err != nil {
		t.Fatal(err)
	}
	if got, _ := l.Get(it.ID); got.LastSeq != 120 {
		t.Fatalf("LastSeq = %d, esperava 120", got.LastSeq)
	}
	// Início em 0: a próxima etiqueta é a 1 (LastSeq + 1, como em features.go).
	if err := l.ResetSeq(it.ID, 0); err != nil {
		t.Fatal(err)
	}
	if got, _ := Open(dir).Get(it.ID); got.LastSeq+1 != 1 {
		t.Fatal("depois de zerar e reabrir, a próxima deveria ser 1")
	}
	if err := l.ResetSeq("nao-existe", 3); err == nil {
		t.Fatal("id inexistente deveria dar erro")
	}
	if err := l.ResetSeq(it.ID, -1); err == nil {
		t.Fatal("número negativo deveria dar erro")
	}
	if got, _ := l.Get(it.ID); got.LastSeq != 0 {
		t.Fatalf("erro não pode mudar o número: %d", got.LastSeq)
	}
}

// Trazer só o que falta: etiqueta com o mesmo ID não entra (a versão editada fica),
// etiqueta nova entra com o ID original, e o conteúdo repetido continua sendo pulado.
func TestRestoreMissingMantemIDEPulaExistente(t *testing.T) {
	l := Open(t.TempDir())
	a, _ := l.Add("Velha", nil, "^XA^FDa^FS^XZ", 40, 25, 1, 0)
	cópia := []byte(`{"app":"OficinaZPL","version":1,"items":[` +
		`{"id":"` + a.ID + `","name":"Velha antiga","tags":[],"zpl":"^XA^FDantiga^FS^XZ"},` +
		`{"id":"b-novo","name":"Nova","tags":[],"zpl":"^XA^FDb^FS^XZ"},` +
		`{"id":"c-igual","name":"Igual","tags":[],"zpl":"^XA^FDa^FS^XZ"}]}`)
	res, err := l.RestoreMissing(cópia)
	if err != nil || res.Added != 1 || len(res.Duplicates) != 2 {
		t.Fatalf("trazer só o que falta: %+v %v", res, err)
	}
	if got, _ := l.Get(a.ID); got.Name != "Velha" {
		t.Fatalf("a etiqueta editada não pode voltar à versão da cópia: %q", got.Name)
	}
	if got, ok := l.Get("b-novo"); !ok || got.Name != "Nova" {
		t.Fatalf("a etiqueta nova deveria entrar com o ID original: %+v %v", got, ok)
	}
}

// Biblioteca que não pode ser lida ao abrir: nada é gravado por cima dela.
func TestBibliotecaIlegivelNaoEhSobrescrita(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "biblioteca.json")
	l := Open(dir)
	if _, err := l.Add("Velha", nil, "^XA^FDvelha^FS^XZ", 40, 25, 1, 0); err != nil {
		t.Fatal(err)
	}
	disco, _ := os.ReadFile(path)

	restaura := falhaLeitura(t)
	defer restaura()
	bloqueada := Open(dir)
	if !bloqueada.blocked || bloqueada.Recovered == "" {
		t.Fatalf("deveria estar bloqueada e explicar: %v %q", bloqueada.blocked, bloqueada.Recovered)
	}
	_, err := bloqueada.Add("Nova", nil, "^XA^FDnova^FS^XZ", 40, 25, 1, 0)
	if err == nil || !strings.Contains(err.Error(), "não pôde ser lida ao abrir o app") {
		t.Fatalf("gravar deveria recusar: %v", err)
	}
	if n := len(bloqueada.Items()); n != 0 {
		t.Fatalf("a etiqueta que não foi gravada não pode ficar na lista (%d)", n)
	}
	if depois, _ := os.ReadFile(path); !bytes.Equal(depois, disco) {
		t.Fatal("o arquivo foi alterado mesmo com a leitura falhando")
	}
	if _, err := bloqueada.CreateFolder("", "Pasta"); err == nil {
		t.Fatal("criar pasta também deveria recusar")
	}
}

// Depois que o arquivo volta a ser lido, a próxima gravação junta o que está no disco
// com as etiquetas desta sessão (sem repetir as que já existem pela chave).
func TestBloqueadaJuntaAoLer(t *testing.T) {
	dir := t.TempDir()
	l := Open(dir)
	if _, err := l.Add("Velha", nil, "^XA^FDvelha^FS^XZ", 40, 25, 1, 0); err != nil {
		t.Fatal(err)
	}
	restaura := falhaLeitura(t)
	bloqueada := Open(dir)
	restaura()

	if _, err := bloqueada.Add("Nova", nil, "^XA^FDnova^FS^XZ", 40, 25, 1, 0); err != nil {
		t.Fatal(err)
	}
	if bloqueada.blocked {
		t.Fatal("depois de gravar, a biblioteca deveria voltar ao normal")
	}
	depois := Open(dir)
	if len(depois.Items()) != 2 {
		t.Fatalf("no disco deveriam estar as duas etiquetas, veio %d", len(depois.Items()))
	}
	if _, err := bloqueada.Add("Velha de novo", nil, "^XA^FDvelha^FS^XZ", 40, 25, 1, 0); !isDuplicate(err) {
		t.Fatalf("a duplicata do disco deveria ser achada: %v", err)
	}
}

// Falha na gravação desfaz a mudança na memória (pastas).
func TestFalhaDeGravacaoDesfazPasta(t *testing.T) {
	dir := t.TempDir()
	l := Open(dir)
	if _, err := l.Add("Velha", nil, "^XA^FDvelha^FS^XZ", 40, 25, 1, 0); err != nil {
		t.Fatal(err)
	}
	restaura := falhaLeitura(t)
	defer restaura()
	bloqueada := Open(dir)
	if _, err := bloqueada.CreateFolder("", "Nova"); err == nil {
		t.Fatal("criar pasta deveria recusar")
	}
	if n := len(bloqueada.Folders()); n != 0 {
		t.Fatalf("a pasta que não foi gravada não pode aparecer: %v", bloqueada.Folders())
	}
}

// falhaLeitura faz a leitura da biblioteca falhar até a função devolvida ser chamada.
func falhaLeitura(t *testing.T) func() {
	t.Helper()
	antes, pausa := readFile, retryPause
	retryPause = 0
	readFile = func(name string) ([]byte, error) {
		if filepath.Base(name) == "biblioteca.json" {
			return nil, errors.New("acesso negado (teste)")
		}
		return antes(name)
	}
	return func() { readFile, retryPause = antes, pausa }
}

// Biblioteca bloqueada: uma etiqueta igual à que está no disco é recusada como duplicata
// (não pode "dar certo" e sumir na junção).
func TestBloqueadaConfereDuplicataNoDisco(t *testing.T) {
	dir := t.TempDir()
	if _, err := Open(dir).Add("Velha", nil, "^XA^FDvelha^FS^XZ", 40, 25, 1, 0); err != nil {
		t.Fatal(err)
	}
	restaura := falhaLeitura(t)
	bloqueada := Open(dir)
	restaura()
	if _, err := bloqueada.Add("Igual", nil, "^XA^FDvelha^FS^XZ", 40, 25, 1, 0); !isDuplicate(err) {
		t.Fatalf("deveria achar a duplicata no disco: %v", err)
	}
}
