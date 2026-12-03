//go:build windows

package printer

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Impressão "pelo driver" no Windows: o app desenha cada etiqueta direto na impressora (GDI),
// com o papel do tamanho da etiqueta. Funciona com qualquer impressora instalada no Windows.

var (
	gdi32                  = windows.NewLazySystemDLL("gdi32.dll")
	procCreateDC           = gdi32.NewProc("CreateDCW")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procStartDocGDI        = gdi32.NewProc("StartDocW")
	procEndDocGDI          = gdi32.NewProc("EndDoc")
	procAbortDocGDI        = gdi32.NewProc("AbortDoc")
	procStartPageGDI       = gdi32.NewProc("StartPage")
	procEndPageGDI         = gdi32.NewProc("EndPage")
	procGetDeviceCaps      = gdi32.NewProc("GetDeviceCaps")
	procStretchDIBits      = gdi32.NewProc("StretchDIBits")
	procSetStretchBltMode  = gdi32.NewProc("SetStretchBltMode")
	procDocumentProperties = winspool.NewProc("DocumentPropertiesW")
)

const (
	logPixelsX      = 88
	logPixelsY      = 90
	physicalOffsetX = 112
	physicalOffsetY = 113
	srcCopy         = 0x00CC0020
	colorOnColor    = 3
	dibRGBColors    = 0

	dmOutBuffer   = 2
	dmInBuffer    = 8
	dmOrientation = 0x1
	dmPaperSize   = 0x2
	dmPaperLength = 0x4
	dmPaperWidth  = 0x8
	dmPaperUser   = 256

	// posições dentro da estrutura DEVMODEW
	offFields      = 72
	offOrientation = 76
	offPaperSize   = 78
	offPaperLength = 80
	offPaperWidth  = 82
)

type gdiDocInfo struct {
	Size     int32
	DocName  *uint16
	Output   *uint16
	Datatype *uint16
	Type     uint32
}

type bitmapInfo1 struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
	Colors        [2]uint32 // 0 = branco, 1 = preto (o mesmo sentido do bitmap das etiquetas)
}

type gdiJob struct {
	name, title, output string
	hdc                 uintptr
	started             bool
	cache               labelCache
}

// StartLabels começa um trabalho "pelo driver" na impressora indicada.
func StartLabels(queue, title string) (LabelJob, error) {
	return startLabelsTo(queue, title, "")
}

// startLabelsTo permite gravar num arquivo (usado nos testes com "Microsoft Print to PDF").
func startLabelsTo(queue, title, output string) (LabelJob, error) {
	return &gdiJob{name: queue, title: title, output: output}, nil
}

func (j *gdiJob) Has(key string) bool { _, ok := j.cache.get(key); return ok }

// devmode pede ao driver uma página do tamanho da etiqueta (em décimos de milímetro).
func devmode(name string, wMM, hMM float64) []byte {
	pName, _ := windows.UTF16PtrFromString(name)
	var h windows.Handle
	if r, _, _ := procOpenPrinter.Call(uintptr(unsafe.Pointer(pName)), uintptr(unsafe.Pointer(&h)), 0); r == 0 {
		return nil
	}
	defer procClosePrinter.Call(uintptr(h))
	size, _, _ := procDocumentProperties.Call(0, uintptr(h), uintptr(unsafe.Pointer(pName)), 0, 0, 0)
	if int32(size) <= 0 {
		return nil
	}
	buf := make([]byte, size)
	if r, _, _ := procDocumentProperties.Call(0, uintptr(h), uintptr(unsafe.Pointer(pName)), uintptr(unsafe.Pointer(&buf[0])), 0, dmOutBuffer); int32(r) < 0 {
		return nil
	}
	if len(buf) < offPaperWidth+2 {
		return buf
	}
	put16 := func(off int, v int16) { *(*int16)(unsafe.Pointer(&buf[off])) = v }
	fields := (*uint32)(unsafe.Pointer(&buf[offFields]))
	*fields |= dmOrientation | dmPaperSize | dmPaperLength | dmPaperWidth
	put16(offOrientation, 1) // retrato
	put16(offPaperSize, dmPaperUser)
	put16(offPaperLength, int16(hMM*10+0.5))
	put16(offPaperWidth, int16(wMM*10+0.5))
	procDocumentProperties.Call(0, uintptr(h), uintptr(unsafe.Pointer(pName)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&buf[0])), dmInBuffer|dmOutBuffer)
	return buf
}

