package files

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type entry struct{ name, body string }

func makeZip(t *testing.T, entries ...entry) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pedido.zip")
	f, _ := os.Create(path)
	z := zip.NewWriter(f)
	for _, e := range entries {
		w, _ := z.Create(e.name)
		w.Write([]byte(e.body))
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return path
}

// setLimit troca um limite durante o teste.
func setLimit[T any](t *testing.T, p *T, v T) {
	old := *p
	*p = v
	t.Cleanup(func() { *p = old })
}

func pdfWith(pages int) string {
	return "%PDF-1.4\n" + fmt.Sprintf("2 0 obj <</Type /Pages /Count %d>> endobj\n", pages) + "3 0 obj <</Type /Page>> endobj\n"
}

func TestZipWithZPLAndPDF(t *testing.T) {
	path := makeZip(t,
		entry{"etiquetas.txt", "^XA^FDOi^FS^XZ"},
		entry{"lista-separacao.pdf", pdfWith(2)},
		entry{"__MACOSX/._lixo.pdf", "%PDF-1.4"},
		entry{"danfe.pdf", pdfWith(1)},
		entry{"nao-e-pdf-de-verdade.pdf", "texto"},
	)
	if l, _ := Load(path); len(l) != 1 {
		t.Fatalf("esperava 1 arquivo de etiquetas, veio %d", len(l))
	}
	pdfs, skipped, err := ZipPDFs(path)
	if err != nil || len(skipped) != 0 || len(pdfs) != 2 || pdfs[0].Name != "danfe.pdf" || pdfs[1].Name != "lista-separacao.pdf" || pdfs[1].Pages != 2 {
		t.Fatalf("PDFs errados: %+v %v %v", pdfs, skipped, err)
	}
}

// .zip com arquivos demais ou com índice enorme é recusado antes de carregar tudo.
func TestZipWithTooManyEntries(t *testing.T) {
	setLimit(t, &maxZipEntries, 10)
	var many []entry
	for i := 0; i < 11; i++ {
		many = append(many, entry{fmt.Sprintf("e%d.zpl", i), "^XA^XZ"})
	}
	if l, sk := Load(makeZip(t, many...)); len(l) != 0 || len(sk) != 1 || !strings.Contains(sk[0], "arquivos demais") {
		t.Fatalf("deveria recusar: %d %v", len(l), sk)
	}
	setLimit(t, &maxZipEntries, 1000)
	setLimit(t, &maxZipIndex, 8<<10)
	many = nil
	for i := 0; i < 200; i++ {
		many = append(many, entry{fmt.Sprintf("%0100d.zpl", i), "^XA^XZ"})
	}
	if _, _, err := ZipPDFs(makeZip(t, many...)); err == nil || !strings.Contains(err.Error(), "arquivos demais") {
		t.Fatalf("índice grande deveria ser recusado: %v", err)
	}
}

// O que sai do .zip é limitado por arquivo e no total, seja qual for o tamanho declarado.
func TestZipSizeLimits(t *testing.T) {
	setLimit(t, &maxZipTotal, 3000)
	body := "^XA" + strings.Repeat("x", 1400) + "^XZ"
	l, sk := Load(makeZip(t, entry{"a.zpl", body}, entry{"b.zpl", body}, entry{"c.zpl", body}))
	if len(l) != 2 || len(sk) != 1 || !strings.Contains(sk[0], "c.zpl") {
		t.Fatalf("o terceiro passa do total: %d %v", len(l), sk)
	}

	setLimit(t, &maxFileSize, 1000)
	l, sk = Load(makeZip(t, entry{"grande.zpl", body}, entry{"ok.zpl", "^XA^XZ"}))
	if len(l) != 1 || len(sk) != 1 || !strings.Contains(sk[0], "grande demais") {
		t.Fatalf("arquivo grande deveria ficar de fora: %d %v", len(l), sk)
	}

	// Tamanho declarado mentindo: 10 bytes declarados, 10 MB de verdade.
	path := filepath.Join(t.TempDir(), "mentira.zip")
	f, _ := os.Create(path)
	z := zip.NewWriter(f)
	var packed bytes.Buffer
	fw, _ := flate.NewWriter(&packed, flate.BestCompression)
	fw.Write([]byte("^XA" + strings.Repeat("0", 10<<20)))
	fw.Close()
	w, _ := z.CreateRaw(&zip.FileHeader{Name: "a.zpl", Method: zip.Deflate, CompressedSize64: uint64(packed.Len()), UncompressedSize64: 10})
	w.Write(packed.Bytes())
	z.Close()
	f.Close()
	if l, sk := Load(path); len(l) != 0 || len(sk) != 1 {
		t.Fatalf("deveria ficar de fora: %d %v", len(l), sk)
	}

	big := filepath.Join(t.TempDir(), "grande.zpl")
	os.WriteFile(big, []byte(body), 0o644)
	if l, sk := Load(big); len(l) != 0 || !strings.Contains(sk[0], "grande demais") {
		t.Fatalf("arquivo solto grande: %v", sk)
	}
	bigZip := filepath.Join(t.TempDir(), "grande.zip")
	os.WriteFile(bigZip, []byte(body), 0o644)
	if _, _, err := ZipPDFs(bigZip); err == nil || !strings.Contains(err.Error(), "grande demais") {
		t.Fatalf(".zip maior que o limite deveria ser recusado: %v", err)
	}
}

// PDFs do .zip: tamanho, quantidade e páginas limitados; o que não dá para contar fica de fora.
func TestZipPDFLimits(t *testing.T) {
	pdfs, sk, _ := ZipPDFs(makeZip(t,
		entry{"a.pdf", pdfWith(300)},
		entry{"b.pdf", pdfWith(300)},
		entry{"c.pdf", pdfWith(100000)},
		entry{"d.pdf", "%PDF-1.4 sem páginas"},
		entry{"e.pdf", pdfWith(10)},
	))
	if len(pdfs) != 2 || pdfs[0].Name != "a.pdf" || pdfs[1].Name != "e.pdf" || len(sk) != 3 {
		t.Fatalf("PDFs: %+v, de fora: %v", pdfs, sk)
	}

	setLimit(t, &maxPDFs, 2)
	if pdfs, sk, _ := ZipPDFs(makeZip(t, entry{"a.pdf", pdfWith(1)}, entry{"b.pdf", pdfWith(1)}, entry{"c.pdf", pdfWith(1)})); len(pdfs) != 2 || len(sk) != 1 {
		t.Fatalf("PDFs demais: %d %v", len(pdfs), sk)
	}

	setLimit(t, &maxPDFSize, 100)
	big := pdfWith(1) + strings.Repeat(" ", 200)
	if pdfs, sk, _ := ZipPDFs(makeZip(t, entry{"a.pdf", big}, entry{"b.pdf", pdfWith(1)})); len(pdfs) != 1 || len(sk) != 1 || !strings.Contains(sk[0], "maior") {
		t.Fatalf("PDF grande: %d %v", len(pdfs), sk)
	}
}
