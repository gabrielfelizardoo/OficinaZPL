package graphic

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"testing"
)

// hugePNG devolve um PNG de poucos bytes que diz ter w x h pontos (o IHDR é reescrito).
func hugePNG(t *testing.T, w, h uint32) []byte {
	t.Helper()
	var b bytes.Buffer
	png.Encode(&b, image.NewGray(image.Rect(0, 0, 1, 1)))
	data := b.Bytes()
	// assinatura (8) + tamanho (4) + "IHDR" (4) + largura, altura...
	ihdr := data[12 : 12+4+13]
	binary.BigEndian.PutUint32(ihdr[4:], w)
	binary.BigEndian.PutUint32(ihdr[8:], h)
	binary.BigEndian.PutUint32(data[12+4+13:], crc32.ChecksumIEEE(ihdr))
	return data
}

func TestDecodeImageRejectsHugeImages(t *testing.T) {
	for _, wh := range [][2]uint32{{50000, 50000}, {8001, 1}, {1, 8001}, {5000, 5000}} {
		_, err := DecodeImage(hugePNG(t, wh[0], wh[1]))
		if !errors.Is(err, ErrImageTooBig) {
			t.Errorf("%d x %d: deveria recusar antes de abrir, veio %v", wh[0], wh[1], err)
		}
	}
	if _, err := DecodeImage([]byte("não é imagem")); err == nil {
		t.Error("deveria recusar o que não é imagem")
	}
}

func TestDecodeImageOpensNormalImages(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 800, 600))
	var p, j bytes.Buffer
	png.Encode(&p, img)
	jpeg.Encode(&j, img, nil)
	for name, raw := range map[string][]byte{"png": p.Bytes(), "jpg": j.Bytes()} {
		got, err := DecodeImage(raw)
		if err != nil || got.Bounds().Dx() != 800 {
			t.Errorf("%s: %v", name, err)
		}
	}
}
