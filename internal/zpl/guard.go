package zpl

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
)

// Canais automáticos (servidor na rede, sites, pasta monitorada) mandam ZPL que ninguém
// conferiu na tela. Guard tira desse ZPL os comandos que mudam a impressora para sempre
// (gravar configuração, rede, senha, memória flash, reiniciar…) e conta quantas etiquetas
// a impressora vai de fato imprimir, com o ^PQ de cada formato.
//
// O ZPL é lido do jeito que a impressora lê: todo ^ ou ~ começa um comando, inclusive no
// meio de um ^FD. Por isso os comandos que trocam esses caracteres (^CC, ^CT, ^CD) também
// saem: sem eles, nada escapa da leitura. Quebras de linha entre as letras de um comando
// são ignoradas, como na impressora.

// blocked são comandos que nunca passam por um canal automático.
var blocked = map[string]bool{
	// gravar, restaurar ou apagar configuração; reiniciar; memória
	"^JU": true, "~JR": true, "^JB": true, "~JB": true, "^JI": true, "~JI": true, "^JJ": true,
	"^JT": true, "^JW": true, "^JH": true, "~JF": true, "~JN": true, "~JO": true,
	"^CM": true, "^TO": true, "^MP": true, "^MA": true, "^MI": true,
	// troca dos caracteres de comando (deixaria comandos passarem sem ser vistos)
	"^CC": true, "~CC": true, "^CT": true, "~CT": true, "^CD": true, "~CD": true,
	// relógio, sensores, cabeça de impressão, comunicação, alertas, modo
	"^SC": true, "^SR": true, "^SS": true, "^ST": true, "^SX": true, "^SQ": true, "^SZ": true,
	"^SI": true, "^SO": true, "^SL": true,
	// rede sem fio
	"^WA": true, "^WE": true, "^WL": true, "^WP": true, "^WR": true, "~WR": true, "^WS": true, "^WX": true,
	// fontes e firmware gravados na impressora. As fontes levam dados binários com
	// tamanho declarado, que não dá para acompanhar aqui; etiquetas prontas não usam.
	// (~DY tem regra própria: ver graphicTextDY.)
	"~DB": true, "~DE": true, "~DS": true, "~DT": true, "~DU": true,
}

// blockedFamily: toda a família sai (rede ^N…, ~N… e senha, nome e idioma ^K…, ~K…).
var blockedFamily = map[string]bool{"^N": true, "~N": true, "^K": true, "~K": true}

// ramOnly são comandos que guardam ou apagam objetos na impressora. Valem só na memória
// R: (some ao desligar), que é como etiquetas de transportadora usam gráficos; para E:,
// B:, A:, Z: ou "*" (todas), saem.
var ramOnly = map[string]bool{"~DG": true, "^DF": true, "^IS": true, "^ID": true}

// Guarded é o ZPL depois de Guard.
type Guarded struct {
	Data []byte
	// Labels é quantas etiquetas a impressora imprime: cada formato ^XA…^XZ vale o seu ^PQ (1 sem ^PQ).
	Labels int
	// Removed lista os comandos tirados, sem repetir (ex.: "^JU", "~JR").
	Removed []string
}

// Guard filtra o ZPL de um canal automático. Ver o começo do arquivo.
func Guard(data []byte) Guarded {
	var out bytes.Buffer
	out.Grow(len(data))
	var g Guarded
	seen := map[string]bool{}
	remove := func(name string) {
		if !seen[name] {
			seen[name] = true
			g.Removed = append(g.Removed, name)
		}
	}
	inFormat := false
	qty := 1
	i := 0
	// Texto antes do primeiro comando e entre formatos não é etiqueta: a impressora ignora,
	// a não ser comandos Set-Get-Do ("! U1 …") ou JSON ("{}{…}"), que mudam a configuração.
	// Fora de um formato, então, só passam comandos.
	if j := bytes.IndexAny(data, "^~"); j > 0 {
		i = j
	} else if j < 0 {
		i = len(data)
	}
	for i < len(data) {
		// data[i] é ^ ou ~: lê o comando e os parâmetros até o próximo ^ ou ~.
		end := len(data)
		if j := bytes.IndexAny(data[i+1:], "^~"); j >= 0 {
			end = i + 1 + j
		}
		cmd := data[i:end]
		name, params := commandName(cmd)
		upper := strings.ToUpper(name)
		keep := true
		switch {
		case len(upper) < 3:
			// prefixo sozinho no fim do arquivo: fica como está
		case blocked[upper] || blockedFamily[upper[:2]]:
			keep = false
		case upper == "~DY" && !graphicTextDY(params):
			keep = false
		case ramOnly[upper] && !onRAM(params):
			keep = false
		}
		switch upper {
		case "^XA":
			inFormat, qty = true, 1
		case "^XZ":
			if inFormat {
				g.Labels += qty
			}
			inFormat = false
		case "^PQ":
			if n := pqQuantity(params); n > 0 {
				qty = n
			}
		}
		if keep {
			if inFormat && upper != "^XZ" {
				out.Write(dropSGD(cmd))
			} else {
				out.Write(cutSGD(cmd))
			}
		} else {
			remove(upper)
		}
		i = end
	}
	if inFormat { // formato sem ^XZ: a impressora ainda imprime o que recebeu
		g.Labels += qty
	}
	g.Data = out.Bytes()
	return g
}

