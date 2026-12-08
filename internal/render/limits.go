package render

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// Limites do desenho.
//
// O zebrash (a biblioteca que desenha) reserva memória do tamanho que o próprio ZPL
// pede: a etiqueta inteira, cada campo gráfico, cada código 2D ampliado e um cache de
// letras para cada texto. Poucos bytes bastam para pedir gigabytes (letra de 3000
// pontos, ^PW99999^LL99999, gráfico :Z64: compactado, ^XG ampliado, ^BX com módulo
// enorme), e falta de memória derruba o app sem chance de recover. Por isso
// checkLimits confere esses tamanhos ANTES de entregar o ZPL ao zebrash.
//
// Os limites ficam muito acima de qualquer etiqueta real (10 x 15 cm são 800 x 1200
// pontos; letras de etiqueta raramente passam de 200 pontos) e seguram cada desenho
// em torno de 256 MB no pior caso:
//   - etiqueta: até 3 imagens RGBA de 48 MB (o desenho, o ^FR e a centralização do ^PW);
//   - cache de letras do freetype: até 128 MB por texto, liberado depois de cada um;
//   - cada imagem intermediária (^GF, ^XG, códigos 2D e lineares): até 32 MB;
//   - gráficos e fontes guardados durante a leitura: até 16 MB somados.
const (
	// MaxCanvasSide é o maior lado da etiqueta desenhada, em pontos (1 m a 8 pontos/mm).
	MaxCanvasSide = 8000
	// MaxCanvasPixels limita a área da etiqueta: 12 milhões de pontos (ex.: 30 x 50 cm).
	MaxCanvasPixels = 12_000_000
	// MaxFontDots é a maior altura de letra, em pontos (45 mm). O freetype reserva 512
	// vezes a caixa da maior letra da fonte: ~118 MB nesse tamanho.
	MaxFontDots = 360

	maxGlyphCache    = 128 << 20
	maxElementPixels = 8_000_000
	maxGraphicBytes  = maxElementPixels / 8 // gráfico de 1 bit por ponto, já descompactado
	maxFontBytes     = 3 << 20              // fonte de ~DU: o mesmo teto do zebrash em hexadecimal
	maxStoredBytes   = 16 << 20             // gráficos e fontes guardados durante a leitura, somados
	maxRenderBytes   = 16 << 20             // ZPL de uma etiqueta, com o preâmbulo
	maxCommands      = 50_000
	maxModuleWidth   = 20      // ^BY: o ZPL aceita de 1 a 10 pontos
	maxRecalled      = 250_000 // ^XF × elementos: cada ^XF copia o formato inteiro

	// Linhas, caixas e círculos não reservam memória, mas medidas enormes travam o
	// desenho (um ^GC de 1 milhão de pontos não termina). Ficam os máximos do ZPL e um
	// teto para a área pintada somada: até 200 vezes a etiqueta inteira (~2 s).
	maxShapeSide     = 32000 // ^GB e ^GD: largura, altura e espessura
	maxCircleSide    = 4095  // ^GC: diâmetro e espessura
	maxShapeCanvases = 200
)

// Caixa (em "em") que cabe qualquer letra das fontes que vêm com o zebrash
// (DejaVu Sans Mono, Helvetica Condensed e a de símbolos do ^GS), arredondada para cima.
const builtinEmW, builtinEmH = 1.28, 1.44

// Tamanhos base (altura, largura) das fontes de bitmap do ZPL, os mesmos do zebrash.
// Essas fontes só crescem em múltiplos inteiros do tamanho base.
var bitmapFonts = map[string][2]float64{
	"A": {9, 5}, "B": {11, 7}, "C": {18, 10}, "D": {18, 10}, "E": {28, 15},
	"F": {26, 13}, "G": {60, 40}, "H": {21, 13}, "GS": {24, 24},
}

