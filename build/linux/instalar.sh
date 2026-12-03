#!/bin/sh
# Instala a OficinaZPL para o usuário atual (sem precisar de administrador).
set -e
cd "$(dirname "$0")"
mkdir -p "$HOME/.local/bin" "$HOME/.local/share/applications" "$HOME/.local/share/icons/hicolor/256x256/apps"
cp OficinaZPL "$HOME/.local/bin/OficinaZPL"
chmod +x "$HOME/.local/bin/OficinaZPL"
cp appicon.png "$HOME/.local/share/icons/hicolor/256x256/apps/oficinazpl.png"
sed "s#^Exec=OficinaZPL#Exec=$HOME/.local/bin/OficinaZPL#" oficinazpl.desktop > "$HOME/.local/share/applications/oficinazpl.desktop"
command -v update-desktop-database >/dev/null && update-desktop-database "$HOME/.local/share/applications" || true
echo "OficinaZPL instalada. Procure por 'OficinaZPL' no menu de aplicativos."
