//go:build !windows

package update

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// startDetached abre o programa numa sessão própria, para ele continuar depois que este fechar.
func startDetached(exe string, args, env []string) error {
	cmd := exec.Command(exe, args...)
	cmd.Env = env
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	devnull, _ := os.Open(os.DevNull)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = devnull, nil, nil
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func processAlive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

func applyWindowsInstaller(Install, string, string, []string) error {
	return errors.New("instalador do Windows fora do Windows")
}
