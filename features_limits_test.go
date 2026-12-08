package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
)

// A pasta monitorada só pode ser ligada na pasta escolhida na janela do sistema ou na já
// configurada. As pastas do teste ficam vazias: nada é impresso.
func TestSetWatchOnlyChosenDir(t *testing.T) {
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	a := &App{store: store.Open()}
	t.Cleanup(func() {
		a.stopWatch()
		watchChoice.Lock()
		watchChoice.dir = ""
		watchChoice.Unlock()
	})
	chosen, other := t.TempDir(), t.TempDir()

	if r := a.SetWatch(true, other, "imprimir"); r.OK || a.watcher != nil || a.settings.WatchDir != "" {
		t.Fatalf("pasta que não foi escolhida não deveria ser aceita: %+v", r)
	}
	pend := t.TempDir()
	os.WriteFile(filepath.Join(pend, "a.zpl"), []byte("^XA^XZ"), 0o644)
	if n := a.WatchPending(pend); n != 0 {
		t.Fatalf("WatchPending não deveria olhar pastas não escolhidas: %d", n)
	}

	watchChoice.Lock()
	watchChoice.dir = chosen // como se tivesse vindo de ChooseWatchDir
	watchChoice.Unlock()
	if r := a.SetWatch(true, chosen+string(filepath.Separator), "imprimir"); !r.OK || a.watcher == nil {
		t.Fatalf("pasta escolhida deveria ser aceita: %+v", r)
	}
	if r := a.SetWatch(false, other, ""); !r.OK || a.watcher != nil || !samePath(a.settings.WatchDir, chosen) {
		t.Fatalf("desligar com outra pasta deveria manter a configurada: %+v %q", r, a.settings.WatchDir)
	}
	watchChoice.Lock()
	watchChoice.dir = ""
	watchChoice.Unlock()
	if r := a.SetWatch(true, chosen, "imprimir"); !r.OK {
		t.Fatalf("a pasta já configurada continua valendo: %+v", r)
	}
}

func hugePNGDataURL() string {
	var b bytes.Buffer
	png.Encode(&b, image.NewGray(image.Rect(0, 0, 1, 1)))
	data := b.Bytes()
	ihdr := data[12 : 12+4+13]
	binary.BigEndian.PutUint32(ihdr[4:], 60000)
	binary.BigEndian.PutUint32(ihdr[8:], 60000)
	binary.BigEndian.PutUint32(data[12+4+13:], crc32.ChecksumIEEE(ihdr))
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
}

// Recortes de PDF: imagem enorme e tamanho absurdo são recusados antes de reservar memória.
func TestImageLabelsLimits(t *testing.T) {
	if _, err := decodeDataURL(hugePNGDataURL()); err == nil || !strings.Contains(err.Error(), "grande demais") {
		t.Fatalf("imagem de 60000 x 60000 deveria ser recusada: %v", err)
	}
	a := &App{}
	for _, wh := range [][2]float64{{math.NaN(), 50}, {50, math.Inf(1)}, {5000, 50}, {50, 1e300}, {5, 50}} {
		if r := a.AddImageLabels(ImageLabelsRequest{Images: []string{pngDataURL(t)}, WidthMM: wh[0], HeightMM: wh[1]}); r.OK {
			t.Errorf("tamanho %v x %v deveria ser recusado", wh[0], wh[1])
		}
	}
	if r := a.AddImageLabels(ImageLabelsRequest{Images: make([]string, maxImageLabels+1), WidthMM: 50, HeightMM: 50}); r.OK {
		t.Error("recortes demais deveriam ser recusados")
	}
	if r := a.AddImageLabels(ImageLabelsRequest{Name: "x", Images: []string{pngDataURL(t)}, WidthMM: 50, HeightMM: 30}); !r.OK {
		t.Fatalf("recorte normal: %+v", r)
	}
}

// PDFs do .zip da pasta monitorada: com impressora escolhida, um PDF recusado barra o arquivo
// inteiro antes de imprimir; sem impressora, só são contados.
func TestZipPDFsFor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pedido.zip")
	f, _ := os.Create(path)
	z := zip.NewWriter(f)
	for name, body := range map[string]string{
		"etiquetas.zpl": "^XA^FDOi^FS^XZ",
		"danfe.pdf":     "%PDF-1.4\n<</Type /Page>>",
		"enorme.pdf":    "%PDF-1.4\n<</Type /Pages /Count 100000>>",
	} {
		w, _ := z.Create(name)
		w.Write([]byte(body))
	}
	z.Close()
	f.Close()
	if _, _, err := zipPDFsFor(path, "Fila_PDF"); err == nil || !strings.Contains(err.Error(), "nada foi impresso") {
		t.Fatalf("deveria recusar antes de imprimir: %v", err)
	}
	if pdfs, n, err := zipPDFsFor(path, ""); err != nil || n != 2 || len(pdfs) != 1 {
		t.Fatalf("sem impressora de PDF: %d %d %v", len(pdfs), n, err)
	}
}

func TestReadPDFOnlyRegularFiles(t *testing.T) {
	dir := t.TempDir()
	ok := filepath.Join(dir, "a.pdf")
	os.WriteFile(ok, []byte("%PDF-1.4"), 0o644)
	a := &App{}
	if s, err := a.ReadPDF(ok); err != nil || s == "" {
		t.Fatalf("PDF comum: %v", err)
	}
	if _, err := a.ReadPDF(dir + string(filepath.Separator) + "."); err == nil {
		t.Fatal("pasta não é PDF")
	}
	if _, err := os.Stat("/dev/null"); err == nil {
		link := filepath.Join(dir, "disp.pdf")
		if os.Symlink("/dev/null", link) == nil {
			if _, err := a.ReadPDF(link); err == nil || !strings.Contains(err.Error(), "comum") {
				t.Fatalf("dispositivo não deveria ser lido: %v", err)
			}
		}
	}
}
