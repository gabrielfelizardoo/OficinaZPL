package main

import (
	"path/filepath"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
)

// Pasta que não existe: o pedido falha e o monitoramento anterior continua como estava,
// com as mesmas preferências.
func TestSetWatchBadFolderKeepsOldWatch(t *testing.T) {
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	old := t.TempDir()
	a := &App{store: store.Open(), settings: store.Settings{WatchDir: old, WatchEnabled: true}}
	if err := a.startWatch(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.stopWatch)
	before := a.watcher

	missing := filepath.Join(t.TempDir(), "nao-existe")
	a.pickedWatchDir = missing
	if r := a.SetWatch(true, missing, "imprimir"); r.OK {
		t.Fatalf("pasta inexistente não pode ser monitorada: %+v", r)
	}
	if a.watcher != before {
		t.Fatal("o monitoramento anterior deveria continuar o mesmo")
	}
	if a.settings.WatchDir != old || !a.settings.WatchEnabled {
		t.Fatalf("preferências não podiam mudar: %+v", a.settings)
	}
}

// Trocar para uma pasta que existe: o novo monitor sobe e só então as preferências mudam.
func TestSetWatchSwitchesFolder(t *testing.T) {
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	a := &App{store: store.Open()}
	dir := t.TempDir()
	a.pickedWatchDir = dir
	if r := a.SetWatch(true, dir, "imprimir"); !r.OK {
		t.Fatalf("pasta existente deveria ligar: %+v", r)
	}
	t.Cleanup(a.stopWatch)
	if a.watcher == nil || a.settings.WatchDir != dir || !a.settings.WatchEnabled {
		t.Fatalf("monitor e preferências deveriam estar na pasta nova: %+v", a.settings)
	}
}
