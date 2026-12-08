package render

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// z64 compacta n bytes zerados no formato :Z64: do ZPL (poucos KB que viram n bytes).
func z64(t *testing.T, n int) string {
	t.Helper()
	var buf bytes.Buffer
	zw, _ := zlib.NewWriterLevel(&buf, zlib.BestCompression)
	chunk := make([]byte, 64<<10)
	for i := 0; i < n; i += len(chunk) {
		zw.Write(chunk)
	}
	zw.Close()
	return ":Z64:" + base64.StdEncoding.EncodeToString(buf.Bytes()) + ":0000"
}

// fakeTTF monta só o cabeçalho de uma fonte TrueType cuja caixa de letra é enorme.
func fakeTTF() []byte {
	b := make([]byte, 12+16+54)
	binary.BigEndian.PutUint32(b[0:], 0x00010000)
	binary.BigEndian.PutUint16(b[4:], 1)
	copy(b[12:], "head")
	binary.BigEndian.PutUint32(b[12+8:], 28)
	binary.BigEndian.PutUint32(b[12+12:], 54)
	head := b[28:]
	binary.BigEndian.PutUint16(head[18:], 16) // unitsPerEm
	for i, v := range []int16{-32768, -32768, 32767, 32767} {
		binary.BigEndian.PutUint16(head[36+2*i:], uint16(v))
	}
	return b
}

// Arquivos de poucos bytes que pediam gigabytes ao zebrash: a conferência recusa antes de
// desenhar. O teste chama checkLimits direto (e não Image) para que, se um limite voltar
// a falhar, o teste falhe em vez de tentar reservar gigabytes.
func TestLimitsRejectHugeRequests(t *testing.T) {
	ttf := fakeTTF()
	cases := map[string]string{
		"letra de 3000 pontos":       "^XA^FO0,0^A0N,3000,3000^FDx^FS^XZ",
		"letra só com largura":       "^XA^FO0,0^ADN,0,2000^FDx^FS^XZ",
		"fonte inexistente":          "^XA^FO0,0^AZN,400,400^FDx^FS^XZ",
		"fonte padrão enorme":        "^XA^CF0,5000^FO0,0^FDx^FS^XZ",
		"símbolo enorme":             "^XA^FO0,0^GSN,4000,4000^FDA^FS^XZ",
		"~DG + ^XG ampliado":         "^XA~DGR:A.GRF,2900000,1000,F," + strings.Repeat(":", 2899) + "^FO0,0^XGR:A.GRF,10,10^FS^XZ",
		"^XG pequeno ampliado":       "~DGR:A.GRF,125000,125,F," + strings.Repeat(":", 999) + "^XA^FO0,0^XGR:A.GRF,10,10^FS^XZ",
		"^GF :Z64: de 4 MB":          "^XA^FO0,0^GFA,0,0,1000," + z64(t, 4<<20) + "^FS^XZ",
		"~DG :Z64: de 4 MB":          "~DGR:B.GRF,0,1000," + z64(t, 4<<20) + "^XA^XZ",
		"^GF compactado de 5 MB":     "^XA^FO0,0^GFA,0,0,1000,F," + strings.Repeat(":", 5000) + "^FS^XZ",
		"^GF sem bytes por linha":    "^XA^FO0,0^GFA,1,1,0,FF^FS^XZ",
		"^GF vazio":                  "^XA^FO0,0^GF^FS^XZ",
		"^BX com módulo enorme":      "^XA^FO10,10^BXN,99999,200^FDabc^FS^XZ",
		"^BX com módulo 1e30":        "^XA^FO10,10^BXN,1e30,200^FDabc^FS^XZ",
		"^BX com módulo do ^BY":      "^XA^BY2,3,5000^FO10,10^BXN,,200^FDabc^FS^XZ",
		"^BQ ampliado":               "^XA^FO10,10^BQN,2,100^FDQA,abc^FS^XZ",
		"^BO ampliado":               "^XA^FO10,10^BON,500^FDabc^FS^XZ",
		"^B7 com linhas altas":       "^XA^FO10,10^B7N,99999^FDabc^FS^XZ",
		"^BY largo":                  "^XA^BY1000^FO10,10^BCN,50^FDabc^FS^XZ",
		"Code 39 comprido":           "^XA^BY20^FO10,10^B3N^FD" + strings.Repeat("A", 20000) + "^FS^XZ",
		"fonte ~DU com letra enorme": "~DUR:F.TTF," + strconv.Itoa(len(ttf)) + "," + strings.ToUpper(hex.EncodeToString(ttf)) + "^XA^FO0,0^A@N,20,20,R:F.TTF^FDx^FS^XZ",
		"fonte ~DU inválida":         "~DUR:F.TTF,4,00000000^XA^XZ",
		"^XF repetido":               "^XA^DFR:F.ZPL^FS" + strings.Repeat("^FO0,0^FDx^FS", 1000) + "^XZ^XA" + strings.Repeat("^XFR:F.ZPL", 1000) + "^XZ",
		"^CC escondendo a letra":     "^XA^CC+" + "+FO0,0+A0N,3000,3000+FDx+FS+XZ",
		"~CT escondendo o ~DG":       "^XA~CT#" + "#DGR:A.GRF,2900000,1000,F," + strings.Repeat(":", 2899) + "^XGR:A.GRF,10,10^FS^XZ",
		"comandos demais":            "^XA" + strings.Repeat("^FS", maxCommands+1) + "^XZ",
		"círculo enorme":             "^XA^FO10,10^GC999999,999999,B^FS^XZ",
		"círculo negativo":           "^XA^FO10,10^GC-99999999,10,B^FS^XZ",
		"caixa enorme":               "^XA^FO10,10^GB99999999,99999999,10,B,8^FS^XZ",
		"caixa em notação 1e8":       "^XA^FO10,10^GB1e8,10,10^FS^XZ",
		"diagonal enorme":            "^XA^FO10,10^GD99999999,99999999,99999999,B,L^FS^XZ",
		"caixas cheias demais":       "^XA" + strings.Repeat("^FO0,0^GB800,1200,800^FS", maxShapeCanvases+1) + "^XZ",
		"caixa repetida com ^XF":     "^XA^DFR:F.ZPL^FS" + strings.Repeat("^FO0,0^GB800,1200,800^FS", 10) + "^XZ^XA" + strings.Repeat("^XFR:F.ZPL", 30) + "^XZ",
	}
	for name, raw := range cases {
		if err := checkLimits(raw, 800, 1200); err == nil {
			t.Errorf("%s: deveria recusar antes de desenhar", name)
		} else if !strings.HasPrefix(err.Error(), "não dá para desenhar") {
			t.Errorf("%s: mensagem inesperada: %v", name, err)
		}
	}
	for _, wh := range [][2]int{{99999, 99999}, {8001, 10}, {10, 8001}, {4000, 4000}, {0, 100}, {100, -5}} {
		if err := checkLimits("^XA^XZ", wh[0], wh[1]); err == nil {
			t.Errorf("etiqueta de %d x %d pontos deveria ser recusada", wh[0], wh[1])
		}
	}
}

