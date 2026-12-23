// Package designer transforma um desenho de etiqueta (feito no Criador) em ZPL.
// Quem desenha códigos de barras e QR codes é a própria impressora: aqui só se escrevem os comandos.
package designer

import (
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Element é um item da etiqueta. Medidas em milímetros.
type Element struct {
	ID   string `json:"id"`
	Type string `json:"type"` // texto, codigo, qr, linha, caixa
	// Locked: travado na tela (não se arrasta). Só a tela usa; não entra no ZPL.
	Locked   bool    `json:"locked,omitempty"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Rotation int     `json:"rotation"` // 0, 90, 180, 270

	// texto (também usado como conteúdo de código de barras e QR)
	Text    string  `json:"text"`
	FontMM  float64 `json:"fontMM"`
	Bold    bool    `json:"bold"`
	BlockMM float64 `json:"blockMM"` // largura do bloco de texto (0 = linha única)
	Lines   int     `json:"lines"`
	Align   string  `json:"align"` // L, C, R
	// Fit: diminui a letra até cada linha caber na largura (a do bloco, ou até a borda da etiqueta)
	Fit bool `json:"fit,omitempty"`

	// código de barras
	Symbology string  `json:"symbology"` // ean13, upca, ean8, code128, code39, itf, datamatrix, pdf417
	HeightMM  float64 `json:"heightMM"`
	Module    int     `json:"module"` // largura da barra mais fina, em pontos (1 a 6)
	ShowText  bool    `json:"showText"`

	// QR code
	QRSize int `json:"qrSize"` // ampliação 1 a 10

	// linha, caixa e imagem (largura e altura)
	W         float64 `json:"w"`
	H         float64 `json:"h"`
	Thickness float64 `json:"thickness"`

	// imagem / logo (PNG ou JPG em data URL), convertida em pontos pretos na impressão
	Image  string `json:"image,omitempty"`
	Dither bool   `json:"dither"`
}

// Design é a etiqueta inteira.
type Design struct {
	WidthMM  float64   `json:"widthMM"`
	HeightMM float64   `json:"heightMM"`
	Columns  int       `json:"columns"` // etiquetas lado a lado no rolo
	PitchMM  float64   `json:"pitchMM"` // distância entre o começo de uma coluna e o da próxima
	Elements []Element `json:"elements"`
}

// Problem descreve algo que impede a impressão de um elemento (Warning = false) ou que só avisa
// (Warning = true): nesse caso a etiqueta sai mesmo assim.
type Problem struct {
	ElementID string `json:"elementId"`
	Message   string `json:"message"`
	Warning   bool   `json:"warning"`
}

// Size devolve o formato do rolo (para montar linhas de 2 colunas).
func (d Design) Size() zpl.Size {
	cols := d.Columns
	if cols < 1 {
		cols = 1
	}
	pitch := d.PitchMM
	if pitch <= 0 {
		pitch = d.WidthMM + 2
	}
	w := d.WidthMM
	if cols > 1 {
		w = pitch*float64(cols-1) + d.WidthMM
	}
	return zpl.Size{WidthMM: w, HeightMM: d.HeightMM, Columns: cols, PitchMM: pitch}
}

// UnitSize é o tamanho de uma etiqueta só.
func (d Design) UnitSize() zpl.Size {
	return zpl.Size{WidthMM: d.WidthMM, HeightMM: d.HeightMM, Columns: 1}
}

func orientation(rot int) string {
	switch ((rot % 360) + 360) % 360 {
	case 90:
		return "R"
	case 180:
		return "I"
	case 270:
		return "B"
	}
	return "N"
}

func yn(b bool) string {
	if b {
		return "Y"
	}
	return "N"
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// lineBreaks: quebra de linha dentro de código de barras vira espaço.
func lineBreaks(s string) string {
	return strings.NewReplacer("\r", "", "\n", " ").Replace(s)
}

// needsHex diz se o dado tem ^, ~ ou _: esses caracteres são controle do ZPL, então o dado
// vai em hexadecimal (^FH, _XX) e a impressora os decodifica antes do código.
func needsHex(s string) bool { return strings.ContainsAny(s, "^~_") }

// barcodeEscape escolhe o escape do ^BX (DataMatrix): o padrão é ~, mas ~ no dado seria
// lido como escape. Pega um caractere que não esteja no dado.
func barcodeEscape(data string) byte {
	for _, c := range "_|@#%&*!?" {
		if !strings.ContainsRune(data, c) {
			return byte(c)
		}
	}
	return '`'
}

// Generate monta o ZPL de uma etiqueta com os valores das variáveis.
// Elementos com problema (ex.: EAN-13 com dígito errado) ficam de fora e entram na lista de problemas.
func Generate(d Design, v Values) (string, []Problem) {
	return generate(d, v, d.Elements)
}

// GenerateOnly monta o ZPL com um único elemento (usado para medir a área de cada um na tela).
func GenerateOnly(d Design, v Values, id string) string {
	for _, e := range d.Elements {
		if e.ID == id {
			out, _ := generate(d, v, []Element{e})
			return out
		}
	}
	return ""
}

func generate(d Design, v Values, elements []Element) (string, []Problem) {
	var b strings.Builder
	problems := []Problem{}
	fmt.Fprintf(&b, "^XA^CI28^PW%d^LL%d^LH0,0\n", zpl.Dots(d.WidthMM), zpl.Dots(d.HeightMM))
	for i, e := range elements {
		label := elementLabel(i, e)
		x, y := zpl.Dots(e.X), zpl.Dots(e.Y)
		o := orientation(e.Rotation)
		missingProblems := func(missing []string) {
			for _, m := range missing {
				problems = append(problems, Problem{ElementID: e.ID, Message: fmt.Sprintf("%s: falta o valor de {{%s}}", label, m)})
			}
		}
		switch e.Type {
		case "texto":
			text, missing := v.Apply(e.Text)
			missingProblems(missing)
			// texto totalmente vazio (célula opcional): não gera ^FD vazio
			if strings.Trim(text, " \r\n\t") == "" {
				continue
			}
			// Letra maior que render.MaxFontDots (45 mm) não cabe na memória da pré-visualização.
			h := clampInt(zpl.Dots(e.FontMM), 10, render.MaxFontDots)
			if e.FontMM <= 0 {
				h = 24
			}
			// Quebras de linha viram "\&" dentro de um bloco de texto (^FB).
			parts := strings.Split(strings.ReplaceAll(text, "\r", ""), "\n")
			block := ""
			blockMM := e.BlockMM
			if blockMM <= 0 && len(parts) > 1 {
				blockMM = BlockWidthMM(d, e) // sem largura escolhida: até a borda da etiqueta
			}
			if e.Fit {
				h = fitFont(parts, h, zpl.Dots(fitWidthMM(d, e, blockMM)), e.Bold)
			}
			if blockMM > 0 {
				// lines = 0 é automático: 50 linhas. Girado, vai o número que o texto ocupa: a
				// impressora pode posicionar o bloco pela altura dele, e 50 linhas o jogariam longe.
				n := e.Lines
				if n <= 0 {
					n = 50
					if o != "N" {
						n = countLines(parts, zpl.Dots(blockMM), h)
					}
				}
				lines := clampInt(max(n, len(parts)), 1, 50)
				al := strings.ToUpper(e.Align)
				if al != "C" && al != "R" && al != "J" {
					al = "L"
				}
				block = fmt.Sprintf("^FB%d,%d,0,%s,0", zpl.Dots(blockMM), lines, al)
			}
			for i := range parts {
				parts[i] = zpl.EncodeFH(parts[i])
			}
			data := strings.Join(parts, "\\&")
			fmt.Fprintf(&b, "^FO%d,%d^A0%s,%d,%d%s^FH^FD%s^FS\n", x, y, o, h, h, block, data)
			if e.Bold {
				fmt.Fprintf(&b, "^FO%d,%d^A0%s,%d,%d%s^FH^FD%s^FS\n", x+2, y, o, h, h, block, data)
			}
		case "codigo":
			text, missing := v.Apply(e.Text)
			missingProblems(missing)
			cmd, data, err := barcode(e, o, text)
			if err != nil {
				problems = append(problems, Problem{ElementID: e.ID, Message: fmt.Sprintf("%s: %v", label, err)})
				continue
			}
			module := clampInt(e.Module, 1, 10)
			fmt.Fprintf(&b, "^FO%d,%d^BY%d,3%s^FD%s^FS\n", x, y, module, cmd, data)
		case "qr":
			text, missing := v.Apply(e.Text)
			missingProblems(missing)
			if strings.TrimSpace(text) == "" {
				problems = append(problems, Problem{ElementID: e.ID, Message: label + ": o QR code está vazio"})
				continue
			}
			size := clampInt(e.QRSize, 1, 10)
			fmt.Fprintf(&b, "^FO%d,%d^BQN,2,%d^FH^FDQA,%s^FS\n", x, y, size, zpl.EncodeFH(text))
		case "linha":
			t := clampInt(zpl.Dots(e.Thickness), 1, 400)
			length := clampInt(zpl.Dots(e.W), 1, 8000)
			if e.Rotation == 90 || e.Rotation == 270 {
				fmt.Fprintf(&b, "^FO%d,%d^GB%d,%d,%d^FS\n", x, y, t, length, t)
			} else {
				fmt.Fprintf(&b, "^FO%d,%d^GB%d,%d,%d^FS\n", x, y, length, t, t)
			}
		case "imagem":
			img, err := decodeImage(e.Image)
			if err != nil {
				problems = append(problems, Problem{ElementID: e.ID, Message: fmt.Sprintf("%s: %v", label, err)})
				continue
			}
			w, h := clampInt(zpl.Dots(e.W), 8, 4000), clampInt(zpl.Dots(e.H), 8, 4000)
			m := graphic.ToMono(graphic.Fit(img, w, h, false), 0, e.Dither)
			fmt.Fprintf(&b, "^FO%d,%d%s^FS\n", x, y, graphic.GFA(m))
		case "caixa":
			t := clampInt(zpl.Dots(e.Thickness), 1, 400)
			w := clampInt(zpl.Dots(e.W), t, 8000)
			h := clampInt(zpl.Dots(e.H), t, 8000)
			fmt.Fprintf(&b, "^FO%d,%d^GB%d,%d,%d^FS\n", x, y, w, h, t)
		}
	}
	b.WriteString("^XZ")
	return b.String(), problems
}

// countLines diz quantas linhas o texto ocupa num bloco de largura w, com letra h (em pontos),
// desenhando-o sem girar.
func countLines(parts []string, w, h int) int {
	enc := make([]string, len(parts))
	for i, p := range parts {
		enc[i] = zpl.EncodeFH(p)
	}
	rows := clampInt(4000/h, len(parts), 50) // o quadro tem altura limitada
	size := zpl.Size{WidthMM: float64(w+h) / zpl.DotsPerMM, HeightMM: float64((rows+1)*h) / zpl.DotsPerMM, Columns: 1}
	raw := fmt.Sprintf("^XA^CI28^FO0,0^A0N,%d,%d^FB%d,50,0,L,0^FH^FD%s^FS^XZ", h, h, w, strings.Join(enc, "\\&"))
	img, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: &size}})
	if err != nil {
		return len(parts)
	}
	_, y, _, ih, found := render.ContentBox(img)
	if !found {
		return len(parts)
	}
	return clampInt(int(math.Ceil((y+ih)*zpl.DotsPerMM/float64(h))), len(parts), 50)
}

