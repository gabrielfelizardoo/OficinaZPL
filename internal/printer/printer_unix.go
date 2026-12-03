//go:build !windows

// Package printer lista impressoras e envia dados "crus" (RAW) para elas.
// No macOS e no Linux usa o CUPS (comandos lpstat e lp).
package printer

import (
	"bytes"
	"fmt"
	"os/exec"
	"sort"
	"strings"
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
	cmd.Stdin = bytes.NewReader(data)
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
