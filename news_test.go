package main

import "testing"

func TestNewsDecision(t *testing.T) {
	cases := []struct {
		name       string
		version    string
		seen       string
		usedBefore bool
		show       bool
		since      string
	}{
		{"atualizou de uma versão sem a tela de novidades", "0.2.11", "", true, true, ""},
		{"instalou agora", "0.2.11", "", false, false, ""},
		{"atualizou depois de já ter visto", "0.2.12", "0.2.11", true, true, "0.2.11"},
		{"pulou versões", "0.3.0", "0.2.11", true, true, "0.2.11"},
		{"já viu esta versão", "0.2.11", "0.2.11", true, false, ""},
		{"voltou para uma versão mais velha", "0.2.11", "0.2.12", true, false, ""},
		{"versão de teste", "dev", "", true, false, ""},
	}
	for _, c := range cases {
		got := newsDecision(c.version, c.seen, c.usedBefore)
		if got.Show != c.show || got.Since != c.since || got.Current != c.version {
			t.Errorf("%s: %+v, queria show=%v since=%q", c.name, got, c.show, c.since)
		}
	}
}