// Contagens de repetição da compressão ASCII do ^GF/~DG (G–Y = 1–19; g–z = 20, 40, …, 400).
var repeatCounts = func() (t [256]int) {
	for c := byte('G'); c <= 'Y'; c++ {
		t[c] = int(c-'G') + 1
	}
	for c := byte('g'); c <= 'z'; c++ {
		t[c] = (int(c-'g') + 1) * 20
	}
	return t
}()

var errTooLarge = errors.New("grande demais")

func limitErr(format string, args ...any) error {
	return fmt.Errorf("não dá para desenhar: "+format, args...)
}

// checkLimits confere se o ZPL cabe nos limites acima, numa etiqueta de wDots x hDots.
func checkLimits(data string, wDots, hDots int) error {
	if wDots < 1 || hDots < 1 || wDots > MaxCanvasSide || hDots > MaxCanvasSide || wDots*hDots > MaxCanvasPixels {
		return limitErr("etiqueta de %d x %d pontos (o máximo é %d pontos de lado e %d milhões no total)",
			wDots, hDots, MaxCanvasSide, MaxCanvasPixels/1_000_000)
	}
	if len(data) > maxRenderBytes {
		return limitErr("a etiqueta tem mais de %d MB de ZPL", maxRenderBytes>>20)
	}
	cmds, err := splitCommands(data)
	if err != nil {
		return err
	}
	if len(cmds) > maxCommands {
		return limitErr("a etiqueta tem mais de %d comandos", maxCommands)
	}
	s := limitState{emW: builtinEmW, emH: builtinEmH, byHeight: 10, canvasW: float64(wDots), canvasH: float64(hDots)}
	// 1ª passada: o que vale para a etiqueta inteira (fontes ~DU, gráficos guardados, maior ^FD).
	for _, c := range cmds {
		if err := s.collect(c); err != nil {
			return err
		}
	}
	if s.recalls > 0 && float64(s.recalls)*float64(s.fields+1) > maxRecalled {
		return limitErr("^XF repetido demais (%d vezes)", s.recalls)
	}
	// 2ª passada: o tamanho de cada elemento.
	for _, c := range cmds {
		if err := s.check(c); err != nil {
			return err
		}
	}
	return nil
}

type limitState struct {
	emW, emH  float64 // maior caixa de letra entre as fontes disponíveis
	stored    int     // bytes de gráficos e fontes guardados
	storedPix float64 // maior gráfico guardado com ~DG (para ^XG e ^IL)
	maxField  int     // maior ^FD/^FV
	maxModule int     // maior largura de barra (^BY)
	byHeight  int     // maior altura do ^BY (vira o módulo do ^BX quando ele não diz)
	recalls   int     // quantos ^XF
	fields    int     // quantos ^FS
	checked1D bool

	canvasW, canvasH float64
	shapeArea        float64 // área pintada por ^GB/^GC/^GD, somada
}

func (s *limitState) store(n int) error {
	s.stored += n
	if s.stored > maxStoredBytes {
		return limitErr("gráficos e fontes somam mais de %d MB", maxStoredBytes>>20)
	}
	return nil
}

