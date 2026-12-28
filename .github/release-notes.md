## ⬇️ Baixe para o seu sistema

| Sistema | Arquivo | Como instalar |
|---|---|---|
| 🪟 **Windows** (recomendado) | [**Instalador para Windows (.exe)**](https://github.com/gabrielfelizardoo/OficinaZPL/releases/latest/download/OficinaZPL-windows-amd64-installer.exe) | Abra o arquivo e siga o instalador. Se aparecer a tela azul do SmartScreen, clique em **Mais informações → Executar assim mesmo**. |
| 🪟 **Windows** (portátil) | [Windows sem instalar (.zip)](https://github.com/gabrielfelizardoo/OficinaZPL/releases/latest/download/OficinaZPL-windows-amd64-portatil.zip) | Descompacte e abra o `OficinaZPL.exe`. Bom para pen drive ou PC sem permissão de instalar. |
| 🍎 **Mac** (Intel e Apple Silicon) | [**OficinaZPL para Mac (.zip)**](https://github.com/gabrielfelizardoo/OficinaZPL/releases/latest/download/OficinaZPL-macos-universal.zip) | Descompacte e arraste para **Aplicativos**. Na primeira vez, clique com o botão direito no app → **Abrir**. |
| 🐧 **Linux** (Ubuntu, Mint, Debian…) | [**OficinaZPL para Linux (.tar.gz)**](https://github.com/gabrielfelizardoo/OficinaZPL/releases/latest/download/OficinaZPL-linux-amd64.tar.gz) | Descompacte e rode `./instalar.sh` dentro da pasta. |

O aviso na primeira abertura acontece porque o app não tem assinatura paga da Apple/Microsoft. O código é aberto e está todo neste repositório.

<!-- A cada versão, troque daqui para baixo. O mesmo resumo vai em frontend/src/novidades.js. -->

## O que mudou na 0.2.14

### Numeração do arquivo em TSPL, EPL, pelo driver e no PDF

- Quando o arquivo pede para o número avançar a cada etiqueta (`^SN` ou `^SF`), agora sai 001, 002, 003. Antes, todas as etiquetas saíam com o primeiro número.
- Funciona com números e com letras (BL9999 → BM0000), também dentro de modelos gravados no arquivo.
- Se o arquivo pede várias etiquetas de cada número, sai 001, 001, 002, 002.
- Em impressoras ZPL nada muda: elas já faziam essa conta sozinhas.

### Atenção: o que passa a funcionar diferente

- **Zeros à esquerda:** se o arquivo não pede para manter os zeros, sai 1, 2, 3 em vez de 001, também na prévia. É como a Zebra imprime.
- **Contagem para baixo:** se for passar de zero, o app avisa e não imprime nada.
- **Quantidades muito grandes:** em TSPL e EPL cada número é uma imagem. Se forem números demais para um envio só, o app pede para dividir.

### Ainda não testado

A numeração em TSPL e EPL ainda não foi conferida em impressoras de verdade. Se algo sair errado, [abra uma issue](https://github.com/gabrielfelizardoo/OficinaZPL/issues) dizendo qual é a impressora.
