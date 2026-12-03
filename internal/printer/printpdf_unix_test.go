//go:build !windows

package printer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrintPDFCUPS(t *testing.T) {
	dir := t.TempDir()
	fake := "#!/bin/sh\necho \"$@\" > " + dir + "/args\nfor a; do last=$a; done\ncp \"$last\" " + dir + "/saida.pdf\n"
	os.WriteFile(filepath.Join(dir, "lp"), []byte(fake), 0o755)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := PrintPDF("A4_Escritorio", "Lista", []byte("%PDF-1.4 lista")); err != nil {
		t.Fatal(err)
	}
	args, _ := os.ReadFile(filepath.Join(dir, "args"))
	if !strings.Contains(string(args), "-d A4_Escritorio") || !strings.Contains(string(args), "fit-to-page") || strings.Contains(string(args), "raw") {
		t.Fatalf("lp errado: %s", args)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "saida.pdf"))
	if string(got) != "%PDF-1.4 lista" {
		t.Fatal("o PDF não foi entregue igual")
	}
}
