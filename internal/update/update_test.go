package update

import (
	"archive/zip"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func sign(t *testing.T, priv ed25519.PrivateKey, m Manifest) []byte {
	payload, _ := json.Marshal(m)
	out, _ := json.Marshal(Signed{
		Payload:   base64.StdEncoding.EncodeToString(payload),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, payload)),
	})
	return out
}

func TestNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{{"0.2.2", "0.2.1", true}, {"0.10.0", "0.9.9", true}, {"0.2.1", "0.2.1", false}, {"0.2.0", "0.2.1", false}, {"v1.0.0", "0.9.0+abc", true}, {"0.2.1", "dev", true}}
	for _, c := range cases {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestAssetURL(t *testing.T) {
	got := assetURL(DefaultURL, "0.2.2", "x.zip")
	if got != "https://github.com/gabrielfelizardoo/OficinaZPL/releases/download/v0.2.2/x.zip" {
		t.Fatal(got)
	}
	if got := assetURL("http://127.0.0.1:9/a/atualizacao.json", "1.0.0", "x.zip"); got != "http://127.0.0.1:9/a/x.zip" {
		t.Fatal(got)
	}
}

func TestCheckAndDownload(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	_, other, _ := ed25519.GenerateKey(rand.Reader)
	asset := AssetName()
	content := []byte("conteúdo da versão nova")
	sum := sha256.Sum256(content)
	m := Manifest{Version: "9.9.9", Files: map[string]File{asset: {SHA256: hex.EncodeToString(sum[:]), Size: int64(len(content))}}}
	manifest := sign(t, priv, m)
	forged := sign(t, other, m)
	served := content
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/" + ManifestName:
			w.Write(manifest)
		case "/falsa/" + ManifestName:
			w.Write(forged)
		case "/" + asset:
			w.Write(served)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	key := base64.StdEncoding.EncodeToString(pub)
	ctx := context.Background()

	if r, err := Check(ctx, srv.URL+"/"+ManifestName, "9.9.9", key); err != nil || r != nil {
		t.Fatalf("já está na mais nova: %v %v", r, err)
	}
	if _, err := Check(ctx, srv.URL+"/falsa/"+ManifestName, "0.1.0", key); err == nil {
		t.Fatal("assinatura de outra chave foi aceita")
	}
	if r, err := Check(ctx, srv.URL+"/nada/"+ManifestName, "0.1.0", key); err != nil || r != nil {
		t.Fatal("sem atualização publicada deveria ser só 'nada novo'")
	}
	r, err := Check(ctx, srv.URL+"/"+ManifestName, "0.2.1", key)
	if err != nil || r == nil || r.Version != "9.9.9" {
		t.Fatalf("não achou a versão nova: %v %v", r, err)
	}
	dir := t.TempDir()
	path, err := Download(ctx, r, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); string(b) != string(content) {
		t.Fatal("conteúdo baixado diferente")
	}
	served = []byte("conteúdo trocado no meio do caminho!!")
	if _, err := Download(ctx, r, t.TempDir(), nil); err == nil {
		t.Fatal("arquivo adulterado foi aceito")
	}
}

func TestUnzipRejectsTraversal(t *testing.T) {
	p := filepath.Join(t.TempDir(), "mau.zip")
	f, _ := os.Create(p)
	zw := zip.NewWriter(f)
	w, _ := zw.Create("../fora.txt")
	w.Write([]byte("x"))
	zw.Close()
	f.Close()
	if err := unzip(p, t.TempDir()); err == nil {
		t.Fatal("zip com ../ foi aceito")
	}
}

func TestCheckSHA256(t *testing.T) {
	p := filepath.Join(t.TempDir(), "instalador.exe")
	if err := os.WriteFile(p, []byte("versão nova"), 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("versão nova"))
	if err := checkSHA256(p, hex.EncodeToString(sum[:])); err != nil {
		t.Fatalf("arquivo certo foi recusado: %v", err)
	}
	if err := os.WriteFile(p, []byte("trocado"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := checkSHA256(p, hex.EncodeToString(sum[:])); err == nil {
		t.Fatal("arquivo trocado depois do download deveria ser recusado")
	}
	if err := checkSHA256(p, ""); err == nil {
		t.Fatal("sem SHA-256 não pode instalar")
	}
}
