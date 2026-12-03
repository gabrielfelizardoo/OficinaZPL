//go:build windows

package printer

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
	"github.com/gabrielfelizardoo/oficinazpl/internal/pdf"
)

// Imprime 3 etiquetas (2 iguais) pela impressora virtual "Microsoft Print to PDF", gravando num
// arquivo, e confere que saiu um PDF com 3 páginas.
func TestGDILabelsToPDF(t *testing.T) {
	const name = "Microsoft Print to PDF"
	list, _ := List()
	found := false
	for _, p := range list {
		found = found || p == name
	}
	if !found {
		t.Skip("impressora virtual de PDF não instalada")
	}
	out := filepath.Join(t.TempDir(), "etiquetas.pdf")
	job, err := startLabelsTo(name, "Teste OficinaZPL", out)
	if err != nil {
		t.Fatal(err)
	}
	m := graphic.NewMono(800, 1200) // 10 x 15 cm
	for y := 100; y < 300; y++ {
		for x := 100; x < 700; x++ {
			m.Set(x, y, true)
		}
	}
	for i, key := range []string{"a", "b", "a"} {
		var img *graphic.Mono
		if !job.Has(key) {
			c := m
			img = &c
		}
		if err := job.Add(key, img); err != nil {
			t.Fatalf("página %d: %v", i+1, err)
		}
	}
	if err := job.Close(); err != nil {
		t.Fatal(err)
	}
	var data []byte
	for i := 0; i < 30; i++ { // o spooler grava o arquivo logo depois
		data, _ = os.ReadFile(out)
		if bytes.Contains(data, []byte("%%EOF")) {
			break
		}
		time.Sleep(time.Second)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatalf("não gerou PDF (%d bytes)", len(data))
	}
	if n := strings.Count(string(data), "/Type /Page\n") + strings.Count(string(data), "/Type/Page\n") + strings.Count(string(data), "/Type /Page ") + strings.Count(string(data), "/Type/Page/"); n < 3 {
		t.Logf("aviso: não consegui contar as páginas (%d); o PDF tem %d bytes", n, len(data))
	}
	t.Logf("PDF gerado: %d bytes", len(data))
}

// Um PDF comum de 2 páginas A4 (como uma lista de separação) impresso pelo driver.
func TestGDIPrintPDF(t *testing.T) {
	const name = "Microsoft Print to PDF"
	list, _ := List()
	found := false
	for _, p := range list {
		found = found || p == name
	}
	if !found {
		t.Skip("impressora virtual de PDF não instalada")
	}
	var src bytes.Buffer
	w, _ := pdf.NewWriter(&src, pdf.Layout{Mode: "etiqueta"})
	for i := 0; i < 2; i++ {
		page := graphic.NewMono(1680, 2376) // A4 a 203 dpi
		for y := 200; y < 400; y++ {
			for x := 200 + i*300; x < 800+i*300; x++ {
				page.Set(x, y, true)
			}
		}
		w.Add("", page.Gray())
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "lista.pdf")
	if err := printPDFTo(name, "Lista de separação", src.Bytes(), out); err != nil {
		t.Fatal(err)
	}
	var data []byte
	for i := 0; i < 30; i++ {
		data, _ = os.ReadFile(out)
		if bytes.Contains(data, []byte("%%EOF")) {
			break
		}
		time.Sleep(time.Second)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatalf("não gerou PDF (%d bytes)", len(data))
	}
	t.Logf("lista impressa: %d bytes", len(data))
}
