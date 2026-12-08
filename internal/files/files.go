// Package files lê arquivos de etiqueta: .zpl, .txt, .prn e .zip (com esses arquivos dentro).
package files

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/gabrielfelizardoo/oficinazpl/internal/pdf"
)

// Loaded é um arquivo de texto ZPL lido do disco ou de dentro de um .zip.
type Loaded struct {
	Name string
	Text string
}

// Limites de leitura. Um .zip pequeno pode dizer que tem milhões de arquivos ou gigabytes
// descompactados; tudo é conferido enquanto é lido, sem confiar no que o .zip declara.
// São variáveis só para os testes poderem diminuí-los.
var (
	maxFileSize   int64 = 64 << 20 // um arquivo de etiquetas (solto ou dentro do .zip) e o .zip em si
	maxZipTotal   int64 = 64 << 20 // tudo que sai de um .zip, somado: o mesmo que um arquivo solto
	maxZipEntries       = 2000     // arquivos dentro do .zip
	maxZipIndex   int64 = 4 << 20  // índice do .zip lido ao abrir (~90 mil nomes curtos no máximo)
	maxPDFSize    int64 = 20 << 20 // cada PDF de dentro do .zip
	maxPDFs             = 50       // PDFs por .zip
	maxPDFPages         = 500      // páginas de todos os PDFs de um .zip, somadas
)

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

// openRegular abre só arquivos comuns: uma fila (FIFO) ou um dispositivo travaria a leitura
// ou nunca terminaria. Na abertura não espera (ver openNoWait) e confere o tipo pelo arquivo aberto.
func openRegular(path string, limit int64) (*os.File, int64, error) {
	f, err := openNoWait(path)
	if err != nil {
		return nil, 0, errors.New("não consegui abrir")
	}
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		f.Close()
		return nil, 0, errors.New("não é um arquivo comum")
	}
	if st.Size() > limit {
		f.Close()
		return nil, 0, errors.New("arquivo grande demais")
	}
	return f, st.Size(), nil
}

func readLimited(path string) ([]byte, error) {
	f, _, err := openRegular(path, maxFileSize)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("erro de leitura")
	}
	if int64(len(data)) > maxFileSize {
		return nil, fmt.Errorf("arquivo grande demais")
	}
	return data, nil
}

var errZipIndex = errors.New("o .zip tem arquivos demais")

// indexLimit conta o que o leitor de .zip lê do disco ao abrir o arquivo: ele carrega o
// índice inteiro na memória antes de qualquer conferência. Depois de aberto, left < 0.
type indexLimit struct {
	r    io.ReaderAt
	left int64
}

func (l *indexLimit) ReadAt(p []byte, off int64) (int, error) {
	if l.left >= 0 {
		if int64(len(p)) > l.left {
			return 0, errZipIndex
		}
		l.left -= int64(len(p))
	}
	return l.r.ReadAt(p, off)
}

// openZip abre o .zip conferindo o tamanho, o índice e a quantidade de arquivos.
func openZip(path string) (*zip.Reader, io.Closer, error) {
	f, size, err := openRegular(path, maxFileSize)
	if err != nil {
		return nil, nil, err
	}
	lim := &indexLimit{r: f, left: maxZipIndex}
	r, err := zip.NewReader(lim, size)
	lim.left = -1
	switch {
	case errors.Is(err, errZipIndex):
	case err != nil:
		err = errors.New("não consegui abrir o .zip")
	case len(r.File) > maxZipEntries:
		err = errZipIndex
	}
	if err != nil {
		f.Close()
		if err == errZipIndex {
			err = fmt.Errorf("%v (o máximo é %d)", errZipIndex, maxZipEntries)
		}
		return nil, nil, err
	}
	return r, f, nil
}

