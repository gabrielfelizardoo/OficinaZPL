package zpl

import (
	"reflect"
	"testing"
)

// ~DY: só gráfico em texto na memória R: (formato A, extensão G) passa. Dados binários saem.
func TestGuardDYGraphicText(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		want    string
		removed []string
	}{
		{"gráfico hexadecimal na R: passa", "~DYR:LOGO,A,G,8,1,FF00FF00\n^XA^XGR:LOGO.GRF,1,1^FS^XZ", "~DYR:LOGO,A,G,8,1,FF00FF00\n^XA^XGR:LOGO.GRF,1,1^FS^XZ", nil},
		{"Z64 na R: passa", "~DYR:LOGO,A,G,10,1,:Z64:AAAA:ABCD\n^XA^XZ", "~DYR:LOGO,A,G,10,1,:Z64:AAAA:ABCD\n^XA^XZ", nil},
		{"B64 na R: passa", "~DYR:LOGO,A,G,10,1,:B64:AAAA\n^XA^XZ", "~DYR:LOGO,A,G,10,1,:B64:AAAA\n^XA^XZ", nil},
		{"gráfico na E: sai", "~DYE:LOGO,A,G,8,1,FF00FF00\n^XA^XZ", "^XA^XZ", []string{"~DY"}},
		{"formato binário sai", "~DYR:LOGO,B,G,8,1,FF00FF00\n^XA^XZ", "^XA^XZ", []string{"~DY"}},
		{"extensão de fonte sai", "~DYR:FONTE,A,T,8,1,FF00FF00\n^XA^XZ", "^XA^XZ", []string{"~DY"}},
		{"dados com bytes não hexadecimais saem", "~DYR:LOGO,A,G,8,1,\x80\x81\n^XA^XZ", "^XA^XZ", []string{"~DY"}},
	}
	for _, c := range cases {
		g := Guard([]byte(c.in))
		if string(g.Data) != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, g.Data, c.want)
		}
		if !reflect.DeepEqual(g.Removed, c.removed) {
			t.Errorf("%s: tirou %v, esperava %v", c.name, g.Removed, c.removed)
		}
	}
}
