package browserprint

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Os sites perguntam o estado da impressora antes de imprimir. As impressoras que o
// OficinaZPL usa nem sempre sabem responder (TSPL, EPL, driver do sistema), então o
// app responde por elas: "pronta, sem erros". Se faltar papel, a impressora para e
// avisa do jeito dela, como numa impressão pelo app.

// hqesReady é a resposta do ~HQES de uma impressora sem erros nem avisos, no layout
// de uma impressora de verdade: linhas de 46 colunas entre STX e ETX. As bibliotecas
// leem posições fixas (por exemplo, o caractere 70 é o "há erro", 84 é "pausada",
// 87 e 88 são cabeça e papel), por isso o espaçamento importa.
var hqesReady = "\x02\r\n" +
	pad46("  PRINTER STATUS") + "\r\n" +
	pad46("   ERRORS:         0 00000000 00000000") + "\r\n" +
	pad46("   WARNINGS:       0 00000000 00000000") + "\r\n" +
	"\x03"

func pad46(s string) string { return s + strings.Repeat(" ", 46-len(s)) }

// hsReady é a resposta do ~HS (três linhas entre STX e ETX) com tudo zerado:
// sem falta de papel, sem pausa, cabeça fechada, nada na fila.
const hsReady = "\x02030,0,0,0000,000,0,0,0,000,0,0,0\x03\r\n" +
	"\x02000,0,0,0,0,2,4,0,00000000,1,000\x03\r\n" +
	"\x020000,0\x03\r\n"

// sgdValues são as variáveis de configuração que o OficinaZPL sabe responder.
// "zpl": o app recebe ZPL e converte, se a impressora falar outra linguagem.
var sgdValues = map[string]string{
	"device.languages": "zpl",
}

var (
	reGetvar = regexp.MustCompile(`(?i)!\s*U1\s+getvar\s+"?([A-Za-z0-9_.]+)"?`)
	reCmd    = regexp.MustCompile(`[~^][A-Za-z]{2}[A-Za-z0-9]*`)
)

// Answer responde às perguntas que um site manda sem etiqueta (sem ^XA).
// Devolve as respostas para /read e uma frase simples para o registro.
func Answer(data string) ([]string, string) {
	d := strings.TrimSpace(data)
	up := strings.ToUpper(d)
	switch {
	case strings.Contains(up, "~HQES"):
		return []string{hqesReady}, `Perguntou o estado da impressora (~HQES): o OficinaZPL respondeu "pronta".`
	case strings.Contains(up, "~HS"):
		return []string{hsReady}, `Perguntou o estado da impressora (~HS): o OficinaZPL respondeu "pronta".`
	case reGetvar.MatchString(d):
		var answers, names []string
		for _, m := range reGetvar.FindAllStringSubmatch(d, -1) {
			name := strings.ToLower(m[1])
			v, known := sgdValues[name]
			if !known {
				v = "?"
			}
			answers = append(answers, `"`+v+`"`)
			names = append(names, name+"="+v)
		}
		return answers, "Perguntou a configuração da impressora (" + strings.Join(names, ", ") + ")."
	case strings.HasPrefix(d, "{}"):
		var ask map[string]any
		if err := json.Unmarshal([]byte(strings.TrimPrefix(d, "{}")), &ask); err != nil {
			return nil, "Mandou um comando de configuração que o OficinaZPL não entendeu."
		}
		out := map[string]string{}
		var names []string
		for k := range ask {
			v, known := sgdValues[strings.ToLower(k)]
			if !known {
				v = "?"
			}
			out[k] = v
			names = append(names, k+"="+v)
		}
		sort.Strings(names)
		b, _ := json.Marshal(out)
		return []string{string(b)}, "Perguntou a configuração da impressora (" + strings.Join(names, ", ") + ")."
	}
	// Outro comando sem etiqueta (calibrar, cancelar…): não vai para a impressora.
	cmd := reCmd.FindString(d)
	if cmd == "" {
		return nil, "Mandou um pedido sem etiqueta que o OficinaZPL não reconhece. Nada foi impresso."
	}
	return nil, fmt.Sprintf("Mandou o comando %s, que o OficinaZPL não repassa. Nada foi impresso.", strings.ToUpper(cmd))
}
