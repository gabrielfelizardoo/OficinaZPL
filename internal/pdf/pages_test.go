package pdf

import (
	"bytes"
	"compress/zlib"
	"strings"
	"testing"
)

func deflate(s string) string {
	var b bytes.Buffer
	z := zlib.NewWriter(&b)
	z.Write([]byte(s))
	z.Close()
	return b.String()
}

func TestCountPages(t *testing.T) {
	pages := func(n int, sep string) string {
		return strings.Repeat("3 0 obj <<"+sep+"/Type /Page /Parent 2 0 R>> endobj\n", n)
	}
	objStm := func(filter, body string) string {
		return "%PDF-1.5\n5 0 obj <</Type /ObjStm /N 3 /First 10 /Filter " + filter + " /Length 99>>\nstream\n" + body + "\nendstream endobj\n"
	}
	cases := []struct {
		name string
		pdf  string
		want int // 0: não dá para saber
	}{
		{"simples", "%PDF-1.4\n2 0 obj <</Type /Pages /Count 3 /Kids [...]>> endobj\n" + pages(3, ""), 3},
		{"/Count maior que as páginas", "%PDF-1.4\n<</Type/Pages/Count 100000>>" + pages(1, ""), 100000},
		{"sem espaço", "%PDF-1.4\n" + pages(7, "") + strings.ReplaceAll(pages(2, ""), "/Type /Page", "/Type/Page"), 9},
		{"nome com #xx", "%PDF-1.4\n" + strings.ReplaceAll(pages(600, ""), "/Page", "/P#61ge"), 600},
		{"object stream", objStm("/FlateDecode", deflate(pages(600, "")+"<</Type /Pages /Count 600>>")), 600},
		{"object stream em lista", objStm("[/FlateDecode]", deflate(pages(4, ""))), 4},
		{"object stream com outra compressão", objStm("/LZWDecode", "xxxx") + pages(1, ""), 0},
		{"object stream escondido", strings.Replace(objStm("/FlateDecode", deflate(pages(600, ""))), "/ObjStm", "/Obj#53tm", 1) + pages(1, ""), 0},
		{"object stream quebrado", objStm("/FlateDecode", "não é zlib") + pages(1, ""), 0},
		{"sem páginas", "%PDF-1.4\n1 0 obj <</Type /Catalog>> endobj", 0},
		{"/Count absurdo", "%PDF-1.4\n<</Count 99999999999999999999999>>" + pages(1, ""), 0},
	}
	for _, c := range cases {
		n, err := CountPages([]byte(c.pdf))
		if c.want == 0 {
			if err == nil {
				t.Errorf("%s: deveria dizer que não sabe, disse %d", c.name, n)
			}
			continue
		}
		if err != nil || n != c.want {
			t.Errorf("%s: %d páginas (%v), esperava %d", c.name, n, err, c.want)
		}
	}
}

// O PDF que o próprio app gera é contado certo.
func TestCountPagesOfOwnPDF(t *testing.T) {
	var b bytes.Buffer
	w, err := NewWriter(&b, Layout{Mode: "etiqueta"})
	if err != nil {
		t.Fatal(err)
	}
	img := label(100, 150, 0)
	for i := 0; i < 7; i++ {
		if err := w.Add("A", img); err != nil {
			t.Fatal(err)
		}
		img = nil
	}
	w.Close()
	if n, err := CountPages(b.Bytes()); err != nil || n != 7 {
		t.Fatalf("%d páginas (%v), esperava 7", n, err)
	}
}
