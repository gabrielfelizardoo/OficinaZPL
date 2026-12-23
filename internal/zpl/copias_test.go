package zpl

import "testing"

func TestCopies(t *testing.T) {
	cases := map[string]int{
		"^XA^XZ":                1,
		"^XA^PQ0^XZ":            1, // 0 não imprime nada: conta como 1
		"^XA^PQ2^FDx^FS^PQ7^XZ": 7, // vale o último ^PQ
		"^xa^pq 12^xz":          12,
		"^XA^PQ99999999999^XZ":  99_999_999, // limite do que a impressora aceita
	}
	for raw, want := range cases {
		if got := Copies(raw); got != want {
			t.Errorf("Copies(%q) = %d, esperado %d", raw, got, want)
		}
	}
}