// commandName devolve o comando (prefixo + duas letras, sem quebras de linha no meio) e o
// resto, os parâmetros.
func commandName(cmd []byte) (string, string) {
	name := []byte{cmd[0]}
	k := 1
	for k < len(cmd) && len(name) < 3 {
		if c := cmd[k]; c != '\r' && c != '\n' {
			name = append(name, c)
		}
		k++
	}
	return string(name), string(cmd[k:])
}

// onRAM diz se o objeto do comando fica na memória R: (o padrão quando não diz o lugar).
func onRAM(params string) bool {
	p := strings.TrimLeft(params, " \r\n")
	if len(p) >= 2 && p[1] == ':' {
		return p[0] == 'R' || p[0] == 'r'
	}
	return true
}

// graphicTextDY diz se um ~DY (~DYd:f,b,x,t,w,dados) é gráfico em texto na memória R:: formato
// b = A, extensão x = G (GRF), dados hexadecimais ou :Z64:/:B64:. Dados binários não dá para
// acompanhar aqui (o tamanho deles é declarado e pode ter qualquer byte), então saem.
func graphicTextDY(params string) bool {
	f := strings.SplitN(strings.TrimLeft(params, " \r\n"), ",", 6)
	if len(f) < 6 || !onRAM(f[0]) {
		return false
	}
	up := func(i int) string { return strings.ToUpper(strings.TrimSpace(f[i])) }
	return up(1) == "A" && (up(2) == "G" || up(2) == "GRF") && textData(f[5])
}

var (
	hexDataRe = regexp.MustCompile(`^[0-9A-Fa-f\s]*$`)
	b64DataRe = regexp.MustCompile(`(?i)^:(Z64|B64):[A-Za-z0-9+/=:\s]*$`)
)

// textData diz se os dados são texto: hexadecimal, ou Z64/B64 (base64 com prefixo).
func textData(d string) bool {
	return hexDataRe.MatchString(d) || b64DataRe.MatchString(strings.TrimSpace(d))
}

// pqQuantity lê o total de etiquetas de ^PQq,p,r,o.
func pqQuantity(params string) int {
	q := strings.TrimSpace(strings.SplitN(params, ",", 2)[0])
	n, err := strconv.Atoi(q)
	if err != nil || n < 1 {
		return 0
	}
	return n
}

// cutSGD, para comandos fora de um formato (e o ^XZ, que fecha um): corta do primeiro
// "! U" ou "{}{" em diante. Ali não há texto de etiqueta, e os dados de um ~DG (hexadecimal)
// nunca têm esses caracteres.
func cutSGD(cmd []byte) []byte {
	up := bytes.ToUpper(cmd)
	cut := len(cmd)
	for _, mark := range [][]byte{[]byte("! U"), []byte("!U"), []byte("{}{")} {
		if j := bytes.Index(up, mark); j >= 0 && j < cut {
			cut = j
		}
	}
	return cmd[:cut]
}

// dropSGD, para comandos dentro de um formato: tira as linhas que começam com Set-Get-Do
// ("! U1 setvar …") ou JSON ("{}{…}"). No meio de uma linha é texto da etiqueta.
func dropSGD(cmd []byte) []byte {
	if !bytes.Contains(cmd, []byte("!")) && !bytes.Contains(cmd, []byte("{}")) {
		return cmd
	}
	lines := bytes.SplitAfter(cmd, []byte("\n"))
	var out bytes.Buffer
	for n, l := range lines {
		t := bytes.ToUpper(bytes.TrimLeft(l, " \t\r"))
		sgd := bytes.HasPrefix(t, []byte("! U")) || bytes.HasPrefix(t, []byte("!U")) || bytes.HasPrefix(t, []byte("{}{"))
		if sgd && n > 0 {
			continue
		}
		out.Write(l)
	}
	return out.Bytes()
}
