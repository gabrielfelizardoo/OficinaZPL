## ⬇️ Baixe para o seu sistema

| Sistema | Arquivo | Como instalar |
|---|---|---|
| 🪟 **Windows** (recomendado) | [**Instalador para Windows (.exe)**](https://github.com/gabrielfelizardoo/OficinaZPL/releases/latest/download/OficinaZPL-windows-amd64-installer.exe) | Abra o arquivo e siga o instalador. Se aparecer a tela azul do SmartScreen, clique em **Mais informações → Executar assim mesmo**. |
| 🪟 **Windows** (portátil) | [Windows sem instalar (.zip)](https://github.com/gabrielfelizardoo/OficinaZPL/releases/latest/download/OficinaZPL-windows-amd64-portatil.zip) | Descompacte e abra o `OficinaZPL.exe`. Bom para pen drive ou PC sem permissão de instalar. |
| 🍎 **Mac** (Intel e Apple Silicon) | [**OficinaZPL para Mac (.zip)**](https://github.com/gabrielfelizardoo/OficinaZPL/releases/latest/download/OficinaZPL-macos-universal.zip) | Descompacte e arraste para **Aplicativos**. Na primeira vez, clique com o botão direito no app → **Abrir**. |
| 🐧 **Linux** (Ubuntu, Mint, Debian…) | [**OficinaZPL para Linux (.tar.gz)**](https://github.com/gabrielfelizardoo/OficinaZPL/releases/latest/download/OficinaZPL-linux-amd64.tar.gz) | Descompacte e rode `./instalar.sh` dentro da pasta. |

O aviso na primeira abertura acontece porque o app não tem assinatura paga da Apple/Microsoft. O código é aberto e está todo neste repositório.

<!-- A cada versão, troque daqui para baixo. O mesmo resumo vai em frontend/src/novidades.js. -->

## O que mudou na 0.2.13

### Criador de etiquetas novo

- Edite direto na etiqueta: dois cliques no texto, cantos para mudar o tamanho, zoom e encaixe entre os elementos.
- Copiar, colar, duplicar, travar, mudar a ordem e mover vários elementos juntos.
- A moldura não atrapalha mais o clique no que está dentro dela.
- **Diminuir a letra até caber**, para nomes de tamanhos diferentes. O texto centralizado continua no centro com qualquer nome.
- Avisos quando algo passa da borda, cobre o código de barras ou fica perto demais dele.
- A etiqueta que você estava montando volta sozinha ao abrir o app.

### Impressão

- Etiquetas salvas na Biblioteca guardam o tamanho das letras, as imagens e os modelos do arquivo. Antes, algumas saíam diferentes ou em branco.
- Em impressoras TSPL, EPL e pelo driver, as cópias pedidas no arquivo saem. EAN-8, UPC-A, UPC-E, Code 93 e Codabar passaram a ser desenhados.
- A numeração não repete números.
- Um ajuste mudado logo antes de imprimir passa a valer.

### Celular, pasta monitorada e mensagens

- A página do celular aparece em português, inglês ou espanhol, com os botões Sair e Atualizar.
- Com VPN ligada, o QR code do servidor aponta para a rede certa.
- A pasta monitorada espera o arquivo terminar de ser gravado.
- Mensagens de erro mais claras, e mais textos traduzidos.

### Atenção: o que passa a funcionar diferente

- **Planilha:** linhas escondidas ou filtradas não são impressas. Quantidade como "dez" ou "2,5" interrompe a impressão e mostra a linha.
- **Pasta monitorada:** se um .zip tiver uma etiqueta com defeito, nada dele é impresso, e o arquivo vai para a subpasta `com-erro`.
- **TSPL e EPL:** se o arquivo não diz o tamanho da etiqueta, é preciso escolher o rolo no painel.
- **Códigos que o app não sabe desenhar** (como Code 11 e GS1 DataBar): fora das impressoras ZPL, o app avisa e não imprime a etiqueta.
- **Numeração:** só avança. Para voltar, use **Recomeçar do 1**.

### Ainda não testado

A impressão em TSPL e EPL e o texto girado com largura fixa ainda não foram conferidos em impressoras de verdade. Se algo sair errado, [abra uma issue](https://github.com/gabrielfelizardoo/OficinaZPL/issues) dizendo qual é a impressora.
