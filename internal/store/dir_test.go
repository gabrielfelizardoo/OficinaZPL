package store

import "testing"

func TestOpenHonorsDataDirOverride(t *testing.T) {
	d := t.TempDir()
	t.Setenv("OFICINAZPL_DADOS", d)
	if got := Open().Dir(); got != d {
		t.Fatalf("pasta de dados = %q, esperava %q", got, d)
	}
}