// readEntry extrai um arquivo do .zip lendo no máximo limit bytes, seja qual for o
// tamanho declarado. Devolve errTooBig se passar.
func readEntry(f *zip.File, limit int64) ([]byte, error) {
	if f.UncompressedSize64 > uint64(limit) {
		return nil, errTooBig
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if int64(len(data)) > limit {
		return nil, errTooBig
	}
	return data, err
}

var errTooBig = errors.New("grande demais")

func loadZip(path string) ([]Loaded, []string) {
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	r, c, err := openZip(path)
	if err != nil {
		return nil, []string{fmt.Sprintf("%s (%v)", filepath.Base(path), err)}
	}
	defer c.Close()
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
	left := maxZipTotal
	for _, f := range found {
		name := filepath.Base(f.Name)
		if left <= 0 {
			skipped = append(skipped, fmt.Sprintf("%s (o .zip passa de %d MB descompactado)", name, maxZipTotal>>20))
			continue
		}
		data, err := readEntry(f, min(maxFileSize, left))
		switch {
		case errors.Is(err, errTooBig) && left < maxFileSize:
			skipped = append(skipped, fmt.Sprintf("%s (o .zip passa de %d MB descompactado)", name, maxZipTotal>>20))
			left = 0
			continue
		case errors.Is(err, errTooBig):
			skipped = append(skipped, name+" (grande demais)")
			continue
		case err != nil:
			skipped = append(skipped, name+" (erro ao extrair)")
			continue
		}
		left -= int64(len(data))
		if !hasZPL.Match(data) {
			skipped = append(skipped, name+" (não tem etiquetas ZPL)")
			continue
		}
		out = append(out, Loaded{Name: base + " › " + name, Text: string(data)})
	}
	if len(found) == 0 {
		skipped = append(skipped, filepath.Base(path)+" (sem .zpl ou .txt dentro)")
	}
	return out, skipped
}

// PDFFile é um PDF encontrado dentro de um .zip (ex.: lista de separação, DANFE).
type PDFFile struct {
	Name  string
	Data  []byte
	Pages int
}

// ZipPDFs devolve os PDFs de dentro de um .zip, em ordem alfabética, e o motivo de cada PDF
// deixado de fora: grande demais, páginas demais (ou que não deu para contar), PDFs demais.
// err só vem quando o próprio .zip não abre.
func ZipPDFs(path string) (pdfs []PDFFile, skipped []string, err error) {
	if !strings.EqualFold(filepath.Ext(path), ".zip") {
		return nil, nil, nil
	}
	r, c, err := openZip(path)
	if err != nil {
		return nil, nil, err
	}
	defer c.Close()
	var found []*zip.File
	for _, f := range r.File {
		if !f.FileInfo().IsDir() && !strings.Contains(f.Name, "__MACOSX") && strings.EqualFold(filepath.Ext(f.Name), ".pdf") {
			found = append(found, f)
		}
	}
	sort.Slice(found, func(i, j int) bool { return filepath.Base(found[i].Name) < filepath.Base(found[j].Name) })
	pages := 0
	left := maxZipTotal
	for _, f := range found {
		name := filepath.Base(f.Name)
		if len(pdfs) >= maxPDFs {
			skipped = append(skipped, fmt.Sprintf("%s (mais de %d PDFs no .zip)", name, maxPDFs))
			continue
		}
		data, err := readEntry(f, min(maxPDFSize, left))
		switch {
		case errors.Is(err, errTooBig) && left < maxPDFSize:
			skipped = append(skipped, fmt.Sprintf("%s (os PDFs do .zip passam de %d MB)", name, maxZipTotal>>20))
			continue
		case errors.Is(err, errTooBig):
			skipped = append(skipped, fmt.Sprintf("%s (PDF maior que %d MB)", name, maxPDFSize>>20))
			continue
		}
		left -= int64(len(data))
		if err != nil || len(data) <= 4 || string(data[:4]) != "%PDF" {
			continue // não é PDF de verdade: fica de fora sem aviso, como antes
		}
		n, err := pdf.CountPages(data)
		switch {
		case err != nil:
			skipped = append(skipped, fmt.Sprintf("%s (%v)", name, err))
			continue
		case pages+n > maxPDFPages:
			skipped = append(skipped, fmt.Sprintf("%s (%d páginas; o máximo é %d por .zip)", name, n, maxPDFPages))
			continue
		}
		pages += n
		pdfs = append(pdfs, PDFFile{Name: name, Data: data, Pages: n})
	}
	return pdfs, skipped, nil
}
