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

// sendBlock é o tamanho de cada pedaço enviado; antes de cada um o prazo é renovado.
const sendBlock = 16 << 10

// sendStall é quanto tempo a impressora pode ficar sem aceitar dados antes de o envio falhar.
// É variável para o teste usar milissegundos.
var sendStall = 60 * time.Second

// SendTCP envia os dados para host:porta. Um trabalho longo não corta: o prazo é renovado a
// cada bloco, então só falha se a impressora ficar sem aceitar nada por sendStall.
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
	sent := 0
	for sent < len(data) {
		end := sent + sendBlock
		if end > len(data) {
			end = len(data)
		}
		_ = conn.SetWriteDeadline(time.Now().Add(sendStall))
		n, err := conn.Write(data[sent:end])
		sent += n
		if err != nil {
			return fmt.Errorf("a conexão com %s caiu durante o envio (foram %d%% dos dados); parte das etiquetas pode ter saído, confira antes de imprimir de novo", addr, sent*100/len(data))
		}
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