// BlockWidthMM é a largura do bloco de um texto de várias linhas sem largura escolhida: da
// posição do texto até a borda da etiqueta (no mínimo 5 mm).
func BlockWidthMM(d Design, e Element) float64 {
	return max(d.WidthMM-e.X, 5)
}

// elementLabel é o nome do elemento nas mensagens: "Texto 2", "Código de barras 1"…
func elementLabel(i int, e Element) string {
	return fmt.Sprintf("%s %d", typeName(e.Type), i+1)
}

func typeName(t string) string {
	switch t {
	case "texto":
		return "Texto"
	case "codigo":
		return "Código de barras"
	case "qr":
		return "QR code"
	case "linha":
		return "Linha"
	case "caixa":
		return "Caixa"
	case "imagem":
		return "Imagem"
	}
	return "Elemento"
}

func onlyDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// gtinCheck calcula o dígito verificador de EAN/UPC (padrão GS1).
func gtinCheck(body string) byte {
	sum := 0
	for i := len(body) - 1; i >= 0; i-- {
		n := int(body[i] - '0')
		if (len(body)-1-i)%2 == 0 {
			n *= 3
		}
		sum += n
	}
	return byte('0' + (10-sum%10)%10)
}

func checkGTIN(data string, bodyLen int, name string) (string, error) {
	data = strings.ReplaceAll(strings.TrimSpace(data), " ", "")
	if !onlyDigits(data) {
		return "", fmt.Errorf("%s aceita só números", name)
	}
	switch len(data) {
	case bodyLen:
		return data, nil
	case bodyLen + 1:
		want := gtinCheck(data[:bodyLen])
		if data[bodyLen] != want {
			return "", fmt.Errorf("dígito verificador errado (o certo é %c)", want)
		}
		return data[:bodyLen], nil
	}
	return "", fmt.Errorf("%s precisa de %d ou %d números (veio %d)", name, bodyLen, bodyLen+1, len(data))
}

