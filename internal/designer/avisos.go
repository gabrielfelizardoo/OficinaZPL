package designer

import (
	"fmt"
	"regexp"
	"strings"
)

// Avisos: a etiqueta sai mesmo assim (Problem.Warning = true). Generate e Batch devolvem só os
// impedimentos; quem quer os avisos chama Warnings.

// chaveRe pega cada {{…}} do texto, reconhecido ou não.
var chaveRe = regexp.MustCompile(`\{\{[^{}]*\}\}`)

// naoAlfanumRe: o que não pode ter num nome de variável vira "_" na sugestão.
var naoAlfanumRe = regexp.MustCompile(`[^A-Za-z0-9_]+`)

// semAcento tira acentos (minúsculas e maiúsculas) para a sugestão de nome.
var semAcento = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n",
	"Á", "A", "À", "A", "Â", "A", "Ã", "A", "Ä", "A",
	"É", "E", "È", "E", "Ê", "E", "Ë", "E",
	"Í", "I", "Ì", "I", "Î", "I", "Ï", "I",
	"Ó", "O", "Ò", "O", "Ô", "O", "Õ", "O", "Ö", "O",
	"Ú", "U", "Ù", "U", "Û", "U", "Ü", "U",
	"Ç", "C", "Ñ", "N",
)

// ElementLabel devolve o nome do elemento como as mensagens o citam: "Texto 2", "Código de barras 1".
// Vazio se o id não existe.
func (d Design) ElementLabel(id string) string {
	for i, e := range d.Elements {
		if e.ID == id {
			return elementLabel(i, e)
		}
	}
	return ""
}

// Warnings devolve os avisos do desenho com os valores dados. Todos têm Warning = true.
//   - EAN-13 com 12 números que já formam um UPC-A válido: falta o zero da frente.
//   - texto com {{…}} que o app não reconhece como variável (ex.: {{descrição}}).
func Warnings(d Design, v Values) []Problem {
	out := []Problem{}
	for i, e := range d.Elements {
		label := elementLabel(i, e)
		if e.Type == "codigo" && e.Symbology == "ean13" {
			text, _ := v.Apply(e.Text)
			data := strings.ReplaceAll(strings.TrimSpace(text), " ", "")
			if len(data) == 12 && onlyDigits(data) && gtinCheck(data[:11]) == data[11] {
				out = append(out, Problem{ElementID: e.ID, Warning: true, Message: label +
					": tem 12 números: parece um EAN-13 que perdeu o zero da frente (0XXXXXXXXXXXX). Confira o código."})
			}
		}
		if e.Type == "texto" || e.Type == "codigo" || e.Type == "qr" {
			vistos := map[string]bool{}
			for _, m := range chaveRe.FindAllString(e.Text, -1) {
				// reconhecido: varRe pega a chave inteira
				if varRe.FindString(m) == m || vistos[m] {
					continue
				}
				vistos[m] = true
				msg := fmt.Sprintf("%s: %s não é uma variável: use só letras sem acento, números e _", label, m)
				if sug := sugestaoNome(m[2 : len(m)-2]); sug != "" {
					msg += fmt.Sprintf(" (ex.: {{%s}})", sug)
				}
				out = append(out, Problem{ElementID: e.ID, Warning: true, Message: msg})
			}
		}
	}
	return out
}

// sugestaoNome tira acentos e troca o que não é letra, número ou _ por "_".
func sugestaoNome(inner string) string {
	s := naoAlfanumRe.ReplaceAllString(semAcento.Replace(strings.TrimSpace(inner)), "_")
	return strings.Trim(s, "_")
}
