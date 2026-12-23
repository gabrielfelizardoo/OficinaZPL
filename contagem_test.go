package main

import "testing"

// As mensagens que a pessoa lê concordam com o número: 1 etiqueta, 2 etiquetas.
func TestPluralNasMensagens(t *testing.T) {
	if pluralS(1) != "" || pluralS(0) != "s" || pluralS(2) != "s" {
		t.Fatal("pluralS errado")
	}
	if got := plural(1, "arquivo que já estava lá foi", "arquivos que já estavam lá foram"); got != "arquivo que já estava lá foi" {
		t.Fatalf("singular: %q", got)
	}
	if got := plural(3, "linha ficou", "linhas ficaram"); got != "linhas ficaram" {
		t.Fatalf("plural: %q", got)
	}
	if got := countText(1, "etiqueta"); got != "1 etiqueta" {
		t.Fatalf("countText(1): %q", got)
	}
}
