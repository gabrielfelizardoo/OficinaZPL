//go:build windows

package printer

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
)

// O Windows não imprime PDF sozinho. O leitor de PDF do próprio Windows (Windows.Data.Pdf,
// Windows 10 ou mais novo) desenha cada página em imagem na resolução das térmicas (203 dpi),
// e as páginas vão pelo driver como as etiquetas.
const renderPDFScript = `$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$null = [Windows.Storage.StorageFile, Windows.Storage, ContentType = WindowsRuntime]
$null = [Windows.Storage.StorageFolder, Windows.Storage, ContentType = WindowsRuntime]
$null = [Windows.Data.Pdf.PdfDocument, Windows.Data.Pdf, ContentType = WindowsRuntime]
$asTaskOp = [System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation` + "`" + `1' } | Select-Object -First 1
$asTaskAct = [System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncAction' } | Select-Object -First 1
function Await($op, [Type]$type) { $t = $asTaskOp.MakeGenericMethod($type).Invoke($null, @($op)); $t.Wait(); $t.Result }
function AwaitAction($a) { $t = $asTaskAct.Invoke($null, @($a)); $t.Wait() }
$pdf = $args[0]; $dir = $args[1]
$file = Await ([Windows.Storage.StorageFile]::GetFileFromPathAsync($pdf)) ([Windows.Storage.StorageFile])
$doc = Await ([Windows.Data.Pdf.PdfDocument]::LoadFromFileAsync($file)) ([Windows.Data.Pdf.PdfDocument])
$folder = Await ([Windows.Storage.StorageFolder]::GetFolderFromPathAsync($dir)) ([Windows.Storage.StorageFolder])
for ($i = 0; $i -lt $doc.PageCount; $i++) {
  $page = $doc.GetPage($i)
  $opts = New-Object Windows.Data.Pdf.PdfPageRenderOptions
  $opts.DestinationWidth = [uint32]([Math]::Round($page.Size.Width * 203.2 / 96))
  $opts.DestinationHeight = [uint32]([Math]::Round($page.Size.Height * 203.2 / 96))
  $out = Await ($folder.CreateFileAsync(('p{0:D4}.png' -f $i), [Windows.Storage.CreationCollisionOption]::ReplaceExisting)) ([Windows.Storage.StorageFile])
  $stream = Await ($out.OpenAsync([Windows.Storage.FileAccessMode]::ReadWrite)) ([Windows.Storage.Streams.IRandomAccessStream])
  AwaitAction ($page.RenderToStreamAsync($stream, $opts))
  $stream.Dispose(); $page.Dispose()
}
Write-Output $doc.PageCount
`

// PrintPDF imprime um PDF comum (ex.: lista de separação em A4) pelo driver da impressora.
func PrintPDF(queue, title string, data []byte) error {
	return printPDFTo(queue, title, data, "")
}

func printPDFTo(queue, title string, data []byte, output string) error {
	dir, err := os.MkdirTemp("", "oficinazpl-pdf-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	src := filepath.Join(dir, "documento.pdf")
	script := filepath.Join(dir, "desenhar.ps1")
	if err := os.WriteFile(src, data, 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(script, append([]byte{0xEF, 0xBB, 0xBF}, renderPDFScript...), 0o600); err != nil {
		return err
	}
	pages := filepath.Join(dir, "paginas")
	if err := os.Mkdir(pages, 0o700); err != nil {
		return err
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", script, src, pages)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if i := strings.IndexByte(msg, '\n'); i > 0 {
			msg = msg[:i]
		}
		return fmt.Errorf("o Windows não conseguiu abrir o PDF: %s", msg)
	}
	files, _ := filepath.Glob(filepath.Join(pages, "p*.png"))
	sort.Strings(files)
	if len(files) == 0 {
		return fmt.Errorf("o PDF não tem páginas")
	}
	job, _ := startLabelsTo(queue, title, output)
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			job.Abort()
			return err
		}
		img, err := graphic.DecodeImage(raw) // confere as medidas da página antes de abrir
		if err != nil {
			job.Abort()
			return fmt.Errorf("não consegui ler a página desenhada: %v", err)
		}
		m := graphic.ToMono(img, 0, false)
		if err := job.Add("", &m); err != nil {
			job.Abort()
			return err
		}
	}
	return job.Close()
}
