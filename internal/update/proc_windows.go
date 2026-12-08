//go:build windows

package update

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

const (
	detachedProcess       = 0x00000008
	createNewProcessGroup = 0x00000200
	createNoWindow        = 0x08000000
)

func startDetached(exe string, args, env []string) error {
	cmd := exec.Command(exe, args...)
	cmd.Env = env
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: detachedProcess | createNewProcessGroup}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func processAlive(pid int) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var code uint32
	if windows.GetExitCodeProcess(h, &code) != nil {
		return false
	}
	return code == 259 // STILL_ACTIVE
}

func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// applyWindowsInstaller roda o instalador novo em modo silencioso depois que o app fechar
// (o Windows pede a permissão de administrador) e abre o app de novo.
func applyWindowsInstaller(in Install, installer, sha256 string, args []string) error {
	var argList string
	if len(args) > 0 {
		q := make([]string, len(args))
		for i, a := range args {
			q[i] = psQuote(a)
		}
		argList = " -ArgumentList @(" + strings.Join(q, ",") + ")"
	}
	logf := filepath.Join(filepath.Dir(installer), "atualizar.log")
	script := fmt.Sprintf(`$ErrorActionPreference = 'Continue'
function Log($m) { Add-Content -LiteralPath %s -Value ((Get-Date -Format s) + ' ' + $m) }
Log 'esperando o app fechar'
Wait-Process -Id %d -Timeout 60 -ErrorAction SilentlyContinue
# O instalador fica travado contra escrita enquanto é conferido e roda: outro programa não
# consegue trocar o arquivo entre a conferência e a permissão de administrador.
$fs = $null
try {
  $fs = [System.IO.File]::Open(%s, [System.IO.FileMode]::Open, [System.IO.FileAccess]::Read, [System.IO.FileShare]::Read)
  $hash = -join ([System.Security.Cryptography.SHA256]::Create().ComputeHash($fs) | ForEach-Object { $_.ToString('x2') })
  if ($hash -ne %s) {
    Log 'o instalador mudou depois de baixado; nada foi instalado'
  } else {
    Log 'rodando o instalador'
    $p = Start-Process -FilePath %s -ArgumentList '/S' -Verb RunAs -Wait -PassThru -ErrorAction Stop
    Log ('instalador terminou: ' + $p.ExitCode)
  }
} catch { Log ('instalador não rodou: ' + $_) } finally { if ($fs) { $fs.Close() } }
try {
  Start-Process -FilePath %s%s -ErrorAction Stop
  Log 'app aberto de novo'
} catch { Log ('não consegui abrir o app: ' + $_) }
Remove-Item -LiteralPath %s -Force -ErrorAction SilentlyContinue
`, psQuote(logf), os.Getpid(), psQuote(installer), psQuote(strings.ToLower(sha256)), psQuote(installer), psQuote(in.Exe), argList, psQuote(installer))
	ps1 := filepath.Join(filepath.Dir(installer), "atualizar.ps1")
	if err := os.WriteFile(ps1, append([]byte{0xEF, 0xBB, 0xBF}, script...), 0o644); err != nil {
		return err
	}
	// O PowerShell precisa de um console: com DETACHED_PROCESS (sem console) ele morre antes da
	// primeira linha do script. CREATE_NO_WINDOW dá um console invisível, sem piscar janela.
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", ps1)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewProcessGroup | createNoWindow, HideWindow: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
