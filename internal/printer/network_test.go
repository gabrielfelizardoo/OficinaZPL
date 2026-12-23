package printer

import (
	"net"
	"strings"
	"testing"
	"time"
)

// servidorTCP abre uma porta local livre e devolve o ouvinte e a porta.
func servidorTCP(t *testing.T) (net.Listener, int) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	return ln, ln.Addr().(*net.TCPAddr).Port
}

// Impressora lenta: lê pouco de cada vez, e o envio inteiro dura mais que o prazo. Como ela
// aceita dados o tempo todo, o envio não pode falhar.
func TestSendTCPSlowPrinterOutlastsStall(t *testing.T) {
	old := sendStall
	sendStall = 200 * time.Millisecond
	defer func() { sendStall = old }()

	ln, port := servidorTCP(t)
	total := make(chan int, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			total <- -1
			return
		}
		defer c.Close()
		buf := make([]byte, 128<<10)
		n := 0
		for {
			k, err := c.Read(buf)
			n += k
			if err != nil {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		total <- n
	}()

	data := make([]byte, 16<<20)
	start := time.Now()
	if err := SendTCP("127.0.0.1", port, data); err != nil {
		t.Fatalf("impressora lenta, mas aceitando: não deveria falhar: %v", err)
	}
	if time.Since(start) <= sendStall {
		t.Fatal("o teste deveria durar mais que o prazo para provar a renovação")
	}
	if n := <-total; n != len(data) {
		t.Fatalf("a impressora recebeu %d de %d bytes", n, len(data))
	}
}

// Impressora que para de ler: depois do prazo sem aceitar nada, o envio falha e diz quanto foi.
func TestSendTCPStalledPrinterFailsWithProgress(t *testing.T) {
	old := sendStall
	sendStall = 200 * time.Millisecond
	defer func() { sendStall = old }()

	ln, port := servidorTCP(t)
	release := make(chan struct{})
	defer close(release)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		<-release // aceita e nunca lê
	}()

	// Maior que o que o sistema guarda no buffer da conexão.
	data := make([]byte, 32<<20)
	err := SendTCP("127.0.0.1", port, data)
	if err == nil {
		t.Fatal("impressora parada: o envio deveria falhar")
	}
	msg := err.Error()
	for _, trecho := range []string{"caiu durante o envio", "(foram ", "% dos dados)", "confira antes de imprimir de novo"} {
		if !strings.Contains(msg, trecho) {
			t.Fatalf("mensagem sem %q: %s", trecho, msg)
		}
	}
	if strings.Contains(msg, "(foram 100%") {
		t.Fatalf("não deveria dizer que foi tudo: %s", msg)
	}
}
