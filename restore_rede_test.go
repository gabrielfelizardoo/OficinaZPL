package main

import (
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
)

// Impressora de rede da cópia só volta se está cadastrada neste computador; senão fica a atual.
func TestRestorableSettingsNetPrinter(t *testing.T) {
	cur := store.Settings{Printer: "Elgin", NetPrinters: []store.NetPrinter{{Name: "Expedição", Host: "192.168.0.50", Port: 9100}}}

	from := store.Settings{Printer: "rede:Balcão"} // não cadastrada aqui
	if got := restorableSettings(from, cur); got.Printer != "Elgin" {
		t.Fatalf("impressora de rede que não existe aqui não deveria trocar a atual: %q", got.Printer)
	}

	from = store.Settings{Printer: "rede:Expedição"} // cadastrada aqui
	if got := restorableSettings(from, cur); got.Printer != "rede:Expedição" {
		t.Fatalf("impressora de rede cadastrada deveria voltar: %q", got.Printer)
	}
}
