package designer

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
)

// Desenhos com valores absurdos (vindos de um arquivo salvo ou da rede) não pedem memória demais.
func TestDesignLimits(t *testing.T) {
	// PNG de poucos bytes que diz ter 50.000 x 50.000 pontos.
	var b bytes.Buffer
	png.Encode(&b, image.NewGray(image.Rect(0, 0, 1, 1)))
	data := b.Bytes()
	ihdr := data[12 : 12+4+13]
	binary.BigEndian.PutUint32(ihdr[4:], 50000)
	binary.BigEndian.PutUint32(ihdr[8:], 50000)
	binary.BigEndian.PutUint32(data[12+4+13:], crc32.ChecksumIEEE(ihdr))

	d := Design{WidthMM: 100, HeightMM: 150, Elements: []Element{
		{ID: "img", Type: "imagem", Image: "data:image/png;base64," + base64.StdEncoding.EncodeToString(data), W: 20, H: 20},
		{ID: "txt", Type: "texto", Text: "A", FontMM: 1000},
	}}
	raw, probs := Generate(d, Values{})
	if len(probs) != 1 || probs[0].ElementID != "img" || !strings.Contains(probs[0].Message, "grande demais") {
		t.Fatalf("imagem enorme deveria virar problema: %+v", probs)
	}
	if !strings.Contains(raw, "^A0N,360,") {
		t.Fatalf("letra deveria ficar no máximo de %d pontos: %s", render.MaxFontDots, raw)
	}
	if _, err := render.Image(render.Request{Raw: raw}); err != nil {
		t.Fatalf("o desenho deveria ser desenhável: %v", err)
	}

	if out, probs := Batch(d, Values{}, MaxBatch+1); out != nil || len(probs) != 1 {
		t.Fatalf("quantidade acima do máximo deveria ser recusada antes de gerar: %d %+v", len(out), probs)
	}

	v := Values{SeqStart: 7, SeqDigits: 1 << 30}
	if got, _ := v.Apply("{{seq}}"); len(got) != MaxSeqDigits {
		t.Fatalf("dígitos do {{seq}} deveriam ser limitados: %d", len(got))
	}
}
