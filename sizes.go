package main

import (
	"encoding/base64"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// ---------- tamanhos (rolos) e calibração ----------

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// SaveSize cria (ID vazio) ou altera um rolo.
func (a *App) SaveSize(l store.LabelSize) Result {
	l.Name = strings.TrimSpace(l.Name)
	switch {
	case l.Name == "":
		return fail("dê um nome ao rolo")
	case l.WidthMM < 5 || l.WidthMM > 250 || l.HeightMM < 5 || l.HeightMM > 500:
		return fail("confira a largura e a altura da etiqueta (em milímetros)")
	case l.Columns < 1 || l.Columns > 4:
		return fail("o rolo pode ter de 1 a 4 colunas")
	case l.ColGapMM < 0 || l.ColGapMM > 30 || l.RowGapMM < 0 || l.RowGapMM > 30:
		return fail("os vãos entre etiquetas vão de 0 a 30 mm")
	}
	l.WidthMM, l.HeightMM, l.ColGapMM, l.RowGapMM = round1(l.WidthMM), round1(l.HeightMM), round1(l.ColGapMM), round1(l.RowGapMM)
	if l.Columns == 1 {
		l.ColGapMM = 0
	}
	a.mu.Lock()
	found := false
	// lista nova: a cópia que GetSettings já devolveu não pode mudar junto
	sizes := slices.Clone(a.settings.Sizes)
	for i, s := range sizes {
		if s.ID == l.ID && l.ID != "" {
			sizes[i] = l
			found = true
		} else if strings.EqualFold(s.Name, l.Name) {
			a.mu.Unlock()
			return fail("já existe um rolo chamado %q", l.Name)
		}
	}
	if !found {
		l.ID = "r" + newID()
		sizes = append(sizes, l)
	}
	a.settings.Sizes = sizes
	st := a.settings
	a.mu.Unlock()
	if err := a.store.SaveSettings(st); err != nil {
		return fail("não consegui salvar: %v", err)
	}
	return Result{OK: true, Message: "Rolo salvo.", ID: l.ID}
}

// DeleteSize apaga um rolo e as calibrações dele.
func (a *App) DeleteSize(id string) Result {
	a.mu.Lock()
	out := a.settings.Sizes[:0:0]
	for _, s := range a.settings.Sizes {
		if s.ID != id {
			out = append(out, s)
		}
	}
	a.settings.Sizes = out
	cal := maps.Clone(a.settings.Calibration) // mapa novo (ver SaveSize)
	for k := range cal {
		if strings.HasSuffix(k, "|"+id) {
			delete(cal, k)
		}
	}
	a.settings.Calibration = cal
	if a.settings.Preset == id {
		a.settings.Preset = "auto"
	}
	st := a.settings
	a.mu.Unlock()
	if err := a.store.SaveSettings(st); err != nil {
		return fail("não consegui salvar: %v", err)
	}
	return ok("Rolo apagado.")
}

// SetCalibration guarda o ajuste de uma impressora com um rolo ("auto" = tamanho do arquivo).
func (a *App) SetCalibration(printer, sizeID string, c store.Calib) Result {
	if printer == "" {
		return fail("escolha uma impressora")
	}
	c.UpMM = math.Max(-15, math.Min(15, round1(c.UpMM)))
	c.RightMM = math.Max(-15, math.Min(15, round1(c.RightMM)))
	a.mu.Lock()
	key := store.CalibKey(printer, sizeID)
	cal := maps.Clone(a.settings.Calibration) // mapa novo (ver SaveSize)
	if cal == nil {
		cal = map[string]store.Calib{}
	}
	if c == (store.Calib{}) {
		delete(cal, key)
	} else {
		cal[key] = c
	}
	a.settings.Calibration = cal
	st := a.settings
	a.mu.Unlock()
	if err := a.store.SaveSettings(st); err != nil {
		return fail("não consegui salvar: %v", err)
	}
	return ok("")
}

func (a *App) sizeByID(id string) (store.LabelSize, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	l, found := a.settings.FindSize(id)
	if !found {
		return l, fmt.Errorf("rolo não encontrado")
	}
	return l, nil
}

// SizeTestPreview desenha a etiqueta de teste do rolo como deve sair no papel.
func (a *App) SizeTestPreview(id string, width int) (string, error) {
	l, err := a.sizeByID(id)
	if err != nil {
		return "", err
	}
	size := l.ZPL()
	img, err := render.Image(render.Request{Raw: zpl.AlignmentLabel(size), Adjust: zpl.Adjust{Size: &size}})
	if err != nil {
		return "", err
	}
	data, err := render.PNG(render.Thumbnail(withLabelOutlines(img, size), clampWidth(width)))
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data), nil
}

// PrintSizeTest imprime a etiqueta de teste do rolo na impressora, com a calibração dela.
func (a *App) PrintSizeTest(printerName, id string) Result {
	l, err := a.sizeByID(id)
	if err != nil {
		return fail("%v", err)
	}
	if printerName == "" {
		return fail("escolha uma impressora")
	}
	size := l.ZPL()
	a.mu.Lock()
	c := a.settings.CalibFor(printerName, id)
	adj := zpl.Adjust{Size: &size, UpMM: c.UpMM, RightMM: c.RightMM, Speed: a.settings.Speed, Darkness: a.settings.Darkness}
	a.mu.Unlock()
	if err := a.deliverRoll(printerName, "Teste de alinhamento", []byte(adj.Apply(zpl.AlignmentLabel(size))), &l); err != nil {
		return fail("%v", err)
	}
	return ok("Etiqueta de teste enviada para %s.", printerName)
}

// MeasureRoll pede para a impressora medir o rolo pelo sensor.
func (a *App) MeasureRoll(printerName, id string) Result {
	l, err := a.sizeByID(id)
	if err != nil {
		return fail("%v", err)
	}
	if printerName == "" {
		return fail("escolha uma impressora")
	}
	if err := a.deliverRoll(printerName, "Calibração", []byte(zpl.CalibrateCommand), &l); err != nil {
		return fail("%v", err)
	}
	return ok("Pedido de medição enviado para %s. A impressora deve puxar algumas etiquetas.", printerName)
}
