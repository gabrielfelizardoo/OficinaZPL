package main

import (
	"net"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
)

// Servidor que não abre (porta ocupada): o motivo fica em ServerStatus.Error, e some quando
// o servidor é desligado.
func TestServerStartFailureKeepsReason(t *testing.T) {
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	busy, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	port := busy.Addr().(*net.TCPAddr).Port
	a := &App{store: store.Open(), settings: store.Settings{ServerEnabled: true, ServerPort: port}}
	if err := a.startServer(); err == nil {
		t.Fatal("com a porta ocupada, o servidor não deveria ligar")
	}
	st := a.GetServerStatus()
	if st.Running || !strings.Contains(st.Error, "porta") {
		t.Fatalf("o motivo deveria aparecer no status: %+v", st)
	}
	a.SetServer(false, port)
	if st = a.GetServerStatus(); st.Error != "" {
		t.Fatalf("servidor desligado não tem motivo: %q", st.Error)
	}
}

// Pasta monitorada que ainda não existe: o monitor espera ela (não falha ao abrir).
func TestWatchWaitsForMissingFolder(t *testing.T) {
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	missing := filepath.Join(t.TempDir(), "HD-externo")
	a := &App{store: store.Open(), settings: store.Settings{WatchDir: missing, WatchEnabled: true}}
	if err := a.startWatch(); err != nil {
		t.Fatalf("pasta indisponível não pode impedir o app de abrir: %v", err)
	}
	t.Cleanup(a.stopWatch)
	if !a.GetWatchStatus().Waiting {
		t.Fatal("o status deveria dizer que a pasta está indisponível e o app espera")
	}
}

// Os avisos de abertura saem uma vez só.
func TestStartupNoticesAreReturnedOnce(t *testing.T) {
	a := &App{}
	a.addNotice(false, "o servidor não ligou")
	a.addNotice(true, "preferências recuperadas")
	first := a.StartupNotices()
	if len(first) != 2 || first[0].OK || first[0].Message != "o servidor não ligou" || !first[1].OK {
		t.Fatalf("avisos da primeira vez: %+v", first)
	}
	if second := a.StartupNotices(); second == nil || len(second) != 0 {
		t.Fatalf("na segunda vez não há avisos, e a lista nunca é nula: %#v", second)
	}
}
