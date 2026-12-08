package main

import (
	"context"
	"errors"
	"net/netip"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
)

func TestOutsideLAN(t *testing.T) {
	old := lookupHost
	defer func() { lookupHost = old }()
	lookupHost = func(_ context.Context, host string) ([]netip.Addr, error) {
		switch host {
		case "impressora.local":
			return []netip.Addr{netip.MustParseAddr("192.168.0.40")}, nil
		case "fora.example":
			return []netip.Addr{netip.MustParseAddr("203.0.113.9")}, nil
		}
		return nil, errors.New("não existe")
	}
	for host, outside := range map[string]bool{
		"192.168.0.50": false, "10.1.2.3": false, "172.16.9.9": false, "127.0.0.1": false, "fe80::1": false, "[fd00::5]": false,
		"203.0.113.9": true, "8.8.8.8": true, "impressora.local": false, "fora.example": true, "sumiu.example": true,
	} {
		far, err := outsideLAN(host)
		if err != nil || (far != "") != outside {
			t.Errorf("%s: %q %v, esperava fora=%v", host, far, err, outside)
		}
	}
	if _, err := outsideLAN("x/../y"); err == nil {
		t.Error("endereço com barra deveria ser recusado")
	}
}

// Sem a confirmação na janela do sistema, uma impressora na internet não é cadastrada.
func TestAddNetPrinterOutsideLANNeedsNativeConfirm(t *testing.T) {
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	a := &App{store: store.Open()}
	if r := a.AddNetPrinter("Fora", "8.8.8.8", 9100); r.OK {
		t.Fatal("não deveria cadastrar sem confirmar")
	}
	if len(a.settings.NetPrinters) != 0 || a.settings.Printer != "" {
		t.Fatalf("nada deveria mudar: %+v", a.settings)
	}
	if r := a.AddNetPrinter("Expedição", "192.168.0.50", 9100); !r.OK {
		t.Fatalf("rede local deveria cadastrar: %+v", r)
	}
}