// Etiquetas reais (e generosas) continuam passando.
func TestLimitsAcceptRealLabels(t *testing.T) {
	logo := strings.Repeat("F0", 2000)
	cases := map[string]string{
		"texto grande":          "^XA^FO10,10^A0N,360,360^FDFRÁGIL^FS^XZ",
		"fonte D grande":        "^XA^FO10,10^ADN,355,355^FD123^FS^XZ",
		"fonte padrão":          "^XA^CF0,60^FO10,10^FDPedido 123^FS^XZ",
		"Code 128":              "^XA^BY3,3,100^FO10,10^BCN,100,Y,N,N^FD>;123456789012^FS^XZ",
		"Code 39":               "^XA^BY2^FO10,10^B3N,N,80,Y,N^FDABC-123^FS^XZ",
		"QR code":               "^XA^FO10,10^BQN,2,10^FDQA," + strings.Repeat("x", 2000) + "^FS^XZ",
		"Data Matrix":           "^XA^FO10,10^BXN,10,200^FD" + strings.Repeat("x", 1000) + "^FS^XZ",
		"PDF417":                "^XA^FO10,10^B7N,10,5^FD" + strings.Repeat("x", 500) + "^FS^XZ",
		"Aztec":                 "^XA^FO10,10^BON,8^FDabc^FS^XZ",
		"gráfico 10x15":         "^XA^FO0,0^GFA,120000,120000,100," + strings.Repeat("F", 240000) + "^FS^XZ",
		"gráfico :Z64:":         "^XA^FO0,0^GFA,120000,120000,100," + z64(t, 120000) + "^FS^XZ",
		"logo com ~DG e ^XG":    "~DGR:LOGO.GRF,2000,20," + logo + "^XA^FO0,0^XGR:LOGO.GRF,2,2^FS^XZ",
		"formato com ^DF e ^XF": "^XA^DFR:F.ZPL^FS^FO0,0^A0N,30,30^FN1^FS^XZ^XA^XFR:F.ZPL^FN1^FDoi^FS^XZ",
		"moldura e tabela":      "^XA^FO0,0^GB800,1200,800,B^FS^FO0,0^GB800,1200,6,W,2^FS" + strings.Repeat("^FO20,20^GB760,40,2^FS", 50) + "^XZ",
		"QR feito de caixas":    "^XA" + strings.Repeat("^FO10,10^GB6,6,6^FS", 5000) + "^XZ",
		"círculo e diagonal":    "^XA^FO10,10^GC4095,20,B^FS^FO0,0^GD800,1200,4,B,L^FS^XZ",
	}
	for name, raw := range cases {
		if err := checkLimits(raw, 800, 1200); err != nil {
			t.Errorf("%s: não deveria recusar: %v", name, err)
		}
	}
	if glyphCacheBytes(MaxFontDots, builtinEmW, builtinEmH) > maxGlyphCache {
		t.Fatal("MaxFontDots passa do orçamento do cache de letras")
	}
}

