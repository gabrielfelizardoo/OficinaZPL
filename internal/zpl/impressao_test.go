package zpl

import "testing"

// fp devolve a impressão digital da primeira etiqueta do texto.
func fp(t *testing.T, raw string) string {
	t.Helper()
	labels := Parse(raw).Labels
	if len(labels) != 1 {
		t.Fatalf("esperava 1 etiqueta em %q, veio %d", raw, len(labels))
	}
	return labels[0].Fingerprint
}

// Dados de ^FD exatos: espaço e maiúscula dentro do texto mudam a etiqueta.
func TestFingerprintKeepsFieldDataExact(t *testing.T) {
	a := fp(t, "^XA^FO1,1^FDCaneca Azul^FS^XZ")
	if a == fp(t, "^XA^FO1,1^FDCanecaAzul^FS^XZ") {
		t.Fatal("espaço dentro do ^FD não pode ser ignorado")
	}
	if a == fp(t, "^XA^FO1,1^FDCANECA AZUL^FS^XZ") {
		t.Fatal("maiúscula dentro do ^FD não pode ser ignorada")
	}
	if fp(t, "^XA^FO1,1^FDCaneca Azul\r\n^FS^XZ") != a {
		t.Fatal("\\r\\n no fim do dado deve ser ignorado")
	}
}

// Fora dos dados, espaço e maiúscula não importam.
func TestFingerprintIgnoresSpacesOutsideData(t *testing.T) {
	a := fp(t, "^XA^FO1,1^FDx^FS^XZ")
	if a != fp(t, "^XA ^fo1, 1 ^FDx^FS ^XZ") {
		t.Fatal("espaço e minúscula fora dos dados deveriam ser ignorados")
	}
}

// ^SN (número serial) é dado: mudar o número muda a etiqueta.
func TestFingerprintSerialIsData(t *testing.T) {
	if fp(t, "^XA^FO1,1^SN001,1,Y^FS^XZ") == fp(t, "^XA^FO1,1^SN002,1,Y^FS^XZ") {
		t.Fatal("^SN diferente tem que dar impressão digital diferente")
	}
}
