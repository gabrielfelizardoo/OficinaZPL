package main

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
	"github.com/gabrielfelizardoo/oficinazpl/internal/printer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// convertLanguage transforma um trabalho ZPL em TSPL ou EPL para impressoras que não entendem ZPL.
// Cada etiqueta é desenhada (como na prévia) e enviada como imagem.
// roll é o tamanho da linha do rolo escolhido (nil = automático); a calibração usa ele.
func convertLanguage(data []byte, lang store.PrinterLang, roll *zpl.Size) ([]byte, error) {
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte(zpl.CalibrateCommand)) {
		// Calibrar: cada linguagem tem o seu comando para medir etiqueta e espaço entre elas.
		switch lang.Lang {
		case "tspl":
			// Algumas TSPL só medem quando já sabem o tamanho e o vão do rolo.
			var b bytes.Buffer
			if roll != nil {
				gap := lang.GapMM
				if gap <= 0 {
					gap = 2
				}
				fmt.Fprintf(&b, "SIZE %g mm,%g mm\r\nGAP %g mm,0\r\n", roll.WidthMM, roll.HeightMM, gap)
			}
			b.WriteString("GAPDETECT\r\n")
			return b.Bytes(), nil
		case "epl":
			return []byte("\nxa\n"), nil
		}
	}
	doc := zpl.Parse(string(data))
	if len(doc.Labels) == 0 {
		return nil, fmt.Errorf("nada para converter para %s", lang.Lang)
	}
	// TSPL sem vão configurado usa 2 mm. EPL sem vão passa 0: graphic.EPL usa os 24 pontos de
	// sempre (2 mm viraria 16 pontos, pouco para a Zebra).
	gap := lang.GapMM
	if gap <= 0 && lang.Lang == "tspl" {
		gap = 2
	}
	for _, l := range doc.Labels {
		if err := notDrawable(l.Index+1, l.Context+l.Raw, "nesta impressora ("+strings.ToUpper(lang.Lang)+")", "Use uma impressora ZPL."); err != nil {
			return nil, err
		}
	}
	var out bytes.Buffer
	// Tamanho de cada etiqueta: o que o arquivo declara; senão o rolo escolhido (a impressora
	// precisa saber). O separador sem tamanho usa o das etiquetas do trabalho.
	jobW, jobH := 0.0, 0.0
	for _, l := range doc.Labels {
		if !l.IsSeparator && declaresSize(l) {
			jobW, jobH = l.LabelSizeMM()
			break
		}
	}
	// Velocidade e densidade pedidas no trabalho (^PR, ~SD) vão nos comandos da outra linguagem.
	speed, dark := zpl.SpeedDarknessOf(string(data))
	switch lang.Lang {
	case "tspl":
		if speed > 0 {
			fmt.Fprintf(&out, "SPEED %d\r\n", speed)
		}
		if dark > 0 {
			fmt.Fprintf(&out, "DENSITY %d\r\n", dark)
		}
	case "epl":
		if speed > 0 {
			fmt.Fprintf(&out, "\nS%d\n", min(speed, 6))
		}
		if dark > 0 {
			fmt.Fprintf(&out, "\nD%d\n", dark)
		}
	}
	for _, l := range doc.Labels {
		var size *zpl.Size // nil = o desenho usa o tamanho que a própria etiqueta declara
		if !declaresSize(l) {
			switch {
			case l.IsSeparator && jobW > 0:
				size = &zpl.Size{WidthMM: jobW, HeightMM: jobH, Columns: 1}
			case roll != nil:
				size = roll
			default:
				return nil, errors.New(sizeNeededMsg)
			}
		}
		if err := checkSerial(l); err != nil {
			return nil, err
		}
		runs := zpl.SerialRuns(l.Raw, l.Context)
		for i, run := range runs {
			m, err := labelMonoAt(l, size, run.Step)
			if err != nil {
				return nil, fmt.Errorf("não consegui converter a etiqueta %d: %v", l.Index+1, err)
			}
			// Cada número é uma imagem à parte, e o trabalho inteiro fica na memória.
			if i == 0 && len(runs) > 1 && out.Len()+len(runs)*m.BytesPerRow()*m.H > maxSerialBytes {
				return nil, fmt.Errorf("a etiqueta %d pede %d números diferentes, demais para esta impressora de uma vez: imprima em partes", l.Index+1, len(runs))
			}
			w, h := float64(m.W)/zpl.DotsPerMM, float64(m.H)/zpl.DotsPerMM
			switch lang.Lang {
			case "tspl":
				// ^PQ do próprio arquivo: a impressora solta essas cópias (o mesmo que o driver faz).
				out.Write(graphic.TSPL(m, w, h, gap, lang.Invert, run.Copies))
			case "epl":
				out.Write(graphic.EPL(m, w, h, gap, lang.Invert, run.Copies))
			}
		}
	}
	return out.Bytes(), nil
}

