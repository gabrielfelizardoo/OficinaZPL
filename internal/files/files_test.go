package files

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestZipWithZPLAndPDF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pedido.zip")
	f, _ := os.Create(path)
	z := zip.NewWriter(f)
	for name, body := range map[string]string{
		"etiquetas.txt":            "^XA^FDOi^FS^XZ",
		"lista-separacao.pdf":      "%PDF-1.4 lista",
		"__MACOSX/._lixo.pdf":      "%PDF-1.4",
		"danfe.pdf":                "%PDF-1.4 danfe",
		"nao-e-pdf-de-verdade.pdf": "texto",
	} {
		w, _ := z.Create(name)
		w.Write([]byte(body))
	}
	z.Close()
	f.Close()
	if l, _ := Load(path); len(l) != 1 {
		t.Fatalf("esperava 1 arquivo de etiquetas, veio %d", len(l))
	}
	pdfs := ZipPDFs(path)
	if len(pdfs) != 2 || pdfs[0].Name != "danfe.pdf" || pdfs[1].Name != "lista-separacao.pdf" {
		t.Fatalf("PDFs errados: %+v", pdfs)
	}
}
