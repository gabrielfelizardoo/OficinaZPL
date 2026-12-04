package printer

import "bytes"

// usbPacket é o tamanho de um pacote USB das impressoras térmicas comuns (USB 1.1, "full speed").
const usbPacket = 64

// leadIn vai na frente de todo trabalho enviado cru para uma impressora local.
//
// Algumas impressoras USB (por exemplo a Elgin L42DT, que é uma 4BARCODE 4B-2074B) se perdem
// na contagem dos pacotes USB entre um trabalho e outro: quando o trabalho anterior teve um
// número ímpar de pacotes de 64 bytes, a impressora descarta em silêncio o primeiro pacote do
// trabalho seguinte. Numa etiqueta ZPL pequena isso é o trabalho inteiro; numa grande, some o
// ^XA do começo e nada sai. Resultado: imprime uma etiqueta e "engole" as próximas até
// religar a impressora ou reconectar o cabo.
//
// Estes 64 bytes de quebras de linha ocupam exatamente esse primeiro pacote. Se a impressora
// descartar, não faz falta; se não descartar, ZPL, TSPL e EPL ignoram linhas em branco.
var leadIn = bytes.Repeat([]byte("\r\n"), usbPacket/2)

// withLeadIn devolve os dados com o enchimento na frente.
func withLeadIn(data []byte) []byte {
	out := make([]byte, 0, len(leadIn)+len(data))
	out = append(out, leadIn...)
	return append(out, data...)
}
