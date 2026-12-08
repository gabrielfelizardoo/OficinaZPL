// Package update procura versões novas no GitHub, baixa, confere a assinatura e troca o app.
//
// Segurança: cada versão publica um "atualizacao.json" com o tamanho e o SHA-256 de cada
// arquivo, assinado com uma chave Ed25519 que só existe nos segredos do GitHub. O app tem a
// chave pública embutida e só instala o que bate com essa assinatura e com esse SHA-256.
//
// Privacidade: a única coisa enviada é o pedido do arquivo (como abrir uma página); nenhum
// dado do usuário, das etiquetas ou do computador vai junto.
package update

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ManifestName é o nome do arquivo de dados da atualização em cada versão publicada.
const ManifestName = "atualizacao.json"

// DefaultURL aponta sempre para a versão mais recente publicada.
const DefaultURL = "https://github.com/gabrielfelizardoo/OficinaZPL/releases/latest/download/" + ManifestName

// File descreve um arquivo da versão.
type File struct {
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// Manifest é o conteúdo assinado.
type Manifest struct {
	Version string          `json:"version"`
	Files   map[string]File `json:"files"`
}

// Signed é o arquivo publicado: o conteúdo (base64) e a assinatura dele.
type Signed struct {
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}

// Release é uma versão nova encontrada e pronta para baixar.
type Release struct {
	Manifest
	Asset string // arquivo certo para este computador
	URL   string // de onde baixar
}

var client = &http.Client{Timeout: 10 * time.Minute}

// Check procura uma versão mais nova que current. Devolve nil se já está na mais nova.
func Check(ctx context.Context, manifestURL, current, publicKey string) (*Release, error) {
	key, err := base64.StdEncoding.DecodeString(publicKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return nil, errors.New("chave de atualização inválida")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, manifestURL, nil)
	req.Header.Set("User-Agent", "OficinaZPL-atualizacao")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sem conexão com o servidor de atualizações")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil // nenhuma versão com atualização automática publicada ainda
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("servidor de atualizações respondeu %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	m, err := Verify(data, key)
	if err != nil {
		return nil, err
	}
	if !Newer(m.Version, current) {
		return nil, nil
	}
	asset := AssetName()
	if _, ok := m.Files[asset]; !ok {
		return nil, fmt.Errorf("a versão %s não tem arquivo para este sistema", m.Version)
	}
	return &Release{Manifest: *m, Asset: asset, URL: assetURL(manifestURL, m.Version, asset)}, nil
}

// Verify confere a assinatura e devolve o conteúdo.
func Verify(data []byte, key ed25519.PublicKey) (*Manifest, error) {
	var s Signed
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, errors.New("dados de atualização inválidos")
	}
	payload, err1 := base64.StdEncoding.DecodeString(s.Payload)
	sig, err2 := base64.StdEncoding.DecodeString(s.Signature)
	if err1 != nil || err2 != nil || !ed25519.Verify(key, payload, sig) {
		return nil, errors.New("assinatura da atualização não confere; nada foi instalado")
	}
	var m Manifest
	if err := json.Unmarshal(payload, &m); err != nil || m.Version == "" {
		return nil, errors.New("dados de atualização inválidos")
	}
	return &m, nil
}

// assetURL troca ".../releases/latest/download/atualizacao.json" pelo endereço fixo da versão,
// para não baixar arquivos de uma versão que saiu no meio do caminho.
func assetURL(manifestURL, version, asset string) string {
	const latest = "/releases/latest/download/"
	if i := strings.Index(manifestURL, latest); i >= 0 {
		return manifestURL[:i] + "/releases/download/v" + version + "/" + asset
	}
	return manifestURL[:strings.LastIndex(manifestURL, "/")+1] + asset
}

// Newer diz se a versão a é mais nova que b (formato 1.2.3; o que vier depois de + ou - é ignorado).
func Newer(a, b string) bool {
	pa, pb := parts(a), parts(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func parts(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "+-"); i >= 0 {
		v = v[:i]
	}
	var out [3]int
	for i, p := range strings.SplitN(v, ".", 3) {
		out[i], _ = strconv.Atoi(p)
	}
	return out
}

// ---------- onde o app está instalado ----------

// Install descreve o app em execução.
type Install struct {
	Exe    string // executável
	Bundle string // Mac: a pasta OficinaZPL.app
	Kind   string // "mac", "windows-instalado", "windows-portatil", "linux"
}

// Current descobre como o app foi instalado.
func Current() (Install, error) {
	exe, err := os.Executable()
	if err != nil {
		return Install{}, err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	in := Install{Exe: exe}
	switch runtime.GOOS {
	case "darwin":
		in.Kind = "mac"
		in.Bundle = filepath.Dir(filepath.Dir(filepath.Dir(exe)))
		if !strings.HasSuffix(in.Bundle, ".app") {
			return in, errors.New("o app não está num pacote .app")
		}
	case "windows":
		in.Kind = "windows-portatil"
		if _, err := os.Stat(filepath.Join(filepath.Dir(exe), "uninstall.exe")); err == nil {
			in.Kind = "windows-instalado"
		}
	default:
		in.Kind = "linux"
	}
	return in, nil
}

// AssetName é o arquivo da versão que serve para este computador.
func AssetName() string {
	in, _ := Current()
	switch in.Kind {
	case "mac":
		return "OficinaZPL-macos-universal.zip"
	case "windows-instalado":
		return "OficinaZPL-windows-amd64-installer.exe"
	case "windows-portatil":
		return "OficinaZPL-windows-amd64-portatil.zip"
	default:
		return "OficinaZPL-linux-amd64.tar.gz"
	}
}

// CanInstall diz se dá para trocar o app sozinho e, se não der, por quê (em português simples).
func CanInstall() (bool, string) {
	in, err := Current()
	if err != nil {
		return false, err.Error()
	}
	if in.Kind == "mac" && strings.Contains(in.Bundle, "/AppTranslocation/") {
		return false, "Para atualizar sozinho, arraste a OficinaZPL para a pasta Aplicativos e abra de lá."
	}
	if in.Kind == "windows-instalado" {
		return true, "" // o instalador pede permissão de administrador
	}
	dir := filepath.Dir(in.Exe)
	if in.Kind == "mac" {
		dir = filepath.Dir(in.Bundle)
	}
	f, err := os.CreateTemp(dir, ".ozpl-teste-")
	if err != nil {
		return false, "Sem permissão para trocar o app na pasta " + dir + "."
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	return true, ""
}

// ---------- baixar ----------

// Download baixa o arquivo da versão para dir, conferindo tamanho e SHA-256.
func Download(ctx context.Context, r *Release, dir string, progress func(done, total int64)) (string, error) {
	want := r.Files[r.Asset]
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, r.URL, nil)
	req.Header.Set("User-Agent", "OficinaZPL-atualizacao")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("não consegui baixar a atualização")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("não consegui baixar a atualização (%d)", resp.StatusCode)
	}
	path := filepath.Join(dir, r.Asset)
	// Baixa num arquivo novo, com nome aleatório (não segue um link deixado na pasta), e só
	// depois de conferido ganha o nome final.
	f, err := os.CreateTemp(dir, "."+r.Asset+".*.part")
	if err != nil {
		return "", err
	}
	part := f.Name()
	defer os.Remove(part)
	h := sha256.New()
	var done int64
	buf := make([]byte, 256<<10)
	body := io.LimitReader(resp.Body, want.Size+1)
	for {
		n, rerr := body.Read(buf)
		if n > 0 {
			if _, err := f.Write(buf[:n]); err != nil {
				f.Close()
				return "", err
			}
			h.Write(buf[:n])
			done += int64(n)
			if progress != nil {
				progress(done, want.Size)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return "", fmt.Errorf("a conexão caiu durante o download")
		}
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if done != want.Size || hex.EncodeToString(h.Sum(nil)) != want.SHA256 {
		return "", errors.New("o arquivo baixado não confere com a assinatura; nada foi instalado")
	}
	if err := os.Rename(part, path); err != nil {
		return "", err
	}
	return path, nil
}

// ---------- trocar ----------

// Apply troca o app pela versão baixada e abre a versão nova com args.
// Quem chama deve fechar o app logo depois (a versão nova espera ele fechar).
// sha256 é o do manifesto assinado: o arquivo é conferido de novo antes de trocar o app
// (e, no Windows, mais uma vez logo antes de o instalador rodar como administrador).
func Apply(downloaded, sha256 string, args []string) error {
	in, err := Current()
	if err != nil {
		return err
	}
	if err := checkSHA256(downloaded, sha256); err != nil {
		return err
	}
	switch in.Kind {
	case "mac":
		return applyMac(in, downloaded, args)
	case "windows-instalado":
		return applyWindowsInstaller(in, downloaded, sha256, args)
	case "windows-portatil":
		return applyReplaceExe(in, downloaded, "OficinaZPL.exe", args)
	default:
		return applyReplaceExe(in, downloaded, "OficinaZPL", args)
	}
}

// checkSHA256 confere o arquivo baixado contra o SHA-256 do manifesto assinado.
func checkSHA256(path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if want == "" || !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), want) {
		return errors.New("o arquivo baixado mudou depois de conferido; nada foi instalado")
	}
	return nil
}

const waitEnv = "OZPL_ESPERAR_PID"

func relaunch(exe string, args []string) error {
	env := append(os.Environ(), waitEnv+"="+strconv.Itoa(os.Getpid()))
	return startDetached(exe, args, env)
}

// WaitForPrevious é chamado no começo do app: se ele foi aberto por uma atualização, espera a
// versão anterior fechar (senão a trava de "só uma janela" mandaria tudo para a janela velha).
func WaitForPrevious() {
	pid, _ := strconv.Atoi(os.Getenv(waitEnv))
	os.Unsetenv(waitEnv)
	if pid <= 0 {
		return
	}
	for i := 0; i < 150 && processAlive(pid); i++ {
		time.Sleep(100 * time.Millisecond)
	}
}

func applyMac(in Install, zipPath string, args []string) error {
	parent := filepath.Dir(in.Bundle)
	stage, err := os.MkdirTemp(parent, ".OficinaZPL-atualizacao-")
	if err != nil {
		return fmt.Errorf("sem permissão para atualizar em %s", parent)
	}
	defer os.RemoveAll(stage)
	if err := unzip(zipPath, stage); err != nil {
		return err
	}
	fresh := filepath.Join(stage, "OficinaZPL.app")
	newExe := filepath.Join(fresh, "Contents", "MacOS", "OficinaZPL")
	if _, err := os.Stat(newExe); err != nil {
		return errors.New("o pacote da atualização veio incompleto")
	}
	old := filepath.Join(parent, ".OficinaZPL-anterior.app")
	os.RemoveAll(old)
	if err := os.Rename(in.Bundle, old); err != nil {
		return err
	}
	if err := os.Rename(fresh, in.Bundle); err != nil {
		os.Rename(old, in.Bundle) // volta a versão que estava
		return err
	}
	return relaunch(filepath.Join(in.Bundle, "Contents", "MacOS", "OficinaZPL"), args)
}

// applyReplaceExe troca o executável (Linux e Windows portátil). O arquivo em uso pode ser
// renomeado nos dois sistemas; a cópia antiga é apagada na próxima abertura.
func applyReplaceExe(in Install, archive, member string, args []string) error {
	fresh := in.Exe + ".novo"
	var err error
	if strings.HasSuffix(archive, ".zip") {
		err = extractZipMember(archive, member, fresh)
	} else {
		err = extractTarMember(archive, member, fresh)
	}
	if err != nil {
		return err
	}
	old := in.Exe + ".anterior"
	os.Remove(old)
	if err := os.Rename(in.Exe, old); err != nil {
		os.Remove(fresh)
		return err
	}
	if err := os.Rename(fresh, in.Exe); err != nil {
		os.Rename(old, in.Exe)
		return err
	}
	return relaunch(in.Exe, args)
}

// Cleanup apaga o que sobrou de uma atualização anterior.
func Cleanup(cacheDir string) {
	in, err := Current()
	if err != nil {
		return
	}
	switch in.Kind {
	case "mac":
		os.RemoveAll(filepath.Join(filepath.Dir(in.Bundle), ".OficinaZPL-anterior.app"))
	default:
		os.Remove(in.Exe + ".anterior")
	}
	if cacheDir != "" {
		os.RemoveAll(cacheDir)
	}
}

// ---------- descompactar ----------

func safeJoin(dir, name string) (string, error) {
	p := filepath.Join(dir, name)
	if !strings.HasPrefix(p, filepath.Clean(dir)+string(os.PathSeparator)) {
		return "", fmt.Errorf("caminho inválido no pacote: %s", name)
	}
	return p, nil
}

func unzip(src, dir string) error {
	zr, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		// metadados do Mac guardados pelo ditto ("._arquivo", "__MACOSX/"): o Finder não os
		// extrai como arquivos, e se extraídos quebram o selo da assinatura do app
		if strings.HasPrefix(filepath.Base(f.Name), "._") || strings.HasPrefix(f.Name, "__MACOSX/") {
			continue
		}
		p, err := safeJoin(dir, f.Name)
		if err != nil {
			return err
		}
		mode := f.Mode()
		switch {
		case mode.IsDir():
			if err := os.MkdirAll(p, 0o755); err != nil {
				return err
			}
		case mode&os.ModeSymlink != 0:
			rc, err := f.Open()
			if err != nil {
				return err
			}
			target, _ := io.ReadAll(io.LimitReader(rc, 4096))
			rc.Close()
			if filepath.IsAbs(string(target)) || strings.Contains(string(target), "..") {
				return fmt.Errorf("atalho inválido no pacote: %s", f.Name)
			}
			os.MkdirAll(filepath.Dir(p), 0o755)
			if err := os.Symlink(string(target), p); err != nil {
				return err
			}
		default:
			if err := writeMember(f, p, mode.Perm()|0o200); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeMember(f *zip.File, p string, perm os.FileMode) error {
	os.MkdirAll(filepath.Dir(p), 0o755)
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, io.LimitReader(rc, 512<<20)); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func extractZipMember(src, member, dst string) error {
	zr, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if filepath.Base(f.Name) == member && !f.Mode().IsDir() {
			return writeMember(f, dst, 0o755)
		}
	}
	return fmt.Errorf("%s não está no pacote", member)
}

func extractTarMember(src, member, dst string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return fmt.Errorf("%s não está no pacote", member)
		}
		if err != nil {
			return err
		}
		if h.Typeflag == tar.TypeReg && filepath.Base(h.Name) == member {
			out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, io.LimitReader(tr, 512<<20)); err != nil {
				out.Close()
				return err
			}
			return out.Close()
		}
	}
}