func (s *limitState) collect(c string) error {
	switch {
	case strings.HasPrefix(c, "~DU"):
		parts := strings.SplitN(c[3:], ",", 3)
		if len(parts) < 3 {
			return nil
		}
		total, _ := strconv.Atoi(parts[1])
		ttf, err := decodeGraphicData(parts[2], total, maxFontBytes)
		if errors.Is(err, errTooLarge) {
			return limitErr("fonte TrueType (~DU) com mais de %d MB", maxFontBytes>>20)
		}
		if err != nil {
			return limitErr("fonte TrueType (~DU) inválida")
		}
		if len(ttf) == 0 {
			return nil
		}
		if err := s.store(len(ttf)); err != nil {
			return err
		}
		w, h, ok := fontEm(ttf)
		if !ok {
			return limitErr("fonte TrueType (~DU) inválida")
		}
		s.emW, s.emH = math.Max(s.emW, w), math.Max(s.emH, h)
	case strings.HasPrefix(c, "~DG"):
		parts := strings.SplitN(c[3:], ",", 4)
		total, rowBytes := 0, 1
		if len(parts) > 1 {
			total, _ = strconv.Atoi(parts[1])
		}
		if len(parts) > 2 {
			if v, err := strconv.Atoi(parts[2]); err == nil {
				rowBytes = min(v, 9999999)
			}
		}
		n := 0
		if len(parts) > 3 {
			data, err := decodeGraphicData(parts[3], rowBytes, maxGraphicBytes)
			if errors.Is(err, errTooLarge) {
				return limitErr("gráfico ~DG com mais de %d KB", maxGraphicBytes>>10)
			}
			if err != nil {
				return nil // o zebrash recusa o mesmo dado
			}
			n = len(data)
		}
		if rowBytes == 0 {
			return limitErr("gráfico ~DG sem a quantidade de bytes por linha")
		}
		if err := s.store(n); err != nil {
			return err
		}
		px := graphicPixels(total, rowBytes, n)
		if px > maxElementPixels {
			return limitErr("gráfico ~DG de %.0f milhões de pontos", px/1e6)
		}
		s.storedPix = math.Max(s.storedPix, px)
	case strings.HasPrefix(c, "^GF"):
		return s.graphicField(c)
	case strings.HasPrefix(c, "^FD"), strings.HasPrefix(c, "^FV"):
		s.maxField = max(s.maxField, len(c)-3)
	case strings.HasPrefix(c, "^FS"):
		s.fields++
	case strings.HasPrefix(c, "^XF"):
		s.recalls++
	case strings.HasPrefix(c, "^BY"):
		parts := strings.Split(c[3:], ",")
		if v, err := strconv.Atoi(strings.TrimSpace(parts[0])); err == nil {
			if v > maxModuleWidth || v < -maxModuleWidth {
				return limitErr("barras de %d pontos no ^BY (o máximo é %d)", v, maxModuleWidth)
			}
			s.maxModule = max(s.maxModule, v, -v)
		}
		if len(parts) > 2 {
			if v, err := strconv.Atoi(strings.TrimSpace(parts[2])); err == nil && v > s.byHeight {
				s.byHeight = v
			}
		}
	}
	return nil
}

// graphicField confere um ^GF: os dados ficam guardados até o desenho e viram uma imagem RGBA.
func (s *limitState) graphicField(c string) error {
	parts := strings.Split(c[3:], ",")
	format := byte(0)
	if len(parts[0]) > 0 {
		format = parts[0][0]
	}
	total, rowBytes := 0, 0
	if len(parts) > 2 {
		total, _ = strconv.Atoi(parts[2])
	}
	if len(parts) > 3 {
		if v, err := strconv.Atoi(parts[3]); err == nil {
			rowBytes = min(v, 9999999)
		}
	}
	if rowBytes == 0 {
		// o zebrash divide por zero ao desenhar
		return limitErr("gráfico ^GF sem a quantidade de bytes por linha")
	}
	n := 0
	if len(parts) > 4 {
		data := strings.Trim(strings.Join(parts[4:], ","), " ")
		switch format {
		case 'A':
			d, err := decodeGraphicData(data, rowBytes, maxGraphicBytes)
			if errors.Is(err, errTooLarge) {
				return limitErr("gráfico ^GF com mais de %d KB", maxGraphicBytes>>10)
			}
			if err != nil {
				return nil // o zebrash recusa o mesmo dado
			}
			n = len(d)
		case 'B':
			n = len(data)
		}
	}
	if err := s.store(n); err != nil {
		return err
	}
	if px := graphicPixels(total, rowBytes, n); px > maxElementPixels {
		return limitErr("gráfico ^GF de %.0f milhões de pontos", px/1e6)
	}
	return nil
}

