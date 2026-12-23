package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
)

// Durante a troca de versão, trabalho novo é recusado (e não fica contado como impressão).
func TestDeliverRefusesWhileUpdating(t *testing.T) {
	a := &App{settings: store.Settings{Printer: "Elgin_teste"}}
	a.updating.Store(true)
	err := a.deliver("Elgin_teste", "Teste", []byte("^XA^XZ"))
	if err == nil || !strings.Contains(err.Error(), "se atualizando") {
		t.Fatalf("durante a troca o trabalho deveria ser recusado: %v", err)
	}
	if n := a.printing.Load(); n != 0 {
		t.Fatalf("trabalho recusado não pode contar como impressão em andamento: %d", n)
	}
}

// Se a troca falha, a pasta monitorada volta a vigiar a mesma pasta.
func TestRestartAfterFailedUpdateRestoresWatch(t *testing.T) {
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	dir := filepath.Join(t.TempDir())
	a := &App{store: store.Open(), settings: store.Settings{WatchDir: dir, WatchEnabled: true}}
	a.restartAfterUpdate(true, false)
	t.Cleanup(a.stopWatch)
	if st := a.GetWatchStatus(); !st.Running || st.Dir != dir {
		t.Fatalf("a pasta deveria voltar a ser vigiada: %+v", st)
	}
}
