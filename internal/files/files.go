// Package files lê arquivos de etiqueta: .zpl, .txt, .prn e .zip (com esses arquivos dentro).
package files

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Loaded é um arquivo de texto ZPL lido do disco ou de dentro de um .zip.
type Loaded struct {
	Name string
	Text string
}

const maxFileSize = 64 << 20 // 64 MB

var textExt = map[string]bool{".zpl": true, ".txt": true, ".prn": true}
var hasZPL = regexp.MustCompile(`(?i)\^XA`)

// Load lê um caminho. Devolve os arquivos ZPL encontrados e o motivo de cada um ignorado.
func Load(path string) ([]Loaded, []string) {
	base := filepath.Base(path)
	if strings.EqualFold(filepath.Ext(path), ".zip") {
		return loadZip(path)
	}
	data, err := readLimited(path)
	if err != nil {
		return nil, []string{fmt.Sprintf("%s (%v)", base, err)}
	}
	if !hasZPL.Match(data) {
		return nil, []string{base + " (não tem etiquetas ZPL)"}
	}
	// Os bytes são mantidos como vieram: a impressora recebe exatamente o mesmo conteúdo.
	return []Loaded{{Name: base, Text: string(data)}}, nil
}

func readLimited(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("não consegui abrir")
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("erro de leitura")
	}
	if len(data) > maxFileSize {
		return nil, fmt.Errorf("arquivo grande demais")
	}
	return data, nil
}

func loadZip(path string) ([]Loaded, []string) {
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, []string{filepath.Base(path) + " (não consegui abrir o .zip)"}
	}
	defer r.Close()
	var found []*zip.File
	for _, f := range r.File {
		if f.FileInfo().IsDir() || strings.Contains(f.Name, "__MACOSX") {
			continue
		}
		if textExt[strings.ToLower(filepath.Ext(f.Name))] {
			found = append(found, f)
		}
	}
	sort.Slice(found, func(i, j int) bool { return found[i].Name < found[j].Name })
	var out []Loaded
	var skipped []string
	for _, f := range found {
		if f.UncompressedSize64 > maxFileSize {
			skipped = append(skipped, filepath.Base(f.Name)+" (grande demais)")
			continue
		}
		rc, err := f.Open()
		if err != nil {
			skipped = append(skipped, filepath.Base(f.Name)+" (erro ao extrair)")
			continue
		}
		data, err := io.ReadAll(io.LimitReader(rc, maxFileSize))
		rc.Close()
		if err != nil || !hasZPL.Match(data) {
			skipped = append(skipped, filepath.Base(f.Name)+" (não tem etiquetas ZPL)")
			continue
		}
		out = append(out, Loaded{Name: base + " › " + filepath.Base(f.Name), Text: string(data)})
	}
	if len(found) == 0 {
		skipped = append(skipped, filepath.Base(path)+" (sem .zpl ou .txt dentro)")
	}
	return out, skipped
}

// PDFFile é um PDF encontrado dentro de um .zip (ex.: lista de separação, DANFE).
type PDFFile struct {
	Name string
	Data []byte
}

// ZipPDFs devolve os PDFs de dentro de um .zip, em ordem alfabética.
func ZipPDFs(path string) []PDFFile {
	if !strings.EqualFold(filepath.Ext(path), ".zip") {
		return nil
	}
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil
	}
	defer r.Close()
	var out []PDFFile
	for _, f := range r.File {
		if f.FileInfo().IsDir() || strings.Contains(f.Name, "__MACOSX") || !strings.EqualFold(filepath.Ext(f.Name), ".pdf") || f.UncompressedSize64 > maxFileSize {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(rc, maxFileSize))
		rc.Close()
		if err == nil && len(data) > 4 && string(data[:4]) == "%PDF" {
			out = append(out, PDFFile{Name: filepath.Base(f.Name), Data: data})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