// Os exemplos que vêm com o app continuam desenhando.
func TestExamplesStillRender(t *testing.T) {
	paths, _ := filepath.Glob("../../exemplos/*.zpl")
	if len(paths) == 0 {
		t.Skip("sem exemplos")
	}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		doc := zpl.Parse(string(data))
		for _, l := range doc.Labels {
			if _, err := Image(Request{Preamble: doc.Preamble, Raw: l.Raw, Label: l}); err != nil {
				t.Errorf("%s: %v", filepath.Base(p), err)
			}
		}
	}
}

// Pânicos do zebrash viram erro em vez de derrubar o app.
func TestImageRecoversFromPanics(t *testing.T) {
	size := &zpl.Size{WidthMM: 50, HeightMM: 50, Columns: 1}
	for _, raw := range []string{
		"^XA^FO10,10^BCN,50^FDPEDIDO-Ç01^FS^XZ",
		"^XA^FO10,10^BCN,50^FDá1^FS^XZ",
		"^XA^FO10,10^BCN,50^FD\x000^FS^XZ",
		"^BC^FD\x000^FS^XZ",
		"^AN,3030,E:FONT.TTF^FDx^FS^XZ",
		"^XA^FO10,10^A\xe8\x03,3030^FDhello^FS^XZ",
		"^XA^FO0,0^GFA,1,1,0,FF^FS^XZ",
		" CTx^XA^XZ",
	} {
		func() {
			defer func() {
				if p := recover(); p != nil {
					t.Errorf("pânico escapou com %q: %v", raw, p)
				}
			}()
			_, _ = Image(Request{Raw: raw, Adjust: zpl.Adjust{Size: size}})
		}()
	}
	if _, err := Image(Request{Raw: "^XA^FO10,10^BCN,50^FDPEDIDO-Ç01^FS^XZ", Adjust: zpl.Adjust{Size: size}}); err == nil {
		t.Log("o zebrash desenhou o Code 128 com acento (o pânico foi corrigido na biblioteca)")
	}
}

// Tamanhos de etiqueta absurdos (do arquivo, do usuário ou inválidos) são recusados por Image.
// Os tamanhos aqui são pequenos em área, para o teste não pesar se a conferência sumir.
func TestImageRejectsBadCanvas(t *testing.T) {
	for _, s := range []zpl.Size{{WidthMM: 1001, HeightMM: 1}, {WidthMM: math.NaN(), HeightMM: 10}, {WidthMM: math.Inf(1), HeightMM: 10}, {WidthMM: -5, HeightMM: 10}} {
		if _, err := Image(Request{Raw: "^XA^FO0,0^GB10,10,1^FS^XZ", Adjust: zpl.Adjust{Size: &s}}); err == nil {
			t.Errorf("tamanho %+v deveria ser recusado", s)
		}
	}
	doc := zpl.Parse("^XA^PW64001^LL1^FO0,0^FDx^FS^XZ")
	if _, err := Image(Request{Raw: doc.Labels[0].Raw, Label: doc.Labels[0]}); err == nil {
		t.Error("^PW64001 deveria ser recusado")
	}
}

// ^LS/^LT enormes deixam a etiqueta em branco, sem estourar as contas.
func TestShiftOverflow(t *testing.T) {
	size := &zpl.Size{WidthMM: 20, HeightMM: 20, Columns: 1}
	for _, raw := range []string{
		"^XA^LS-9223372036854775808^LT9223372036854775807^FO10,10^GB50,50,3^FS^XZ",
		"^XA^LS9223372036854775807^LT-9223372036854775808^FO10,10^GB50,50,3^FS^XZ",
	} {
		img, err := Image(Request{Raw: raw, Adjust: zpl.Adjust{Size: size}, Shift: true})
		if err != nil {
			t.Fatal(err)
		}
		if _, _, _, _, found := ContentBox(img); found {
			t.Errorf("%q: o desenho deveria ter saído da etiqueta", raw)
		}
	}
}