// barcode devolve o comando ZPL do código e o conteúdo já validado.
func barcode(e Element, o, data string) (string, string, error) {
	h := clampInt(zpl.Dots(e.HeightMM), 8, 2000)
	if e.HeightMM <= 0 {
		h = 80
	}
	show := yn(e.ShowText)
	data = strings.TrimSpace(data)
	if data == "" {
		return "", "", fmt.Errorf("o código está vazio")
	}
	switch e.Symbology {
	case "ean13":
		d, err := checkGTIN(data, 12, "EAN-13")
		return fmt.Sprintf("^BE%s,%d,%s,N", o, h, show), d, err
	case "upca":
		d, err := checkGTIN(data, 11, "UPC-A")
		// UPC-A é um EAN-13 começando com 0: as barras são idênticas
		return fmt.Sprintf("^BE%s,%d,%s,N", o, h, show), "0" + d, err
	case "ean8":
		d, err := checkGTIN(data, 7, "EAN-8")
		return fmt.Sprintf("^B8%s,%d,%s,N", o, h, show), d, err
	case "code39":
		up := strings.ToUpper(data)
		for _, r := range up {
			if !strings.ContainsRune("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ-. $/+%", r) {
				return "", "", fmt.Errorf("Code 39 aceita só letras sem acento, números e - . $ / + %% (achei %q)", r)
			}
		}
		return fmt.Sprintf("^B3%s,N,%d,%s,N", o, h, show), up, nil
	case "itf":
		d := strings.ReplaceAll(data, " ", "")
		if !onlyDigits(d) {
			return "", "", fmt.Errorf("ITF aceita só números")
		}
		if len(d)%2 == 1 {
			d = "0" + d // ITF precisa de quantidade par de números
		}
		return fmt.Sprintf("^B2%s,%d,%s,N,N", o, h, show), d, nil
	case "datamatrix":
		data = lineBreaks(data)
		mod := clampInt(e.Module*3, 3, 30)
		cmd := fmt.Sprintf("^BX%s,%d,200", o, mod)
		if strings.ContainsAny(data, "~_") {
			// 7º parâmetro do ^BX é o escape (o padrão é ~ ou _, conforme o modelo da impressora);
			// os do meio ficam vazios (padrão)
			cmd = fmt.Sprintf("^BX%s,%d,200,,,,%c", o, mod, barcodeEscape(data))
		}
		if needsHex(data) {
			return cmd + "^FH", zpl.EncodeFH(data), nil
		}
		return cmd, data, nil
	case "pdf417":
		data = lineBreaks(data)
		cmd := fmt.Sprintf("^B7%s,%d,0,0,0,N", o, clampInt(zpl.Dots(e.HeightMM)/6, 2, 40))
		if needsHex(data) {
			return cmd + "^FH", zpl.EncodeFH(data), nil
		}
		return cmd, data, nil
	default: // code128
		for _, r := range data {
			if r > 126 {
				return "", "", fmt.Errorf("Code 128 não aceita acentos (achei %q)", r)
			}
		}
		// > é controle do Code 128 (^BC): >0 imprime o >
		data = strings.ReplaceAll(lineBreaks(data), ">", ">0")
		cmd := fmt.Sprintf("^BC%s,%d,%s,N,N", o, h, show)
		if needsHex(data) {
			return cmd + "^FH", zpl.EncodeFH(data), nil
		}
		return cmd, data, nil
	}
}

// decodeImage lê a imagem guardada no desenho (data URL ou base64 puro).
func decodeImage(s string) (image.Image, error) {
	if s == "" {
		return nil, fmt.Errorf("escolha uma imagem")
	}
	if i := strings.Index(s, ","); i >= 0 && strings.HasPrefix(s, "data:") {
		s = s[i+1:]
	}
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("imagem inválida")
	}
	img, err := graphic.DecodeImage(raw)
	if errors.Is(err, graphic.ErrImageTooBig) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("use uma imagem PNG ou JPG")
	}
	return img, nil
}
