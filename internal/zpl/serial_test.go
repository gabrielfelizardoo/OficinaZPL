package zpl

import (
	"reflect"
	"strings"
	"testing"
)

// steps devolve o que sai no campo em cada passo.
func steps(t *testing.T, field string, at ...int) string {
	t.Helper()
	var out []string
	for _, s := range at {
		got, err := SerialStep("^XA^FO1,1"+field+"^FS^XZ", s)
		if err != nil {
			t.Fatalf("%s passo %d: %v", field, s, err)
		}
		_, got, _ = strings.Cut(got, "^FD")
		got, _, _ = strings.Cut(got, "^FS")
		out = append(out, got)
	}
	return strings.Join(out, " ")
}

func TestSerialStep(t *testing.T) {
	first3 := []int{0, 1, 2}
	cases := []struct {
		field string
		at    []int
		want  string
	}{
		{"^SN001,1,Y", first3, "001 002 003"},
		{"^sn001,1,y\n", first3, "001 002 003"},
		{"^SN001,1,N", []int{0, 1, 9}, "1 2 10"}, // N (o padrão) tira os zeros
		{"^SN001", first3, "1 2 3"},
		{"^SN", first3, "1 2 3"},
		{"^SN998,1,Y", first3, "998 999 1000"},
		{"^SN100,-1,Y", first3, "100 099 098"},
		{"^SN010,5,Y", first3, "010 015 020"},
		{"^SNLOTE 007-A,1,Y", first3, "LOTE 007-A LOTE 008-A LOTE 009-A"},
		{"^SNABC,1,Y", first3, "ABC ABC ABC"},
		{"^SN9999999999999,1,Y", []int{0, 1}, "9999999999999 9000000000000"}, // só os 12 últimos andam
		{"^FH^SNA9_2D,1,Y", []int{0, 1}, "A9_2D A10_2D"},                     // _2D é um traço, não um número
		{"^FH\\^SNA\\30\\39,1,Y", []int{1}, "A10"},
		// exemplos do manual da Zebra
		{"^FDBL0000^SFAAdddd,1", []int{0, 1, 9, 10, 99, 100, 9999, 10000}, "BL0000 BL0001 BL0009 BL0010 BL0099 BL0100 BL9999 BM0000"},
		{"^FDBL00-0^SFAAdd%d,1%1", []int{0, 1, 2, 9, 10, 11}, "BL00-0 BL01-1 BL02-2 BL09-9 BL11-0 BL12-1"},
		{"^FD12A^SFnnA,F", first3, "12A 12F 12K"},
		{"^FDABCD1000EFGH^SF%%%%dddd%%%%,10000", []int{0, 14}, "ABCD1000EFGH ABCD1014EFGH"},
		{"^SFdd^FD08", first3, "08 09 10"}, // ^SF antes do ^FD, sem incremento
		{"^FD0E^SFHH,1", first3, "0E 0F 10"},
		{"^FD07^SFOO,1", []int{1}, "10"},
		{"^FDaz^SFaa,b", []int{1}, "ba"},
		{"^FDção9^SFdd,1", []int{1}, "ção0"}, // acento não conta em bytes
	}
	for _, c := range cases {
		if got := steps(t, c.field, c.at...); got != c.want {
			t.Errorf("%s\n saiu %q\n quer %q", c.field, got, c.want)
		}
	}
}

func TestSerialStepLeavesTheRestAlone(t *testing.T) {
	plain := "^XA\r\n^FO1,1^A0N,30^FDCaixa 001^FS\r\n^PQ3^XZ"
	if got, err := SerialStep(plain, 5); err != nil || got != plain {
		t.Fatalf("sem numeração não deveria mudar: %q %v", got, err)
	}
	got, err := SerialStep("^XA^FO1,1^FD10^FS\r\n^FO2,2^SN10,1,Y\r\n^FS^FO3,3^FD10^FS^XZ", 1)
	if want := "^XA^FO1,1^FD10^FS\r\n^FO2,2^FD11^FS^FO3,3^FD10^FS^XZ"; err != nil || got != want {
		t.Fatalf("só o campo numerado muda: %q %v", got, err)
	}
	if _, err := SerialStep("^XA^FO1,1^SN2,-1,Y^FS^XZ", 3); err == nil {
		t.Fatal("abaixo de zero deveria dar erro")
	}
}

func TestSerialRuns(t *testing.T) {
	sn := "^FO1,1^SN1,1,Y^FS"
	cases := []struct {
		raw, context string
		want         []SerialRun
	}{
		{"^XA^FDx^FS^PQ5^XZ", "", []SerialRun{{0, 5}}},
		{"^XA" + sn + "^XZ", "", []SerialRun{{0, 1}}},
		{"^XA" + sn + "^PQ3^XZ", "", []SerialRun{{0, 1}, {1, 1}, {2, 1}}},
		{"^XA" + sn + "^PQ3,0,1,Y^XZ", "", []SerialRun{{0, 1}, {1, 1}, {2, 1}}},
		{"^XA" + sn + "^PQ5,0,2^XZ", "", []SerialRun{{0, 2}, {1, 2}, {2, 1}}},
		{"^XA^XFR:M.ZPL^FS^PQ2^XZ", "^XA^DFR:M.ZPL^FS" + sn + "^XZ", []SerialRun{{0, 1}, {1, 1}}},
	}
	for _, c := range cases {
		if got := SerialRuns(c.raw, c.context); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: saiu %v, quer %v", c.raw, got, c.want)
		}
	}
}
