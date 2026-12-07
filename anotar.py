#!/usr/bin/env python3
"""Anota o total de downloads de cada arquivo das versões do OficinaZPL.

Roda uma vez por dia pela tarefa "Histórico de downloads" (GitHub Actions)
e grava duas planilhas nesta pasta:

  resumo.csv     uma linha por dia, com o total e quanto entrou desde a anterior
  downloads.csv  uma linha por dia para cada arquivo de cada versão

Se rodar mais de uma vez no mesmo dia, as linhas daquele dia são trocadas
pelas novas, sem duplicar.
"""
import csv
import datetime
import json
import os
import urllib.request
from pathlib import Path

REPO = os.environ.get("REPO", "gabrielfelizardoo/oficinazpl")
TOKEN = os.environ.get("GH_TOKEN", "")
PASTA = Path(__file__).resolve().parent

CAMPOS_RESUMO = ["data", "downloads_programa", "novos_desde_anterior", "windows",
                 "macos", "linux", "outros_arquivos", "verificacoes_de_atualizacao",
                 "versao_mais_recente"]
CAMPOS_DETALHE = ["data", "versao", "arquivo", "sistema", "downloads"]


def hoje_em_brasilia():
    try:
        from zoneinfo import ZoneInfo
        fuso = ZoneInfo("America/Sao_Paulo")
    except Exception:
        fuso = datetime.timezone(datetime.timedelta(hours=-3))
    return datetime.datetime.now(fuso).date().isoformat()


def buscar_versoes():
    url = f"https://api.github.com/repos/{REPO}/releases?per_page=100"
    versoes = []
    while url:
        pedido = urllib.request.Request(url, headers={
            "Accept": "application/vnd.github+json",
            "User-Agent": "historico-downloads",
        })
        if TOKEN:
            pedido.add_header("Authorization", f"Bearer {TOKEN}")
        with urllib.request.urlopen(pedido, timeout=30) as resposta:
            versoes += json.load(resposta)
            url = None
            for parte in resposta.headers.get("Link", "").split(","):
                if 'rel="next"' in parte:
                    url = parte[parte.find("<") + 1:parte.find(">")]
    return [v for v in versoes if not v.get("draft")]


def sistema_do_arquivo(nome):
    n = nome.lower()
    if n.endswith(".json"):
        return "atualizacao"
    if "windows" in n or n.endswith((".exe", ".msi")):
        return "windows"
    if "macos" in n or "darwin" in n or n.endswith((".dmg", ".pkg")):
        return "macos"
    if "linux" in n or n.endswith((".deb", ".rpm", ".appimage")):
        return "linux"
    return "outros"


def ler(arquivo):
    caminho = PASTA / arquivo
    if not caminho.exists():
        return []
    with caminho.open(newline="", encoding="utf-8") as f:
        return list(csv.DictReader(f))


def gravar(arquivo, campos, linhas):
    with (PASTA / arquivo).open("w", newline="", encoding="utf-8") as f:
        escritor = csv.DictWriter(f, fieldnames=campos)
        escritor.writeheader()
        escritor.writerows(linhas)


def main():
    hoje = hoje_em_brasilia()
    versoes = buscar_versoes()

    soma = {"windows": 0, "macos": 0, "linux": 0, "outros": 0, "atualizacao": 0}
    detalhe = []
    for versao in versoes:
        for arquivo in versao["assets"]:
            sistema = sistema_do_arquivo(arquivo["name"])
            soma[sistema] += arquivo["download_count"]
            detalhe.append({"data": hoje, "versao": versao["tag_name"],
                            "arquivo": arquivo["name"], "sistema": sistema,
                            "downloads": arquivo["download_count"]})

    programa = soma["windows"] + soma["macos"] + soma["linux"]
    resumo_antigo = [linha for linha in ler("resumo.csv") if linha["data"] != hoje]
    anterior = int(resumo_antigo[-1]["downloads_programa"]) if resumo_antigo else None
    mais_recente = max(versoes, key=lambda v: v["published_at"])["tag_name"] if versoes else ""

    resumo_hoje = {
        "data": hoje,
        "downloads_programa": programa,
        "novos_desde_anterior": "" if anterior is None else programa - anterior,
        "windows": soma["windows"],
        "macos": soma["macos"],
        "linux": soma["linux"],
        "outros_arquivos": soma["outros"],
        "verificacoes_de_atualizacao": soma["atualizacao"],
        "versao_mais_recente": mais_recente,
    }
    gravar("resumo.csv", CAMPOS_RESUMO, resumo_antigo + [resumo_hoje])

    detalhe_antigo = [linha for linha in ler("downloads.csv") if linha["data"] != hoje]
    gravar("downloads.csv", CAMPOS_DETALHE, detalhe_antigo + detalhe)

    print(f"{hoje}: {programa} downloads do programa "
          f"(Windows {soma['windows']}, macOS {soma['macos']}, Linux {soma['linux']}), "
          f"{len(versoes)} versões.")


if __name__ == "__main__":
    main()
