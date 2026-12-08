package main

import (
	"reflect"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// A tela principal salva a cópia das preferências que carregou ao abrir. O que mudou
// depois em outras telas (site autorizado, pasta monitorada, modo Browser Print…)
// não pode ser desfeito por isso.
func TestSaveFromStaleScreenKeepsOwnedSettings(t *testing.T) {
	cur := store.Settings{
		Printer: "Elgin_L42DT", Separator: zpl.SeparatorNone, Speed: 4,
		NetPrinters:  []store.NetPrinter{{Name: "Expedição", Host: "192.168.0.50", Port: 9100}},
		Languages:    map[string]store.PrinterLang{"Elgin_L42DT": {Lang: "tspl"}},
		WatchEnabled: true, WatchDir: "/etiquetas", WatchPDFPrinter: "Laser",
		ServerEnabled: true, ServerPort: 8787, ServerPIN: "4321",
		BridgeEnabled: true, BridgeOrigins: []string{"https://loja.exemplo"},
		BrowserPrintEnabled: true, StationQty: 12, UpdatesOff: true, BackupExtraDir: "/nuvem",
		NewsSeen: "0.2.11",
	}
	// cópia antiga da tela, com o separador e a velocidade mudados agora
	stale := store.Settings{Printer: "Zebra_ZD220", Separator: zpl.SeparatorBlank, Speed: 2, Language: "en", ServerPort: 8787}
	keepOwnedSettings(&stale, cur)

	if stale.Printer != "Zebra_ZD220" || stale.Separator != zpl.SeparatorBlank || stale.Speed != 2 || stale.Language != "en" {
		t.Fatalf("o que a tela mudou deveria valer: %+v", stale)
	}
	want := cur
	want.Printer, want.Separator, want.Speed, want.Language = stale.Printer, stale.Separator, stale.Speed, stale.Language
	if !reflect.DeepEqual(stale, want) {
		t.Fatalf("preferências de outras telas se perderam:\n tem  %+v\n quer %+v", stale, want)
	}
}