func (s *limitState) check(c string) error {
	switch {
	case strings.HasPrefix(c, "^A"):
		parts := strings.Split(c[2:], ",")
		if parts[0] == "" {
			return nil // volta para a fonte padrão (^CF)
		}
		// Uma fonte que não existe cai na padrão, que pode ser qualquer uma.
		name := fontName(parts[0])
		_, bitmap := bitmapFonts[name]
		return s.font(param(parts, 1), param(parts, 2), name, name != "0" && !bitmap)
	case strings.HasPrefix(c, "^CF"):
		parts := strings.Split(c[3:], ",")
		return s.font(param(parts, 1), param(parts, 2), fontName(parts[0]), false)
	case strings.HasPrefix(c, "^GS"):
		parts := strings.Split(c[3:], ",")
		return s.font(param(parts, 1), param(parts, 2), "GS", false)
	case strings.HasPrefix(c, "^BC"), strings.HasPrefix(c, "^B3"), strings.HasPrefix(c, "^B2"), strings.HasPrefix(c, "^BE"):
		// Barras lineares: o Code 39 e o 2 de 5 viram uma imagem RGBA de uma linha da largura do código.
		if s.checked1D {
			return nil
		}
		s.checked1D = true
		module := float64(max(s.maxModule, 1))
		if px := (16*float64(s.maxField) + 64) * 3 * module; px > maxElementPixels {
			return limitErr("código de barras de %.0f mil pontos de largura", px/1e3)
		}
	case strings.HasPrefix(c, "^BQ"):
		parts := strings.Split(c[3:], ",")
		mag := 1
		if len(parts) > 2 {
			if v, err := strconv.Atoi(parts[2]); err == nil {
				mag = min(max(v, 1), 100)
			}
		}
		// QR code de versão 40: 177 módulos de lado
		if px := math.Pow(177*float64(mag), 2); px > maxElementPixels {
			return limitErr("QR code com ampliação %d", mag)
		}
	case strings.HasPrefix(c, "^BO"):
		parts := strings.Split(c[3:], ",")
		mag := 0
		if len(parts) > 1 {
			mag, _ = strconv.Atoi(parts[1])
		}
		// Aztec com 32 camadas: 151 módulos de lado
		if px := math.Pow(151*math.Abs(float64(mag)), 2); px > maxElementPixels {
			return limitErr("código Aztec com ampliação %d", mag)
		}
	case strings.HasPrefix(c, "^GB"), strings.HasPrefix(c, "^GD"):
		// O zebrash usa a espessura como largura e altura mínimas.
		parts := strings.Split(c[3:], ",")
		w, h, t := shapeParam(parts, 0), shapeParam(parts, 1), shapeParam(parts, 2)
		return s.shape(c[:3], maxShapeSide, math.Max(w, t), math.Max(h, t), w, h, t)
	case strings.HasPrefix(c, "^GC"):
		parts := strings.Split(c[3:], ",")
		d, t := shapeParam(parts, 0), shapeParam(parts, 1)
		side := math.Max(math.Max(d, t), 3)
		return s.shape("^GC", maxCircleSide, side, side, d, t)
	case strings.HasPrefix(c, "^BX"):
		return s.datamatrix(c)
	case strings.HasPrefix(c, "^B7"):
		parts := strings.Split(c[3:], ",")
		rowHeight := 4
		if len(parts) > 1 {
			if v, err := strconv.Atoi(parts[1]); err == nil && v > 0 {
				rowHeight = v
			}
		}
		// PDF417 com 30 colunas e 90 linhas: 1158 pontos de largura
		if px := 1158 * 90 * float64(rowHeight); px > maxElementPixels {
			return limitErr("PDF417 com linhas de %d pontos", rowHeight)
		}
	case strings.HasPrefix(c, "^XG"):
		parts := strings.Split(c[3:], ",")
		magX, magY := 1.0, 1.0
		if len(parts) > 1 {
			if v, err := strconv.Atoi(parts[1]); err == nil && v >= 0 && v <= 10 {
				magX = float64(v)
			}
		}
		if len(parts) > 2 {
			if v, err := strconv.Atoi(parts[2]); err == nil && v >= 0 && v <= 10 {
				magY = float64(v)
			}
		}
		if px := s.storedPix * magX * magY; px > maxElementPixels {
			return limitErr("gráfico ^XG ampliado para %.0f milhões de pontos", px/1e6)
		}
	}
	return nil
}

