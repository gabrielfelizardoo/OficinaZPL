package zpl

import (
	"reflect"
	"strings"
	"testing"
)

func TestGuard(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		want    string
		labels  int
		removed []string
	}{
		{"etiqueta comum passa igual", "^XA^PW812^LL1218^FO10,10^A0N,30,30^FDPedido 123^FS^XZ", "^XA^PW812^LL1218^FO10,10^A0N,30,30^FDPedido 123^FS^XZ", 1, nil},
		{"^PQ conta", "^XA^FDa^FS^PQ5,0,1,Y^XZ^XA^FDb^FS^XZ", "^XA^FDa^FS^PQ5,0,1,Y^XZ^XA^FDb^FS^XZ", 6, nil},
		{"gravar configuração sai", "^XA^MNW^JUS^XZ", "^XA^MNW^XZ", 1, []string{"^JU"}},
		{"reiniciar e rede saem", "~JR^XA^NS^NC1^KPsenha^FDx^FS^XZ", "^XA^FDx^FS^XZ", 1, []string{"~JR", "^NS", "^NC", "^KP"}},
		{"minúsculas e quebra de linha no meio", "^xa^j\r\nus^fdok^fs^xz", "^xa^fdok^fs^xz", 1, []string{"^JU"}},
		{"troca do caractere de comando sai", "^XA^CC+^FDx^FS+JUS^XZ", "^XA^FDx^FS+JUS^XZ", 1, []string{"^CC"}},
		{"gráfico na memória R: passa", "~DGR:LOGO.GRF,2,1,FF00\n^XA^XGR:LOGO.GRF,1,1^FS^IDR:LOGO.GRF^FS^XZ", "~DGR:LOGO.GRF,2,1,FF00\n^XA^XGR:LOGO.GRF,1,1^FS^IDR:LOGO.GRF^FS^XZ", 1, nil},
		{"gráfico na flash sai", "~DGE:LOGO.GRF,2,1,FF00\n^XA^IDE:*.*^FS^DFE:FMT.ZPL^FS^XZ", "^XA^FS^FS^XZ", 1, []string{"~DG", "^ID", "^DF"}},
		{"Set-Get-Do fora do formato sai", "! U1 setvar \"device.reset\" \"\"\r\n^XA^FDok^FS^XZ\r\n! U1 do \"device.restore_defaults\" \"all\"\r\n{}{\"device.reset\":null}", "^XA^FDok^FS^XZ\r\n", 1, nil},
		{"Set-Get-Do grudado num ~ fora do formato sai", "~SD15! U1 setvar \"x\" \"y\"\n^XA^XZ", "~SD15^XA^XZ", 1, nil},
		{"Set-Get-Do em linha própria dentro do formato sai", "^XA^FDok^FS\n! U1 setvar \"x\" \"y\"\n^XZ", "^XA^FDok^FS\n^XZ", 1, nil},
		{"exclamação no texto da etiqueta fica", "^XA^FDOferta! Use o cupom^FS^XZ", "^XA^FDOferta! Use o cupom^FS^XZ", 1, nil},
		{"fonte para baixar sai", "~DTR:FONTE.TTF,3,ABC^XA^XZ", "^XA^XZ", 1, []string{"~DT"}},
		{"formato sem ^XZ ainda conta", "^XA^FDx^FS^PQ3", "^XA^FDx^FS^PQ3", 3, nil},
	}
	for _, c := range cases {
		g := Guard([]byte(c.in))
		if string(g.Data) != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, g.Data, c.want)
		}
		if g.Labels != c.labels {
			t.Errorf("%s: %d etiquetas, esperava %d", c.name, g.Labels, c.labels)
		}
		if !reflect.DeepEqual(g.Removed, c.removed) {
			t.Errorf("%s: tirou %v, esperava %v", c.name, g.Removed, c.removed)
		}
	}
}

// Nada que a impressora leria como comando bloqueado pode sobrar, mesmo em texto misturado.
func FuzzGuard(f *testing.F) {
	f.Add("^XA^JUS^XZ")
	f.Add("~JR^xa^c\nc+^FD+JUS^FS^XZ")
	f.Add("^XA^FDa! U1 x^FS\n! U1 setvar^XZ")
	f.Fuzz(func(t *testing.T, s string) {
		g := Guard([]byte(s))
		again := Guard(g.Data)
		if len(again.Removed) != 0 {
			t.Fatalf("sobrou %v em %q", again.Removed, g.Data)
		}
		if strings.Count(string(again.Data), "") != strings.Count(string(g.Data), "") {
			t.Fatalf("segunda passada mudou o texto: %q -> %q", g.Data, again.Data)
		}
	})
}
