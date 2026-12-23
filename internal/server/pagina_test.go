package server

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A página: o envio fica antes da lista (recolhido), e há Sair e Atualizar.
func TestPaginaOrdemEBotoes(t *testing.T) {
	_, h, c := newAuthed(t, newFake())
	index := get(t, h, "/", c).Body.String()
	iUp, iList := strings.Index(index, `<details id="upload-box"`), strings.Index(index, `<ul id="list"`)
	if iUp < 0 || iList < 0 || iUp > iList {
		t.Fatal("o envio de arquivo precisa vir num <details> antes da lista")
	}
	if !strings.Contains(index, `id="logout"`) || !strings.Contains(index, `id="refresh"`) {
		t.Fatal("faltam os botões Sair e Atualizar")
	}
	// CSP: nada de estilo inline nem atributo style na página nem no script.
	for name, src := range map[string]string{"index": index, "app.js": mustStatic(t, "app.js")} {
		if strings.Contains(src, "style=") {
			t.Errorf("%s: atributo style (a CSP bloqueia)", name)
		}
	}
	// Sair chama o POST /logout, que já existe e exige a mesma origem.
	if !strings.Contains(mustStatic(t, "app.js"), `fetch("/logout", { method: "POST"`) {
		t.Error("Sair precisa chamar POST /logout")
	}
}

// Contagem sem "(s)" e as duas formas mandadas pelo servidor para etiquetas enviadas.
func TestPaginaFrasesDeContagem(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node não instalado")
	}
	dir := t.TempDir()
	js := filepath.Join(dir, "i18n.js")
	if err := os.WriteFile(js, []byte(mustStatic(t, "i18n.js")), 0o600); err != nil {
		t.Fatal(err)
	}
	runner := filepath.Join(dir, "run.js")
	const script = `
const fs = require("fs"), vm = require("vm");
const sb = { window: { navigator: { languages: ["en-US"] } } };
vm.runInNewContext(fs.readFileSync(process.argv[2], "utf8"), sb);
const o = sb.window.OZI18n;
const out = {
  um: o.t("status.one", { n: 1 }), quatro: o.t("status.count", { n: 4 }),
  velha: o.serverText("3 etiqueta(s) enviada(s) para Zebra"),
  nova: o.serverText("3 etiquetas enviadas para Zebra"),
  uma: o.serverText("1 etiqueta enviada para Zebra"),
};
console.log(JSON.stringify(out));`
	if err := os.WriteFile(runner, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	outB, err := exec.Command(node, runner, js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, outB)
	}
	var out map[string]string
	if err := json.Unmarshal(outB, &out); err != nil {
		t.Fatalf("saída do node: %v\n%s", err, outB)
	}
	want := map[string]string{
		"um": "1 label", "quatro": "4 labels",
		"velha": "3 labels sent to Zebra", "nova": "3 labels sent to Zebra", "uma": "1 label sent to Zebra",
	}
	for k, w := range want {
		if out[k] != w {
			t.Errorf("%s: %q, esperava %q", k, out[k], w)
		}
	}
	// Em português, a contagem não tem "(s)".
	if !regexp.MustCompile(`"status\.count": "\{n\} etiquetas"`).MatchString(mustStatic(t, "i18n.js")) {
		t.Error("contagem em português sem plural certo")
	}
}

func mustStatic(t *testing.T, name string) string {
	t.Helper()
	b, err := staticFS.ReadFile("static/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