// shape confere as medidas de uma linha, caixa ou círculo e soma a área que ele pinta
// (a caixa w x h, cortada no tamanho da etiqueta). Cada ^XF desenha tudo de novo.
func (s *limitState) shape(cmd string, limit, w, h float64, sizes ...float64) error {
	for _, v := range sizes {
		if v > limit {
			return limitErr("%s com medida de %.0f pontos (o máximo é %.0f)", cmd, v, limit)
		}
	}
	w = math.Min(math.Max(w, 1), s.canvasW)
	h = math.Min(math.Max(h, 1), s.canvasH)
	s.shapeArea += w * h * float64(s.recalls+1)
	if s.shapeArea > maxShapeCanvases*s.canvasW*s.canvasH {
		return limitErr("linhas, caixas e círculos demais (cobrem mais de %d vezes a etiqueta)", maxShapeCanvases)
	}
	return nil
}

// shapeParam lê uma medida como o zebrash lê as do ^GB (aceita "1e3" e sinal), em
// valor absoluto; o que não for número vale 0.
func shapeParam(parts []string, i int) float64 {
	if i >= len(parts) {
		return 0
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(parts[i]), 64)
	if err != nil || math.IsNaN(v) {
		return 0
	}
	return math.Abs(v)
}

// datamatrix confere o ^BX: a matriz (até 144 x 144 módulos) é ampliada pelo módulo.
func (s *limitState) datamatrix(c string) error {
	parts := strings.Split(c[3:], ",")
	scale := float64(s.byHeight) // sem a altura, o zebrash usa a do ^BY
	if len(parts) > 1 {
		if v, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 32); err == nil {
			if math.IsNaN(v) || math.IsInf(v, 0) || v > MaxCanvasSide {
				return limitErr("Data Matrix com módulo de %s pontos", strings.TrimSpace(parts[1]))
			}
			scale = math.Ceil(v)
		}
	}
	scale = math.Max(scale, 1)
	// Lado da matriz: estimado pelo maior ^FD (até 2 palavras de código por byte, com folga)
	// ou o pedido em colunas/linhas, sem passar do maior símbolo (144 x 144).
	side := 4 + math.Ceil(math.Sqrt(32*float64(s.maxField)+100))
	for _, i := range []int{3, 4} {
		side = math.Max(side, math.Abs(float64(param(parts, i))))
	}
	side = math.Min(side, 144)
	if px := math.Pow(side*scale, 2); px > maxElementPixels {
		return limitErr("Data Matrix com módulo de %.0f pontos", scale)
	}
	return nil
}

// font confere a altura de letra pedida por ^A, ^CF ou ^GS.
func (s *limitState) font(h, w int, name string, anyFont bool) error {
	size := fontHeight(h, w, name, anyFont)
	if size > MaxFontDots {
		return limitErr("letra de %.0f pontos (o máximo é %d)", size, MaxFontDots)
	}
	if glyphCacheBytes(size, s.emW, s.emH) > maxGlyphCache {
		return limitErr("a fonte TrueType (~DU) tem letras grandes demais")
	}
	return nil
}

// fontName repete o zebrash: a primeira letra ou número, em maiúscula ("A" se não for nenhum).
func fontName(s string) string {
	s = strings.ToUpper(strings.Trim(s, " "))
	switch {
	case s == "":
		return ""
	case (s[0] >= 'A' && s[0] <= 'Z') || (s[0] >= '0' && s[0] <= '9'):
		return s[:1]
	}
	return "A"
}

