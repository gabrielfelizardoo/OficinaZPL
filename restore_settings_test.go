package main

import (
	"reflect"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
)

// Uma cópia de segurança (que pode ter vindo de outro computador ou da nuvem) só traz as
// preferências de impressão; o resto continua como está.
func TestRestorableSettings(t *testing.T) {
	cur := store.Settings{
		Printer: "Elgin", ServerPort: 8787, ServerPIN: "482910", WatchDir: "/home/loja/etiquetas",
		BridgeOrigins: []string{"https://loja.com.br"}, NetPrinters: []store.NetPrinter{{Name: "Expedição", Host: "192.168.0.50", Port: 9100}},
		BackupExtraDir: "/nuvem", Seeded: 3,
	}
	from := store.Settings{
		Printer: "Zebra", Speed: 4, Darkness: 20, Sizes: []store.LabelSize{{ID: "r1", Name: "100x150"}},
		ServerEnabled: true, ServerPort: 80, ServerPIN: "",
		BridgeEnabled: true, BridgeOrigins: []string{"https://outro.example"}, BrowserPrintEnabled: true,
		WatchEnabled: true, WatchDir: "/tmp/x", WatchPDFPrinter: "PDF",
		NetPrinters: []store.NetPrinter{{Name: "Expedição", Host: "203.0.113.9", Port: 9100}},
		UpdatesOff:  true, BackupExtraDir: "/outra", Seeded: 1,
	}
	got := restorableSettings(from, cur)
	if got.Printer != "Zebra" || got.Speed != 4 || got.Darkness != 20 || len(got.Sizes) != 1 {
		t.Fatalf("as preferências de impressão deveriam voltar: %+v", got)
	}
	keep := cur
	keep.Printer, keep.Speed, keep.Darkness, keep.Sizes = got.Printer, got.Speed, got.Darkness, got.Sizes
	if !reflect.DeepEqual(got, keep) {
		t.Fatalf("algo além das preferências de impressão voltou:\n got %+v\nwant %+v", got, keep)
	}
}
