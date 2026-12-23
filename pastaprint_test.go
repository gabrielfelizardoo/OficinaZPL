package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// etiqueta pequena (40 x 25 mm), com um SKU para o separador entre produtos
func smallLabel(sku string) string {
	return "^XA^PW320^LL200^FO20,20^A0N,30,30^FDProduto " + sku + "^FS^FO20,60^A0N,20,20^FDSKU: " + sku + "^FS^XZ\n"
}

type zipEntry struct{ name, body string }

// settledJobs espera os trabalhos chegarem (a impressora de teste grava depois do envio) e dá
// uma folga para algum atrasado aparecer.
func settledJobs(p *loopPrinter, n int) [][]byte {
	waitJobs(p, n)
	time.Sleep(150 * time.Millisecond)
	return p.all()
}

// writeZipFile grava um .zip com as entradas na ordem dada (dados fictícios).
func writeZipFile(t *testing.T, path string, entries []zipEntry) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Um .zip é um trabalho só: uma linha no Histórico, com as etiquetas de todos os arquivos.
func TestWatchZipIsOneJobAndOneHistoryRow(t *testing.T) {
	a, p := newServerApp(t)
	zipPath := filepath.Join(t.TempDir(), "lote.zip")
	writeZipFile(t, zipPath, []zipEntry{{"um.zpl", smallLabel("A1") + smallLabel("A2")}, {"dois.zpl", smallLabel("B1")}})
	if _, err := a.printFromWatch(zipPath); err != nil {
		t.Fatalf("o .zip deveria imprimir: %v", err)
	}
	if n := len(settledJobs(p, 1)); n != 1 {
		t.Fatalf("o .zip deveria sair num trabalho só, saíram %d", n)
	}
	h := a.History()
	if len(h) != 1 || h[0].Name != "Pasta: lote.zip" || h[0].Labels != 3 {
		t.Fatalf("histórico: quero 1 linha \"Pasta: lote.zip\" com 3 etiquetas, veio %+v", h)
	}
}

// Separador também entre arquivos do mesmo .zip.
func TestWatchZipSeparatesFiles(t *testing.T) {
	a, p := newServerApp(t)
	a.settings.Separator = zpl.SeparatorText
	zipPath := filepath.Join(t.TempDir(), "lote.zip")
	writeZipFile(t, zipPath, []zipEntry{{"um.zpl", smallLabel("A1")}, {"dois.zpl", smallLabel("B2")}})
	if _, err := a.printFromWatch(zipPath); err != nil {
		t.Fatalf("o .zip deveria imprimir: %v", err)
	}
	jobs := settledJobs(p, 1)
	if len(jobs) != 1 {
		t.Fatalf("esperava 1 trabalho, saíram %d", len(jobs))
	}
	if n := strings.Count(string(jobs[0]), "PROXIMO"); n != 1 {
		t.Fatalf("esperava 1 separador entre os dois arquivos, veio %d", n)
	}
}

// Se um arquivo do .zip não puder ser lido, nada é impresso e a mensagem lista o problema.
func TestWatchZipRefusedWhenAFileIsBad(t *testing.T) {
	a, p := newServerApp(t)
	zipPath := filepath.Join(t.TempDir(), "lote.zip")
	writeZipFile(t, zipPath, []zipEntry{{"bom.zpl", smallLabel("A1")}, {"ruim.zpl", "isto não é etiqueta"}})
	_, err := a.printFromWatch(zipPath)
	if err == nil || !strings.Contains(err.Error(), "nada foi impresso") || !strings.Contains(err.Error(), "ruim.zpl") {
		t.Fatalf("deveria recusar o .zip inteiro e dizer o arquivo ruim: %v", err)
	}
	if n := len(settledJobs(p, 0)); n != 0 {
		t.Fatalf("nada deveria sair, saíram %d trabalhos", n)
	}
}

// Erro de envio diz que parte pode ter saído e pede para conferir.
func TestWatchSendErrorSaysPartMayHaveLeft(t *testing.T) {
	a, _ := newServerApp(t)
	a.mu.Lock()
	a.settings.NetPrinters = []store.NetPrinter{{Name: "teste", Host: "127.0.0.1", Port: 1}} // porta fechada
	a.mu.Unlock()
	path := filepath.Join(t.TempDir(), "etiquetas.zpl")
	if err := os.WriteFile(path, []byte(smallLabel("A1")), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := a.printFromWatch(path)
	if err == nil || !strings.Contains(err.Error(), "a impressora falhou: parte das etiquetas pode ter saído; confira antes de pôr o arquivo de novo") {
		t.Fatalf("mensagem de erro de envio: %v", err)
	}
}

// PDF do .zip que não pode ser lido: se vai para a impressora, barra; se é ignorado, não barra.
func TestZipPDFsUnreadableBlocksOnlyWhenPrinting(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "nao-existe.zip")
	if _, _, err := zipPDFsFor(bad, ""); err != nil {
		t.Fatalf("PDF ignorado não pode barrar as etiquetas: %v", err)
	}
	if _, _, err := zipPDFsFor(bad, "Elgin"); err == nil {
		t.Fatal("PDF que iria para a impressora deveria barrar")
	}
}

// Um "leia-me.txt" dentro do .zip não é etiqueta nem problema: o resto sai, e a mensagem diz.
func TestWatchZipWithReadme(t *testing.T) {
	a, p := newServerApp(t)
	zipPath := filepath.Join(t.TempDir(), "lote.zip")
	writeZipFile(t, zipPath, []zipEntry{{"um.zpl", smallLabel("A1")}, {"leia-me.txt", "Bom dia! Seguem as etiquetas."}})
	msg, err := a.printFromWatch(zipPath)
	if err != nil || !strings.Contains(msg, "leia-me.txt") {
		t.Fatalf("mensagem %q, erro %v", msg, err)
	}
	if n := len(settledJobs(p, 1)); n != 1 {
		t.Fatalf("trabalhos: %d", n)
	}
}
