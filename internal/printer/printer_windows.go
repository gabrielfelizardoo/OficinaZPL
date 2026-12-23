//go:build windows

// Package printer lista impressoras e envia dados "crus" (RAW) para elas.
// No Windows usa o spooler (winspool.drv) com o tipo de dado RAW.
package printer

import (
	"fmt"
	"sort"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	winspool         = windows.NewLazySystemDLL("winspool.drv")
	procEnumPrinters = winspool.NewProc("EnumPrintersW")
	procOpenPrinter  = winspool.NewProc("OpenPrinterW")
	procClosePrinter = winspool.NewProc("ClosePrinter")
	procStartDoc     = winspool.NewProc("StartDocPrinterW")
	procEndDoc       = winspool.NewProc("EndDocPrinter")
	procStartPage    = winspool.NewProc("StartPagePrinter")
	procEndPage      = winspool.NewProc("EndPagePrinter")
	procWritePrinter = winspool.NewProc("WritePrinter")
)

const (
	printerEnumLocal       = 0x00000002
	printerEnumConnections = 0x00000004
)

type printerInfo4 struct {
	PrinterName *uint16
	ServerName  *uint16
	Attributes  uint32
}

type docInfo1 struct {
	DocName    *uint16
	OutputFile *uint16
	Datatype   *uint16
}

// List devolve os nomes das impressoras instaladas.
func List() ([]string, error) {
	flags := uintptr(printerEnumLocal | printerEnumConnections)
	var needed, returned uint32
	procEnumPrinters.Call(flags, 0, 4, 0, 0, uintptr(unsafe.Pointer(&needed)), uintptr(unsafe.Pointer(&returned)))
	if needed == 0 {
		return nil, nil
	}
	buf := make([]byte, needed)
	r, _, err := procEnumPrinters.Call(flags, 0, 4, uintptr(unsafe.Pointer(&buf[0])), uintptr(needed),
		uintptr(unsafe.Pointer(&needed)), uintptr(unsafe.Pointer(&returned)))
	if r == 0 {
		return nil, &falha{frase: "não consegui listar as impressoras: " + motivo(err), causa: err}
	}
	size := unsafe.Sizeof(printerInfo4{})
	var names []string
	for i := uint32(0); i < returned; i++ {
		info := (*printerInfo4)(unsafe.Pointer(&buf[uintptr(i)*size]))
		names = append(names, windows.UTF16PtrToString(info.PrinterName))
	}
	sort.Slice(names, func(i, j int) bool { return strings.ToLower(names[i]) < strings.ToLower(names[j]) })
	return names, nil
}

// falhaWin monta o erro de uma chamada do spooler. Sem código de erro, o Windows devolve
// "The operation completed successfully.": a pessoa recebe só a frase em português.
func falhaWin(fila, passo string, e error) error {
	if errno, ok := e.(syscall.Errno); e == nil || (ok && errno == 0) {
		return semMotivo(fila, e)
	}
	return &falha{frase: fmt.Sprintf("%s “%s”: %s", passo, fila, motivo(e)), causa: e}
}

// SendRaw envia os dados sem passar por driver.
func SendRaw(queue, title string, data []byte) error {
	if len(data) == 0 {
		return nil
	}
	data = withLeadIn(data)
	name, err := windows.UTF16PtrFromString(queue)
	if err != nil {
		return err
	}
	var h windows.Handle
	if r, _, e := procOpenPrinter.Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&h)), 0); r == 0 {
		return falhaWin(queue, "não consegui abrir a impressora", e)
	}
	defer procClosePrinter.Call(uintptr(h))

	docName, _ := windows.UTF16PtrFromString(title)
	raw, _ := windows.UTF16PtrFromString("RAW")
	di := docInfo1{DocName: docName, Datatype: raw}
	if r, _, e := procStartDoc.Call(uintptr(h), 1, uintptr(unsafe.Pointer(&di))); r == 0 {
		return falhaWin(queue, "não consegui iniciar a impressão", e)
	}
	defer procEndDoc.Call(uintptr(h))
	if r, _, e := procStartPage.Call(uintptr(h)); r == 0 {
		return falhaWin(queue, "não consegui iniciar a página", e)
	}
	var written uint32
	r, _, e := procWritePrinter.Call(uintptr(h), uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(unsafe.Pointer(&written)))
	procEndPage.Call(uintptr(h))
	if r == 0 {
		return falhaWin(queue, "não consegui enviar os dados", e)
	}
	if int(written) != len(data) {
		return fmt.Errorf("a impressora recebeu só %d de %d bytes", written, len(data))
	}
	return nil
}
