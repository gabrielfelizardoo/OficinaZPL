package printer

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// Impressoras de rede recebem os dados direto pela porta TCP (normalmente 9100, "RAW/JetDirect"),
// sem driver nem fila do sistema.

// NetPrefix identifica, no nome da fila, uma impressora de rede cadastrada no app.
const NetPrefix = "rede:"

// SendTCP envia os dados para host:porta.
func SendTCP(host string, port int, data []byte) error {
	if port <= 0 {
		port = 9100
	}
	addr := net.JoinHostPort(strings.TrimSpace(host), strconv.Itoa(port))
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("não consegui conectar em %s: verifique o IP, a porta e se a impressora está ligada na rede", addr)
	}
	defer conn.Close()
	_ = conn.SetWriteDeadline(time.Now().Add(60 * time.Second))
	if _, err := conn.Write(data); err != nil {
		return fmt.Errorf("a conexão com %s caiu durante o envio", addr)
	}
	return nil
}

// TestTCP só verifica se a porta da impressora responde.
func TestTCP(host string, port int) error {
	if port <= 0 {
		port = 9100
	}
	addr := net.JoinHostPort(strings.TrimSpace(host), strconv.Itoa(port))
	conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		return fmt.Errorf("nada respondeu em %s", addr)
	}
	return conn.Close()
}