// fontHeight devolve a altura de letra que o zebrash vai usar, com as mesmas regras dele:
// as fontes escaláveis (0 e TrueType) usam a altura (ou a largura, sem altura); as de bitmap
// arredondam para um múltiplo do tamanho base. Qualquer nome pode ter virado TrueType com
// ^CW, então a escalável sempre entra na conta; com anyFont, entram todas as de bitmap.
func fontHeight(h, w int, name string, anyFont bool) float64 {
	fh, fw := float64(h), float64(w)
	size := fh
	if fh == 0 {
		size = fw
	}
	size = math.Max(size, 10)
	for n, b := range bitmapFonts {
		if !anyFont && n != name {
			continue
		}
		var v float64
		switch {
		case fh == 0 && fw == 0:
			v = b[0]
		case fh == 0:
			v = b[0] * math.Max(math.Round(fw/b[1]), 1)
		default:
			v = b[0] * math.Max(math.Round(fh/b[0]), 1)
		}
		size = math.Max(size, v)
	}
	return size
}

// glyphCacheBytes é o que o freetype reserva para o cache de letras: 512 vezes a caixa da maior letra.
func glyphCacheBytes(size, emW, emH float64) float64 {
	return (math.Ceil(emW*size) + 2) * (math.Ceil(emH*size) + 2) * 512
}

// graphicPixels é o tamanho da imagem que o zebrash monta para um gráfico: bytes por linha × 8
// de largura e dados ÷ bytes por linha de altura (o total declarado corta os dados, se for menor).
func graphicPixels(total, rowBytes, n int) float64 {
	dataLen := n
	if total > 0 {
		dataLen = min(total, n)
	}
	return math.Abs(float64(rowBytes)) * 8 * math.Abs(float64(dataLen/rowBytes))
}

// decodeGraphicData descompacta os dados de ^GF, ~DG ou ~DU como o zebrash (hexadecimal com a
// compressão ASCII do ZPL, ou :Z64:), sem passar de limit bytes.
func decodeGraphicData(data string, rowBytes, limit int) ([]byte, error) {
	if v, ok := strings.CutPrefix(data, ":Z64:"); ok {
		if i := strings.LastIndex(v, ":"); i >= 0 {
			v = v[:i]
		}
		raw, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			return nil, err
		}
		z, err := zlib.NewReader(bytes.NewReader(raw))
		if err != nil {
			return nil, err
		}
		defer z.Close()
		out, err := io.ReadAll(io.LimitReader(z, int64(limit)+1))
		if err != nil {
			return nil, err
		}
		if len(out) > limit {
			return nil, errTooLarge
		}
		return out, nil
	}
	h, err := expandHex(data, rowBytes, limit)
	if err != nil {
		return nil, err
	}
	return hex.DecodeString(h)
}

// expandHex desfaz a compressão ASCII do ZPL com as mesmas regras do zebrash:
// G–Y/g–z repetem o próximo caractere, "," completa a linha com 0, "!" com 1 e ":" repete a linha anterior.
func expandHex(data string, rowBytes, limit int) (string, error) {
	var result, line strings.Builder
	prev := ""
	count := 0
	rowHex := rowBytes * 2
	fits := func(n int) bool { return result.Len()+line.Len()+n <= 2*limit }
	for i := 0; i < len(data); i++ {
		c := data[i]
		if line.Len() >= rowHex {
			if !fits(0) {
				return "", errTooLarge
			}
			prev = line.String()
			line.Reset()
			result.WriteString(prev)
		}
		if n := repeatCounts[c]; n > 0 {
			count += n
			continue
		}
		switch c {
		case ',', '!':
			l := rowHex - line.Len()
			if !fits(l) {
				return "", errTooLarge
			}
			if l > 0 {
				fill := "0"
				if c == '!' {
					fill = "1"
				}
				line.WriteString(strings.Repeat(fill, l))
			}
			continue
		case ':':
			if !fits(len(prev)) {
				return "", errTooLarge
			}
			line.WriteString(prev)
			continue
		}
		l := max(count, 1)
		if !fits(l) {
			return "", errTooLarge
		}
		line.WriteString(strings.Repeat(string(c), l))
		count = 0
	}
	if !fits(0) {
		return "", errTooLarge
	}
	result.WriteString(line.String())
	return result.String(), nil
}