// maxSerialBytes limita o trabalho em TSPL ou EPL de uma etiqueta que numera sozinha (^SN e ^SF).
const maxSerialBytes = 256 << 20

// checkSerial confere a numeração do próprio arquivo antes de sair qualquer etiqueta: a quantidade,
// e se o último número existe (uma contagem para baixo pode passar de zero no meio).
func checkSerial(l zpl.Label) error {
	if !zpl.Serialized(l.Raw, l.Context) {
		return nil
	}
	if err := tooMany(zpl.Copies(l.Raw)); err != nil {
		return err
	}
	runs := zpl.SerialRuns(l.Raw, l.Context)
	_, err := zpl.SerialStep(zpl.ExpandFormats(l.Raw, l.Context), runs[len(runs)-1].Step)
	return err
}

// sizeNeededMsg é o aviso quando a impressora precisa do tamanho e nem o arquivo nem o painel dizem.
const sizeNeededMsg = "escolha o tamanho da etiqueta (o rolo que está na impressora) no painel ao lado: esta impressora precisa saber"

// declaresSize diz se a etiqueta traz o tamanho no próprio arquivo (^PW e ^LL).
func declaresSize(l zpl.Label) bool { return l.WidthDots > 0 && l.HeightDots > 0 }

// printByDriver imprime pelo driver normal da impressora: cada etiqueta é desenhada (como na
// prévia) e vai como uma página do tamanho dela. Etiquetas repetidas são desenhadas uma vez só.
func printByDriver(queue, title string, data []byte) error {
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("~JC")) {
		return fmt.Errorf("a calibração só existe em ZPL; no modo PDF use o botão da própria impressora ou o driver")
	}
	doc := zpl.Parse(string(data))
	if len(doc.Labels) == 0 {
		return fmt.Errorf("nenhuma etiqueta para imprimir")
	}
	total := 0
	for _, l := range doc.Labels {
		if err := notDrawable(l.Index+1, l.Context+l.Raw, "nesta impressora (pelo driver)", "Use uma impressora ZPL."); err != nil {
			return err
		}
		if err := checkSerial(l); err != nil {
			return err
		}
		total += zpl.Copies(l.Raw)
	}
	if err := tooMany(total); err != nil { // cada cópia é uma página desenhada
		return err
	}
	job, err := printer.StartLabels(queue, title)
	if err != nil {
		return printerErr(err)
	}
	for _, l := range doc.Labels {
		// Uma etiqueta com ^PQ sai tantas vezes: a imagem é desenhada uma vez e repetida. Se o arquivo
		// numera sozinho (^SN e ^SF), cada número é um desenho.
		for _, run := range zpl.SerialRuns(l.Raw, l.Context) {
			key := fmt.Sprintf("%d\x00%s\x00%s", run.Step, l.Context, l.Raw)
			var m *graphic.Mono
			if !job.Has(key) {
				mono, err := labelMonoAt(l, nil, run.Step)
				if err != nil {
					job.Abort()
					return fmt.Errorf("não consegui desenhar a etiqueta %d: %v", l.Index+1, err)
				}
				m = &mono
			}
			for k := 0; k < run.Copies; k++ {
				if err := job.Add(key, m); err != nil {
					job.Abort()
					return printerErr(err)
				}
				m = nil
			}
		}
	}
	return printerErr(job.Close())
}

// notDrawable recusa a etiqueta que usa código ou comando que o app não sabe desenhar (ex.: GS1
// DataBar): sem desenho, a impressora ou o PDF sairia sem ele. n é o número da etiqueta, where
// diz para onde ela iria e tail é o conselho a seguir (vazio = nenhum).
func notDrawable(n int, raw, where, tail string) error {
	names := render.Unsupported(raw)
	if len(names) == 0 {
		return nil
	}
	msg := fmt.Sprintf("a etiqueta %d usa %s, que o app não sabe desenhar; %s ela sairia sem isso.", n, strings.Join(names, ", "), where)
	if tail != "" {
		msg += " " + tail
	}
	return errors.New(msg)
}

// labelMonoAt desenha a etiqueta em preto e branco para mandar como imagem, já com o ajuste de
// posição do painel aplicado. Só leva os gráficos e modelos que ela usa. size é o tamanho (nil = o que
// a etiqueta declara ou o automático) e serial, o passo da numeração do próprio arquivo (0 = primeira).
func labelMonoAt(l zpl.Label, size *zpl.Size, serial int) (graphic.Mono, error) {
	img, err := render.Image(render.Request{Preamble: l.Context, Raw: l.Raw, Adjust: zpl.Adjust{Size: size}, Label: l, Shift: true, Serial: serial})
	if err != nil {
		return graphic.Mono{}, err
	}
	return graphic.ToMono(img, 0, false), nil
}
