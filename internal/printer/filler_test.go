package printer

import (
	"bytes"
	"testing"
)

func TestLeadInFillsOneUSBPacket(t *testing.T) {
	job := []byte("^XA^FO50,50^A0N,30,30^FDoi^FS^XZ")
	got := withLeadIn(job)
	if len(leadIn) != usbPacket {
		t.Fatalf("enchimento com %d bytes, esperado %d (um pacote USB)", len(leadIn), usbPacket)
	}
	if !bytes.Equal(got[usbPacket:], job) {
		t.Fatalf("o trabalho depois do enchimento mudou: %q", got[usbPacket:])
	}
	if len(bytes.TrimLeft(got[:usbPacket], "\r\n")) != 0 {
		t.Fatalf("o enchimento deve ter só quebras de linha: %q", got[:usbPacket])
	}
	if &got[0] == &job[0] {
		t.Fatal("withLeadIn não pode reaproveitar o slice original")
	}
}