// fontEm lê, na tabela "head" da fonte TrueType, a caixa que cabe qualquer letra (em "em").
func fontEm(ttf []byte) (w, h float64, ok bool) {
	if len(ttf) < 12 {
		return 0, 0, false
	}
	n := int(binary.BigEndian.Uint16(ttf[4:]))
	for i := 0; i < n; i++ {
		rec := 12 + 16*i
		if rec+16 > len(ttf) {
			return 0, 0, false
		}
		if string(ttf[rec:rec+4]) != "head" {
			continue
		}
		off := int64(binary.BigEndian.Uint32(ttf[rec+8:]))
		if off+54 > int64(len(ttf)) {
			return 0, 0, false
		}
		head := ttf[off:]
		upem := float64(binary.BigEndian.Uint16(head[18:]))
		if upem == 0 {
			return 0, 0, false // o freetype dividiria por zero
		}
		xMin := float64(int16(binary.BigEndian.Uint16(head[36:])))
		yMin := float64(int16(binary.BigEndian.Uint16(head[38:])))
		xMax := float64(int16(binary.BigEndian.Uint16(head[40:])))
		yMax := float64(int16(binary.BigEndian.Uint16(head[42:])))
		return math.Abs(xMax-xMin) / upem, math.Abs(yMax-yMin) / upem, true
	}
	return 0, 0, false
}

// splitCommands separa o ZPL em comandos exatamente como o zebrash (inclusive ^CC e ^CT, que
// trocam os caracteres de comando), para que nenhum comando escape da conferência.
func splitCommands(data string) ([]string, error) {
	data = strings.ReplaceAll(data, "\n", "")
	data = strings.ReplaceAll(data, "\r", "")
	data = strings.ReplaceAll(data, "\t", "")
	caret, tilde := byte('^'), byte('~')
	var out []string
	start := 0
	for i := 0; i < len(data); i++ {
		c := data[i]
		cmd := data[start:i]
		isCT := len(cmd) == 4 && cmd[1:3] == "CT"
		isCC := len(cmd) == 4 && cmd[1:3] == "CC" && cmd[0] != 'C'
		if c != caret && c != tilde && !isCT && !isCC {
			continue
		}
		start = i
		cmd = normalizeCommand(cmd, tilde, caret)
		switch {
		case isCT || isCC:
			if len(cmd) < 4 {
				return nil, limitErr("comando ^CC/^CT inválido")
			}
			if isCT {
				tilde = cmd[3]
			} else {
				caret = cmd[3]
			}
		default:
			out = append(out, cmd)
		}
	}
	if start < len(data) {
		out = append(out, normalizeCommand(data[start:], tilde, caret))
	}
	return out, nil
}

func normalizeCommand(cmd string, tilde, caret byte) string {
	if cmd == "" {
		return cmd
	}
	if caret != '^' && cmd[0] == caret {
		cmd = "^" + cmd[1:]
	}
	if tilde != '~' && cmd[0] == tilde {
		cmd = "~" + cmd[1:]
	}
	return strings.TrimLeft(cmd, " ")
}

// param devolve o número na posição i dos parâmetros (0 se não houver ou não for número).
func param(parts []string, i int) int {
	if i >= len(parts) {
		return 0
	}
	v, _ := strconv.Atoi(strings.TrimSpace(parts[i]))
	return v
}
