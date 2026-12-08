package pdf

import (
	"bytes"
	"compress/zlib"
	"errors"
	"io"
	"regexp"
	"strconv"
)

// Leitura do número de páginas de um PDF que vem de fora (por exemplo, dentro de um .zip
// da pasta monitorada), para recusar documentos enormes antes de mandá-los à impressora.
//
// Não é um leitor de PDF completo: conta os objetos de página (/Type /Page), inclusive os
// guardados em "object streams" compactados, e o maior /Count da árvore de páginas, e fica
// com o maior dos dois. Quando não dá para saber (nenhuma página achada, object stream com
// outra compressão ou que não abre), devolve erro: na dúvida, o PDF não é impresso.

// maxObjStmBytes limita o que é descompactado dos object streams de um PDF, somados.
const maxObjStmBytes = 64 << 20

var (
	pageRe    = regexp.MustCompile(`/Type\s*/Page\b`)
	countRe   = regexp.MustCompile(`/Count\s+(\d+)`)
	objStmRe  = regexp.MustCompile(`/Type\s*/ObjStm\b`)
	flateOnly = regexp.MustCompile(`^\s*\[?\s*/FlateDecode\s*\]?\s*$`)
	filterRe  = regexp.MustCompile(`/Filter\s*(\[[^\]]*\]|/[A-Za-z0-9]+)`)
	nameEsc   = regexp.MustCompile(`#[0-9A-Fa-f]{2}`)
)

// ErrUnknownPages diz que não deu para saber quantas páginas o PDF tem.
var ErrUnknownPages = errors.New("não consegui contar as páginas do PDF")

// CountPages devolve quantas páginas o PDF tem (ou mais, nunca menos, nos casos que entende).
func CountPages(data []byte) (int, error) {
	streams := objStmRe.FindAllIndex(data, -1)
	plain := unescapeNames(data)
	if len(objStmRe.FindAllIndex(plain, -1)) != len(streams) {
		return 0, ErrUnknownPages // object stream com o nome escrito de outro jeito
	}
	parts := [][]byte{plain}
	budget := maxObjStmBytes
	for _, loc := range streams {
		body, err := objectStream(data, loc[0], &budget)
		if err != nil {
			return 0, err
		}
		parts = append(parts, unescapeNames(body))
	}
	pages, count := 0, 0
	for _, p := range parts {
		pages += len(pageRe.FindAllIndex(p, -1))
		for _, m := range countRe.FindAllSubmatch(p, -1) {
			n, err := strconv.Atoi(string(m[1]))
			if err != nil {
				return 0, ErrUnknownPages // número grande demais
			}
			count = max(count, n)
		}
	}
	if n := max(pages, count); n > 0 {
		return n, nil
	}
	return 0, ErrUnknownPages
}

// unescapeNames troca os #xx dos nomes pelo caractere (/P#61ge vira /Page).
func unescapeNames(b []byte) []byte {
	return nameEsc.ReplaceAllFunc(b, func(m []byte) []byte {
		v, _ := strconv.ParseUint(string(m[1:]), 16, 8)
		return []byte{byte(v)}
	})
}

// objectStream descompacta o object stream cujo dicionário contém a posição at.
func objectStream(data []byte, at int, budget *int) ([]byte, error) {
	start := bytes.LastIndex(data[:at], []byte("obj"))
	rel := bytes.Index(data[at:], []byte("stream"))
	if start < 0 || rel < 0 {
		return nil, ErrUnknownPages
	}
	dict := data[start : at+rel]
	f := filterRe.FindSubmatch(dict)
	if f == nil || !flateOnly.Match(f[1]) || bytes.Contains(dict, []byte("/DecodeParms")) {
		return nil, ErrUnknownPages
	}
	body := data[at+rel+len("stream"):]
	body = bytes.TrimPrefix(body, []byte("\r"))
	body = bytes.TrimPrefix(body, []byte("\n"))
	zr, err := zlib.NewReader(bytes.NewReader(body))
	if err != nil {
		return nil, ErrUnknownPages
	}
	out, err := io.ReadAll(io.LimitReader(zr, int64(*budget)+1))
	if len(out) > *budget {
		return nil, errors.New("PDF compactado demais")
	}
	if err != nil {
		return nil, ErrUnknownPages
	}
	*budget -= len(out)
	return out, nil
}
