package sheet

import (
	"strings"
	"testing"
)

// A16: a quantidade lê o número inteiro inteiro, com milhar e vírgula decimal zerada.
func TestQuantityNumbers(t *testing.T) {
	cases := map[string]int{
		"3": 3, " 12 ": 12, "+3": 3, "2 un": 2, "3,0": 3, "3,00": 3,
		"1.000": 1000, "1.000,00": 1000, "10.000": 10000, "1 000": 1000,
		"1\u00a0000": 1000, "1\u202f000": 1000,
		"": 0, "0": 0, "-4": 0, "-2,5": 0, "-1.000": 0,
	}
	for in, want := range cases {
		got, err := Quantity(in)
		if err != nil || got != want {
			t.Errorf("Quantity(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
}

func TestQuantityErrors(t *testing.T) {
	cases := map[string]string{
		"2,5":       `a quantidade "2,5" não é um número inteiro`,
		"2.5":       `a quantidade "2.5" não é um número inteiro`,
		"1.0005":    `a quantidade "1.0005" não é um número inteiro`,
		"dez":       `não entendi a quantidade "dez"; escreva só o número`,
		"x3":        `não entendi a quantidade "x3"; escreva só o número`,
		"100001":    "passa do máximo",
		"1.000.000": "passa do máximo",
	}
	for in, want := range cases {
		_, err := Quantity(in)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Quantity(%q): erro %v, esperava conter %q", in, err, want)
		}
	}
}

func TestQuantityAmbiguousOrNotANumber(t *testing.T) {
	for _, c := range []string{"12/05/2026", "1,000", "10-20", "5%"} {
		if n, err := Quantity(c); err == nil {
			t.Errorf("%q virou %d sem avisar", c, n)
		}
	}
	for c, want := range map[string]int{"-": 0, "3x": 3, "2 un": 2, "3,00": 3} {
		if n, err := Quantity(c); err != nil || n != want {
			t.Errorf("%q: %d %v, esperava %d", c, n, err, want)
		}
	}
}
