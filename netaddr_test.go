package main

import (
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
)

// Endereço com porta (IP:porta) é separado; a porta do endereço vale só se o campo porta
// estiver em 0 ou em 9100 (o padrão).
func TestNetAddressSplitsPort(t *testing.T) {
	cases := []struct {
		host     string
		port     int
		wantHost string
		wantPort int
	}{
		{"192.168.0.50", 0, "192.168.0.50", 0},
		{"192.168.0.50:9100", 0, "192.168.0.50", 9100},
		{"192.168.0.50:9200", 9100, "192.168.0.50", 9200},
		{"192.168.0.50:9200", 9300, "192.168.0.50", 9300},
		{"[::1]:9100", 0, "::1", 9100},
		{"impressora.local:9100", 9100, "impressora.local", 9100},
		{"fe80::1", 0, "fe80::1", 0},
	}
	for _, c := range cases {
		h, p, err := netAddress(c.host, c.port)
		if err != nil || h != c.wantHost || p != c.wantPort {
			t.Errorf("netAddress(%q, %d) = %q, %d, %v; quero %q, %d", c.host, c.port, h, p, err, c.wantHost, c.wantPort)
		}
	}
	for _, bad := range []string{"http://192.168.0.50", "https://impressora.local:9100", "192.168.0.50:abc", "192.168.0.50:70000"} {
		if _, _, err := netAddress(bad, 0); err == nil {
			t.Errorf("%q deveria ser recusado", bad)
		}
	}
}

func TestAddNetPrinterAcceptsAddressWithPort(t *testing.T) {
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	a := &App{store: store.Open()}
	if r := a.AddNetPrinter("Expedição", "192.168.0.50:9100", 0); !r.OK {
		t.Fatalf("endereço com porta deveria cadastrar: %+v", r)
	}
	p := a.settings.NetPrinters[0]
	if p.Host != "192.168.0.50" || p.Port != 9100 {
		t.Fatalf("cadastro: %+v", p)
	}
	r := a.AddNetPrinter("Balcão", "http://192.168.0.51", 9100)
	if r.OK || !strings.Contains(r.Message, "http://") {
		t.Fatalf("http:// deveria dar erro claro: %+v", r)
	}
}
