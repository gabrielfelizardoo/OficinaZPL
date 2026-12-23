package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"math"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Sem servidor rodando, qrs vai como lista vazia (nunca null): a tela não precisa testar nulo.
func TestServerStatusQRsNeverNil(t *testing.T) {
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	a := &App{store: store.Open()}
	st := a.GetServerStatus()
	if st.QRs == nil || len(st.QRs) != 0 || st.QR != "" {
		t.Fatalf("parado: QRs=%v QR=%q", st.QRs, st.QR)
	}
	b, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if qs, ok := m["qrs"].([]any); !ok || len(qs) != 0 {
		t.Fatalf("json de qrs: %v", m["qrs"])
	}
}

// O QR vem inteiro, no meio da imagem, com a margem branca em volta.
func TestQRCentered(t *testing.T) {
	data, ok := strings.CutPrefix(qrPNG("http://192.168.0.10:8787"), "data:image/png;base64,")
	if !ok {
		t.Fatal("sem QR")
	}
	raw, _ := base64.StdEncoding.DecodeString(data)
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	x, y, w, h, _ := render.ContentBox(img)
	b := img.Bounds()
	if math.Abs(2*x+w-float64(b.Dx())/zpl.DotsPerMM) > 0.3 || math.Abs(2*y+h-float64(b.Dy())/zpl.DotsPerMM) > 0.3 || x < 3.5 || b.Dx() != b.Dy() {
		t.Fatalf("QR fora do meio: x=%.1f y=%.1f w=%.1f h=%.1f em %v", x, y, w, h, b)
	}
}