func (j *gdiJob) begin(wMM, hMM float64) error {
	dm := devmode(j.name, wMM, hMM)
	driver, _ := windows.UTF16PtrFromString("WINSPOOL")
	device, _ := windows.UTF16PtrFromString(j.name)
	var dmPtr uintptr
	if len(dm) > 0 {
		dmPtr = uintptr(unsafe.Pointer(&dm[0]))
	}
	hdc, _, err := procCreateDC.Call(uintptr(unsafe.Pointer(driver)), uintptr(unsafe.Pointer(device)), 0, dmPtr)
	if hdc == 0 {
		return fmt.Errorf("não consegui abrir a impressora %q: %v", j.name, err)
	}
	j.hdc = hdc
	title, _ := windows.UTF16PtrFromString(j.title)
	di := gdiDocInfo{DocName: title}
	di.Size = int32(unsafe.Sizeof(di))
	if j.output != "" {
		di.Output, _ = windows.UTF16PtrFromString(j.output)
	}
	if r, _, err := procStartDocGDI.Call(hdc, uintptr(unsafe.Pointer(&di))); int32(r) <= 0 {
		procDeleteDC.Call(hdc)
		j.hdc = 0
		return fmt.Errorf("a impressora recusou o trabalho: %v", err)
	}
	procSetStretchBltMode.Call(hdc, colorOnColor)
	j.started = true
	return nil
}

func (j *gdiJob) Add(key string, m *graphic.Mono) error {
	if m == nil {
		c, ok := j.cache.get(key)
		if !ok {
			return fmt.Errorf("etiqueta sem imagem")
		}
		m = &c
	} else {
		j.cache.put(key, *m)
	}
	wMM, hMM := float64(m.W)/zpl.DotsPerMM, float64(m.H)/zpl.DotsPerMM
	if !j.started {
		if err := j.begin(wMM, hMM); err != nil {
			return err
		}
	}
	if r, _, _ := procStartPageGDI.Call(j.hdc); int32(r) <= 0 {
		return fmt.Errorf("a impressora não aceitou a página")
	}
	// linhas do bitmap alinhadas em 4 bytes, como o Windows exige
	stride := ((m.W + 31) / 32) * 4
	bpr := m.BytesPerRow()
	bits := make([]byte, stride*m.H)
	for y := 0; y < m.H; y++ {
		copy(bits[y*stride:], m.Bits[y*bpr:(y+1)*bpr])
	}
	bi := bitmapInfo1{Width: int32(m.W), Height: -int32(m.H), Planes: 1, BitCount: 1, Colors: [2]uint32{0x00FFFFFF, 0x00000000}}
	bi.Size = 40
	dpiX, _, _ := procGetDeviceCaps.Call(j.hdc, logPixelsX)
	dpiY, _, _ := procGetDeviceCaps.Call(j.hdc, logPixelsY)
	offX, _, _ := procGetDeviceCaps.Call(j.hdc, physicalOffsetX)
	offY, _, _ := procGetDeviceCaps.Call(j.hdc, physicalOffsetY)
	dw := int32(wMM / 25.4 * float64(dpiX))
	dh := int32(hMM / 25.4 * float64(dpiY))
	procStretchDIBits.Call(j.hdc,
		uintptr(-int32(offX)), uintptr(-int32(offY)), uintptr(dw), uintptr(dh),
		0, 0, uintptr(m.W), uintptr(m.H),
		uintptr(unsafe.Pointer(&bits[0])), uintptr(unsafe.Pointer(&bi)), dibRGBColors, srcCopy)
	if r, _, _ := procEndPageGDI.Call(j.hdc); int32(r) <= 0 {
		return fmt.Errorf("a impressora não aceitou a página")
	}
	return nil
}

func (j *gdiJob) Abort() {
	if j.hdc != 0 {
		procAbortDocGDI.Call(j.hdc)
		procDeleteDC.Call(j.hdc)
		j.hdc = 0
	}
}

func (j *gdiJob) Close() error {
	if j.hdc == 0 {
		return fmt.Errorf("nenhuma etiqueta para imprimir")
	}
	defer func() { procDeleteDC.Call(j.hdc); j.hdc = 0 }()
	if r, _, err := procEndDocGDI.Call(j.hdc); int32(r) <= 0 {
		return fmt.Errorf("a impressora não terminou o trabalho: %v", err)
	}
	return nil
}
