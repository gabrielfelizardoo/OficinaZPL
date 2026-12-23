package main

import (
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
)

// GetSettings devolve uma cópia da struct, mas mapas e listas são os mesmos do app. Quem
// muda as preferências precisa trocar por cópias novas: a cópia que a tela já tem não pode mudar.
func TestSettingsCopiesDoNotChangeUnderneath(t *testing.T) {
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	a := &App{store: store.Open(), settings: store.Settings{
		Languages:   map[string]store.PrinterLang{"Elgin": {Lang: "zpl"}},
		Calibration: map[string]store.Calib{store.CalibKey("Elgin", "r1"): {UpMM: 1}},
		Sizes:       []store.LabelSize{{ID: "r1", Name: "Caneca", WidthMM: 40, HeightMM: 25, Columns: 1}},
		NetPrinters: []store.NetPrinter{{Name: "Balcão", Host: "192.168.0.50", Port: 9100}, {Name: "Caixa", Host: "192.168.0.51", Port: 9100}},
	}}
	snap := a.GetSettings()

	a.SetPrinterLanguage("Elgin", "tspl", true, 3)
	a.SetCalibration("Elgin", "r1", store.Calib{UpMM: 5})
	a.SetCalibration("Elgin", "r2", store.Calib{RightMM: 2})
	a.SaveSize(store.LabelSize{ID: "r1", Name: "Caneca grande", WidthMM: 50, HeightMM: 25, Columns: 1})
	a.RemoveNetPrinter("Balcão")
	a.AddNetPrinter("Expedição", "192.168.0.52", 9100)
	a.DeleteSize("r1")

	if snap.Languages["Elgin"].Lang != "zpl" {
		t.Errorf("idioma mudou na cópia: %+v", snap.Languages)
	}
	if snap.Calibration[store.CalibKey("Elgin", "r1")].UpMM != 1 || len(snap.Calibration) != 1 {
		t.Errorf("calibração mudou na cópia: %+v", snap.Calibration)
	}
	if snap.Sizes[0].Name != "Caneca" || len(snap.Sizes) != 1 {
		t.Errorf("rolo mudou na cópia: %+v", snap.Sizes)
	}
	if len(snap.NetPrinters) != 2 || snap.NetPrinters[0].Name != "Balcão" || snap.NetPrinters[1].Name != "Caixa" {
		t.Errorf("impressoras de rede mudaram na cópia: %+v", snap.NetPrinters)
	}
}
