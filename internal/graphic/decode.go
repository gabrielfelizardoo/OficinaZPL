package graphic

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // abre JPG
	_ "image/png"  // abre PNG
)

// Limites para imagens que vêm de fora (imagem do Criador, recortes de PDF). Um PNG de
// poucos KB pode dizer que tem 100.000 x 100.000 pontos e pedir dezenas de GB ao ser
// aberto. DecodeImage lê só o cabeçalho antes e recusa sem abrir.
//
// 16 milhões de pontos (ex.: 4000 x 4000, uma foto de celular comum) seguram a abertura em
// torno de 200 MB no pior caso (JPG progressivo guarda 12 bytes por ponto enquanto abre).
const (
	MaxImageSide   = 8000
	MaxImagePixels = 16_000_000
)

// ErrImageTooBig diz que a imagem passa dos limites acima.
var ErrImageTooBig = errors.New("imagem grande demais")

// DecodeImage abre uma imagem PNG ou JPG, conferindo as medidas antes de abrir.
func DecodeImage(raw []byte) (image.Image, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > MaxImageSide || cfg.Height > MaxImageSide || cfg.Width*cfg.Height > MaxImagePixels {
		return nil, fmt.Errorf("%w: %d x %d pontos (o máximo é %d de lado e %d milhões no total; reduza a imagem)",
			ErrImageTooBig, cfg.Width, cfg.Height, MaxImageSide, MaxImagePixels/1_000_000)
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	return img, err
}
