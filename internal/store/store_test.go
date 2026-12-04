package store

import "testing"

func TestMigrateOldAdjustBecomesPrinterCalibration(t *testing.T) {
	s := Settings{Preset: "duas", Printer: "Termica_TSPL", UpMM: 1, RightMM: 4}
	s.Migrate()
	if got := s.CalibFor("Termica_TSPL", "duas"); got != (Calib{UpMM: 1, RightMM: 4}) {
		t.Fatalf("calibração migrada errada: %+v", got)
	}
	if a := s.AdjustFor("Elgin"); a.UpMM != 0 || a.RightMM != 0 {
		t.Fatalf("outra impressora não deveria herdar o ajuste: %+v", a)
	}
	if a := s.AdjustFor("Termica_TSPL"); a.RightMM != 4 || a.Size == nil || a.Size.PitchMM != 41.25 || a.Size.LabelWidthMM() != 40 {
		t.Fatalf("ajuste/tamanho errado: %+v %+v", a, a.Size)
	}
	if s.UpMM != 0 || s.RightMM != 0 {
		t.Fatal("campos antigos deveriam ser zerados")
	}
}

func TestMigrateCustomSizeBecomesRoll(t *testing.T) {
	s := Settings{Preset: "personalizado", CustomW: 60, CustomH: 30, CustomCol: 2}
	s.Migrate()
	l, ok := s.Roll()
	if !ok || l.WidthMM != 30 || l.Columns != 2 || l.HeightMM != 30 {
		t.Fatalf("rolo personalizado não migrou: %+v %v", l, ok)
	}
	if len(s.Sizes) != 4 {
		t.Fatalf("esperava os 3 padrões + o personalizado, veio %d", len(s.Sizes))
	}
}

func TestDeletedPresetFallsBackToAuto(t *testing.T) {
	s := Settings{Preset: "sumiu", Sizes: DefaultSizes()}
	s.Migrate()
	if s.Preset != "auto" || s.Size() != nil {
		t.Fatalf("rolo inexistente deveria virar automático: %q", s.Preset)
	}
}
