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
func applyWindowsInstaller(in Install, installer string, args []string) error {
	var argList string
	if len(args) > 0 {
		q := make([]string, len(args))
		for i, a := range args {
			q[i] = psQuote(a)
		}
		argList = " -ArgumentList @(" + strings.Join(q, ",") + ")"
	}
	script := fmt.Sprintf(`$ErrorActionPreference = 'SilentlyContinue'
Wait-Process -Id %d -Timeout 60
$p = Start-Process -FilePath %s -ArgumentList '/S' -Verb RunAs -Wait -PassThru
Start-Process -FilePath %s%s
Remove-Item -LiteralPath %s -Force
`, os.Getpid(), psQuote(installer), psQuote(in.Exe), argList, psQuote(installer))
	ps1 := filepath.Join(filepath.Dir(installer), "atualizar.ps1")
	if err := os.WriteFile(ps1, append([]byte{0xEF, 0xBB, 0xBF}, script...), 0o644); err != nil {
		return err
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-WindowStyle", "Hidden", "-File", ps1)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: detachedProcess | createNewProcessGroup | createNoWindow, HideWindow: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
