//go:build !windows

// Package printer lista impressoras e envia dados "crus" (RAW) para elas.
// No macOS e no Linux usa o CUPS (comandos lpstat e lp).
package printer

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
	"github.com/gabrielfelizardoo/oficinazpl/internal/pdf"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// List devolve os nomes das filas de impressão.
func List() ([]string, error) {
	out, err := exec.Command("lpstat", "-e").Output()
	if err != nil || len(bytes.TrimSpace(out)) == 0 {
		// CUPS antigo: "lpstat -a" lista "fila accepting requests..."
		out2, err2 := exec.Command("lpstat", "-a").Output()
		if err2 != nil {
			if err != nil {
				return nil, fmt.Errorf("não consegui listar as impressoras (o CUPS está instalado?): %w", err)
			}
			return nil, nil
		}
		out = nil
		for _, line := range strings.Split(string(out2), "\n") {
			if f := strings.Fields(line); len(f) > 0 {
				out = append(out, []byte(f[0]+"\n")...)
			}
		}
	}
	var names []string
	for _, line := range strings.Split(string(out), "\n") {
		if s := strings.TrimSpace(line); s != "" {
			names = append(names, s)
		}
	}
	sort.Slice(names, func(i, j int) bool { return strings.ToLower(names[i]) < strings.ToLower(names[j]) })
	return names, nil
}

// SendRaw envia os dados sem passar por driver.
func SendRaw(queue, title string, data []byte) error {
	cmd := exec.Command("lp", "-d", queue, "-o", "raw", "-t", title)
	cmd.Stdin = bytes.NewReader(withLeadIn(data))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("%s", msg)
	}
	return nil
}

// StartLabels começa um trabalho "pelo driver": as etiquetas viram um PDF temporário com
// uma página por etiqueta (do tamanho dela), entregue ao CUPS no fim.
func StartLabels(queue, title string) (LabelJob, error) {
	f, err := os.CreateTemp("", "oficinazpl-*.pdf")
	if err != nil {
		return nil, err
	}
	w, err := pdf.NewWriter(f, pdf.Layout{Mode: "etiqueta"})
	if err != nil {
		f.Close()
		os.Remove(f.Name())
		return nil, err
	}
	return &cupsJob{queue: queue, title: title, f: f, w: w}, nil
}

type cupsJob struct {
	queue, title string
	f            *os.File
	w            *pdf.Writer
	wMM, hMM     float64
}

func (j *cupsJob) Has(key string) bool { return j.w.Has(key) }

func (j *cupsJob) Add(key string, m *graphic.Mono) error {
	if m == nil {
		return j.w.Add(key, nil)
	}
	if j.wMM == 0 {
		j.wMM, j.hMM = float64(m.W)/zpl.DotsPerMM, float64(m.H)/zpl.DotsPerMM
	}
	return j.w.Add(key, m.Gray())
}

func (j *cupsJob) Abort() {
	j.f.Close()
	os.Remove(j.f.Name())
}

func (j *cupsJob) Close() error {
	defer os.Remove(j.f.Name())
	if err := j.w.Close(); err != nil {
		j.f.Close()
		return err
	}
	if err := j.f.Close(); err != nil {
		return err
	}
	args := []string{"-d", j.queue, "-t", j.title}
	if j.wMM > 0 {
		// tamanho do papel = tamanho da etiqueta; o driver ajusta a página a ele
		args = append(args, "-o", fmt.Sprintf("media=Custom.%sx%smm", mmStr(j.wMM), mmStr(j.hMM)), "-o", "fit-to-page")
	}
	args = append(args, j.f.Name())
	var stderr bytes.Buffer
	cmd := exec.Command("lp", args...)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("%s", msg)
	}
	return nil
}

func mmStr(v float64) string { return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64) }

// PrintPDF imprime um PDF comum (ex.: lista de separação em A4) pelo driver, ajustando à página.
func PrintPDF(queue, title string, data []byte) error {
	f, err := os.CreateTemp("", "oficinazpl-doc-*.pdf")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	var stderr bytes.Buffer
	cmd := exec.Command("lp", "-d", queue, "-t", title, "-o", "fit-to-page", f.Name())
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("%s", msg)
	}
	return nil
}
