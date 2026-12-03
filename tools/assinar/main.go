// Ferramenta de assinatura das versões (usada pela compilação do GitHub).
//
//	go run ./tools/assinar gerar-chave
//	    cria um par de chaves: a pública vai no código (update.go), a privada fica só no
//	    segredo OZPL_ASSINATURA do GitHub (e numa cópia guardada pelo mantenedor).
//
//	OZPL_ASSINATURA=<privada> go run ./tools/assinar manifesto <versão> <arquivos...> > atualizacao.json
//	    gera o arquivo que o app baixa para saber da versão nova: tamanho e SHA-256 de cada
//	    arquivo, tudo assinado com a chave privada.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/gabrielfelizardoo/oficinazpl/internal/update"
)

func main() {
	if len(os.Args) < 2 {
		fail("uso: assinar gerar-chave | assinar manifesto <versão> <arquivos...>")
	}
	switch os.Args[1] {
	case "gerar-chave":
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			fail(err.Error())
		}
		fmt.Println("publica=" + base64.StdEncoding.EncodeToString(pub))
		fmt.Println("privada=" + base64.StdEncoding.EncodeToString(priv.Seed()))
	case "manifesto":
		if len(os.Args) < 4 {
			fail("uso: assinar manifesto <versão> <arquivos...>")
		}
		seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv("OZPL_ASSINATURA")))
		if err != nil || len(seed) != ed25519.SeedSize {
			fail("OZPL_ASSINATURA ausente ou inválida")
		}
		m := update.Manifest{Version: strings.TrimPrefix(os.Args[2], "v"), Files: map[string]update.File{}}
		for _, p := range os.Args[3:] {
			name := filepath.Base(p)
			if name == update.ManifestName {
				continue
			}
			f, err := os.Open(p)
			if err != nil {
				fail(err.Error())
			}
			h := sha256.New()
			n, err := io.Copy(h, f)
			f.Close()
			if err != nil {
				fail(err.Error())
			}
			m.Files[name] = update.File{SHA256: hex.EncodeToString(h.Sum(nil)), Size: n}
		}
		payload, _ := json.Marshal(m)
		sig := ed25519.Sign(ed25519.NewKeyFromSeed(seed), payload)
		out, _ := json.MarshalIndent(update.Signed{
			Payload:   base64.StdEncoding.EncodeToString(payload),
			Signature: base64.StdEncoding.EncodeToString(sig),
		}, "", "  ")
		os.Stdout.Write(append(out, '\n'))
	default:
		fail("comando desconhecido: " + os.Args[1])
	}
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}
