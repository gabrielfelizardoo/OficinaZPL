package server

import "testing"

// O erro do limite concorda com o número: 1 etiqueta, 3 etiquetas.
func TestLabelLimitErrorConcorda(t *testing.T) {
	if got := (&LabelLimitError{Labels: 1}).Error(); got != "o arquivo pede 1 etiqueta, mais do que o limite deixa sair agora" {
		t.Fatalf("singular: %q", got)
	}
	if got := (&LabelLimitError{Labels: 3}).Error(); got != "o arquivo pede 3 etiquetas, mais do que o limite deixa sair agora" {
		t.Fatalf("plural: %q", got)
	}
}
