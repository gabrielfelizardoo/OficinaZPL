package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func label(wMM, hMM float64, shade uint8) image.Image {
	img := image.NewGray(image.Rect(0, 0, int(wMM*8), int(hMM*8)))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	for y := 10; y < 40; y++ {
		for x := 10; x < 60; x++ {
			img.SetGray(x, y, color.Gray{Y: shade})
		}
	}
	return img
}

// checkXref confere se cada entrada do índice aponta para o começo do objeto certo.
func checkXref(t *testing.T, data []byte) {
	t.Helper()
	m := regexp.MustCompile(`startxref\n(\d+)\n%%EOF\n$`).FindSubmatch(data)
	if m == nil {
		t.Fatal("sem startxref no fim")
	}
	xref, _ := strconv.Atoi(string(m[1]))
	lines := strings.Split(string(data[xref:]), "\n")
	if lines[0] != "xref" {
		t.Fatalf("startxref não aponta para o xref: %q", lines[0])
	}
	var first, n int
	fmt.Sscanf(lines[1], "%d %d", &first, &n)
	for i := 1; i < n; i++ {
		off, _ := strconv.Atoi(lines[2+i][:10])
		want := fmt.Sprintf("%d 0 obj", i)
		if !bytes.HasPrefix(data[off:], []byte(want)) {
			t.Fatalf("objeto %d: deslocamento %d não começa com %q", i, off, want)
		}
	}
}

func TestLayoutsAndDedupe(t *testing.T) {
	out := os.Getenv("PDF_OUT")
	for _, l := range []Layout{{Mode: "etiqueta"}, {Mode: "personalizado", WidthMM: 210, HeightMM: 297}, {Mode: "a4"}} {
		var buf bytes.Buffer
		w, err := NewWriter(&buf, l)
		if err != nil {
			t.Fatal(err)
		}
		a, b := label(100, 150, 0), label(40, 25, 80)
		for i := 0; i < 30; i++ {
			img, key := a, "A"
			if i%3 == 0 {
				img, key = b, "B"
			}
			if w.Has(key) {
				img = nil // já está no PDF: não precisa desenhar
			}
			if err := w.Add(key, img); err != nil {
				t.Fatal(err)
			}
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		data := buf.Bytes()
		checkXref(t, data)
		if got := bytes.Count(data, []byte("/Subtype /Image")); got != 2 {
			t.Fatalf("%s: esperava 2 imagens (repetidas reaproveitadas), veio %d", l.Mode, got)
		}
		if l.Mode != "a4" && !bytes.Contains(data, []byte("/Count 30")) {
			t.Fatalf("%s: esperava 30 páginas", l.Mode)
		}
		if out != "" {
			_ = os.WriteFile(filepath.Join(out, l.Mode+".pdf"), data, 0o644)
		}
	}
}

func TestEmpty(t *testing.T) {
	w, _ := NewWriter(&bytes.Buffer{}, Layout{})
	if w.Close() == nil {
		t.Fatal("PDF vazio deveria dar erro")
	}
	if _, err := NewWriter(&bytes.Buffer{}, Layout{Mode: "personalizado"}); err == nil {
		t.Fatal("personalizado sem tamanho deveria dar erro")
	}
}
