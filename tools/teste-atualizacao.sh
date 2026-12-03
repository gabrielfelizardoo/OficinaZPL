#!/usr/bin/env bash
# Teste de verdade da atualização automática (usado pela compilação do GitHub e localmente).
# Compila uma versão "nova" (9.9.9) e uma "antiga" (0.0.1), com uma chave de teste, serve a nova
# num servidor local e manda a antiga se atualizar sozinha. Passa se a versão que abre depois da
# troca, no mesmo lugar da antiga, for a 9.9.9.
#
#   tools/teste-atualizacao.sh mac | linux | windows-portatil | windows-instalado
set -euo pipefail
cenario="$1"
raiz="$(cd "$(dirname "$0")/.." && pwd)"
cd "$raiz"
base="${RUNNER_TEMP:-$(mktemp -d)}"
tmp="$base/teste-atualizacao-$cenario-$$"
mkdir -p "$tmp/srv" "$tmp/instalado"
WAILS="${WAILS:-wails}"

chaves="$(go run ./tools/assinar gerar-chave)"
PUB="$(echo "$chaves" | sed -n 's/^publica=//p')"
PRIV="$(echo "$chaves" | sed -n 's/^privada=//p')"

compilar() { # versão, extras...
  local v="$1"; shift
  "$WAILS" build "$@" -ldflags "-X main.Version=$v -X main.updatePublicKey=$PUB" >/dev/null
}

case "$cenario" in
  mac)
    compilar 9.9.9 -platform darwin/universal
    (cd build/bin && ditto -c -k --keepParent OficinaZPL.app "$tmp/srv/OficinaZPL-macos-universal.zip")
    compilar 0.0.1 -platform darwin/universal
    ditto build/bin/OficinaZPL.app "$tmp/instalado/OficinaZPL.app"
    exe="$tmp/instalado/OficinaZPL.app/Contents/MacOS/OficinaZPL"
    ;;
  linux)
    compilar 9.9.9 -platform linux/amd64 -tags webkit2_41
    mkdir -p "$tmp/pkg/OficinaZPL" && cp build/bin/OficinaZPL "$tmp/pkg/OficinaZPL/"
    tar -czf "$tmp/srv/OficinaZPL-linux-amd64.tar.gz" -C "$tmp/pkg" OficinaZPL
    compilar 0.0.1 -platform linux/amd64 -tags webkit2_41
    cp build/bin/OficinaZPL "$tmp/instalado/OficinaZPL"
    exe="$tmp/instalado/OficinaZPL"
    ;;
  windows-portatil)
    compilar 9.9.9 -platform windows/amd64
    (cd build/bin && 7z a "$tmp/srv/OficinaZPL-windows-amd64-portatil.zip" OficinaZPL.exe >/dev/null)
    compilar 0.0.1 -platform windows/amd64
    cp build/bin/OficinaZPL.exe "$tmp/instalado/OficinaZPL.exe"
    exe="$tmp/instalado/OficinaZPL.exe"
    ;;
  windows-instalado)
    compilar 9.9.9 -platform windows/amd64 -nsis
    cp build/bin/*installer*.exe "$tmp/srv/OficinaZPL-windows-amd64-installer.exe"
    compilar 0.0.1 -platform windows/amd64 -nsis
    cp build/bin/*installer*.exe "$tmp/antigo-installer.exe"
    # instala a versão antiga em modo silencioso (com limite de tempo e diagnóstico se travar)
    reg query "HKLM\\SOFTWARE\\WOW6432Node\\Microsoft\\EdgeUpdate\\Clients\\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" //v pv || echo "WebView2 (máquina): chave não encontrada"
    instalador_win="$(cygpath -w "$tmp/antigo-installer.exe")"
    powershell.exe -NoProfile -Command "\$p = Start-Process -FilePath '$instalador_win' -ArgumentList '/S' -PassThru; if (-not \$p.WaitForExit(240000)) { Get-Process | Sort-Object StartTime -ErrorAction SilentlyContinue | Select-Object -Last 12 Name,Id,StartTime | Format-Table | Out-String | Write-Host; exit 1 }; Write-Host ('instalador terminou: ' + \$p.ExitCode)"
    exe="/c/Program Files/OficinaZPL/OficinaZPL/OficinaZPL.exe"
    test -f "$exe"
    ;;
  *) echo "cenário desconhecido: $cenario"; exit 2 ;;
esac

OZPL_ASSINATURA="$PRIV" go run ./tools/assinar manifesto 9.9.9 "$tmp"/srv/* > "$tmp/srv/atualizacao.json"
python3 -m http.server 8765 --bind 127.0.0.1 --directory "$tmp/srv" >/dev/null 2>&1 &
srv=$!
trap 'kill $srv 2>/dev/null || true' EXIT
for i in $(seq 1 60); do
  curl -sf -o /dev/null "http://127.0.0.1:8765/atualizacao.json" && break
  sleep 1
done

marca="$tmp/versao-depois.txt"
marca_nativa="$marca"
if command -v cygpath >/dev/null; then marca_nativa="$(cygpath -w "$marca")"; fi
"$exe" --autoteste-atualizacao "http://127.0.0.1:8765/atualizacao.json" "$marca_nativa"

for i in $(seq 1 120); do
  [ -s "$marca" ] && break
  sleep 1
done
v="$(cat "$marca" 2>/dev/null || true)"
echo "versão depois da atualização: ${v:-nenhuma}"
if [ "$v" != "9.9.9" ]; then
  echo "--- diagnóstico ---"
  if [ -n "${LOCALAPPDATA:-}" ]; then
    cache="$(cygpath -u "$LOCALAPPDATA")/OficinaZPL/atualizacao"
    ls -la "$cache" || true
    cat "$cache/atualizar.log" 2>/dev/null || echo "(sem atualizar.log)"
    if [ -f "$cache/atualizar.ps1" ] && [ ! -f "$cache/atualizar.log" ]; then
      echo "--- rodando o script auxiliar à mão para ver o erro ---"
      powershell.exe -NoProfile -ExecutionPolicy Bypass -File "$(cygpath -w "$cache/atualizar.ps1")" 2>&1 | head -20 || true
      cat "$cache/atualizar.log" 2>/dev/null || true
      sleep 15; cat "$marca" 2>/dev/null && echo " <- versão depois de rodar à mão"
    fi
  fi
  ls -la "$(dirname "$exe")" 2>/dev/null || true
  command -v tasklist >/dev/null && tasklist | grep -iE "oficina|installer|powershell" || true
  exit 1
fi
test -e "$exe"
if [ "$cenario" = mac ]; then
  codesign -v "$tmp/instalado/OficinaZPL.app"   # selo da assinatura intacto depois da troca
fi
echo "OK: $cenario atualizou de 0.0.1 para 9.9.9 sozinho"
