# OficinaZPL

**Ferramenta aberta, leve e offline para visualizar, organizar e imprimir etiquetas ZPL** em impressoras térmicas (Zebra, Elgin, Argox, Tomate, Bematech e outras compatíveis com ZPL). Roda em **Windows, macOS e Linux**.

Feita para a rotina de quem vende em marketplace e para o chão de fábrica: abre o arquivo de etiquetas do Mercado Livre, do ERP ou do sistema de etiquetas de produto, mostra cada etiqueta desenhada e imprime só o que você escolher.

**Página do projeto e downloads:** https://gabrielfelizardoo.github.io/OficinaZPL/

**Central de ajuda (passo a passo de cada tela):** https://github.com/gabrielfelizardoo/OficinaZPL/wiki

> 🇺🇸 [English version below](#english)

## O que ela faz

- **Visualizar** arquivos `.zpl`, `.txt`, `.prn` e `.zip` (abre o .zip sozinho). Cada etiqueta aparece desenhada, sem internet.
- **Escolher o que imprimir**: clique nas etiquetas, use Shift para selecionar um intervalo, ou digite `1-5, 8, 10-12`.
- **Separador entre produtos**: quando o produto muda, entra uma etiqueta em branco ou com o nome do próximo produto.
- **Rolos de 2 colunas**: detecta linhas com duas etiquetas lado a lado e mostra "74 etiquetas em 37 linhas".
- **Biblioteca de etiquetas**: salve etiquetas fixas (produtos, avisos como "FRÁGIL") com nome e tags, sem duplicidade, organizadas em pastas e subpastas (arraste a etiqueta até a pasta). Na hora de imprimir, escolha as quantidades e a OficinaZPL monta as linhas no formato do rolo.
- **Criador de etiquetas**: monte etiquetas do zero arrastando textos, códigos de barras, QR codes, linhas e caixas, com prévia exata e edição direto na etiqueta (dois cliques no texto, cantos para mudar o tamanho, zoom, encaixe). Avisa quando algo passa da borda ou atrapalha a leitura do código. Aceita **EAN-13, UPC-A, EAN-8, Code 128, Code 39, ITF (2 de 5), DataMatrix, PDF417 e QR code**, e confere o dígito verificador de EAN/UPC.
- **Variáveis**: `{{data}}`, `{{data+30}}` (validade), `{{dia}}`, `{{mes}}`, `{{ano}}`, `{{hora}}`, `{{seq}}` (número sequencial que continua de onde parou) e qualquer `{{nome}}` (como `{{lote}}`), pedido na hora de imprimir. Funcionam em textos, códigos de barras e QR codes.
- **Editar etiquetas salvas**: troque os textos com prévia ao vivo. Códigos de barras e QR codes ficam travados.
- **PDF → térmica**: abre PDFs de etiqueta (Shopee, Amazon, Magalu, Correios, Melhor Envio…), encontra sozinho as etiquetas da folha (1, 2, 4, 6… por página) e converte cada uma em 10 x 15 (ou outro tamanho) para a impressora térmica, com prévia dos recortes.
- **Planilha → etiquetas em lote**: abra um Excel (.xlsx) ou CSV, ligue as colunas às variáveis do Criador (SKU, nome, EAN, lote…) e use uma coluna de quantidade. Códigos EAN nunca viram notação científica.
- **Cópia de segurança**: a biblioteca e as preferências (rolos, calibração, impressoras) são copiadas sozinhas depois de cada mudança e antes de importar, restaurar ou apagar pasta, num pacote .zip. Dá para mandar a cópia do dia também para uma pasta do Google Drive, OneDrive ou um pen drive, e restaurar trazendo só o que falta ou voltando tudo para um momento.
- **Modo estação**: o operador bipa o código de barras ou SKU com o leitor USB e a etiqueta da biblioteca sai na hora, na quantidade escolhida. Tela cheia, bipe de confirmação e histórico das leituras.
- **Pasta monitorada**: arquivos salvos numa pasta pelo ERP ou por outro sistema são impressos sozinhos e movidos para "impressos" (ou "com-erro").
- **Imagem e logo no Criador**: PNG ou JPG convertidos em pontos para a térmica, com pontilhado opcional para fotos.
- **Impressoras de rede**: impressão direta por IP (porta 9100), sem driver.
- **Impressoras TSPL e EPL**: para térmicas que não falam ZPL, cada etiqueta é convertida em imagem e enviada na linguagem delas.
- **Servidor na rede local**: celulares, tablets e outros PCs abrem um endereço (ou leem o QR code) e imprimem etiquetas da biblioteca, com PIN criado pelo app.
- **Português, inglês e espanhol.**
- **Tamanhos e calibração**: cadastre os rolos que você usa (medidas de cada etiqueta, colunas e vãos) e acerte cada impressora uma vez, com etiqueta de teste em régua de 1 mm. O ajuste fica guardado por impressora e por rolo: trocar de impressora não desalinha as outras.
- **Exportar PDF** em três formatos: uma por página no tamanho da etiqueta, uma por página em tamanho personalizado, ou várias por folha A4 com linhas de corte.
- **Salvar ZPL** já ajustado, **histórico** com reimpressão, e as ferramentas **imprimir teste**, **avançar etiqueta** e **calibrar**.
- **Leve**: instalador de cerca de 10–15 MB. Usa o navegador embutido do sistema, não um navegador inteiro.
- **Privada**: nada sai do seu computador. Não há conta, servidor ou coleta de dados.
- **Livre**: código aberto sob a licença GPL v3.

## Instalação

Baixe a versão mais recente na página de [Releases](../../releases).

| Sistema | Arquivo | Observação |
|---|---|---|
| **Windows 10/11** | `OficinaZPL-windows-amd64-installer.exe` | O Windows pode mostrar "O Windows protegeu o computador" (o app não tem certificado pago). Clique em **Mais informações → Executar assim mesmo**. |
| **macOS 11+** | `OficinaZPL-macos-universal.zip` | Descompacte e arraste para Aplicativos. Na primeira vez: botão direito → **Abrir** → confirmar. |
| **Linux** (Ubuntu 22.04+, Debian 12+) | `OficinaZPL-linux-amd64.tar.gz` | Precisa de `libwebkit2gtk-4.1` e `libgtk-3` (já vêm na maioria das distribuições com interface gráfica). |

### Requisitos da impressora

A OficinaZPL envia o ZPL **direto para a impressora**, sem driver no meio (modo RAW). Por isso:

- **Windows**: a impressora precisa estar instalada. Qualquer driver serve, inclusive o "Genérico / Somente Texto", porque o ZPL passa direto.
- **macOS / Linux**: precisa de uma fila no CUPS. Pode ser a do driver do fabricante ou uma fila "Raw". Para criar uma fila crua no Linux:
  ```bash
  sudo lpadmin -p Etiquetas -E -v usb://SUA/IMPRESSORA -m raw
  ```
  Use `lpinfo -v` para descobrir o endereço `usb://` da impressora.

**Testado com:** Elgin L42DT (emulação ZPL) no macOS. Testou com outra impressora? [Conte por este formulário](../../issues/new?template=2-impressora-testada.yml) para entrar nesta lista.

## Como usar

1. Arraste os arquivos para a janela, ou clique em **Escolher arquivos…**.
2. Confira as etiquetas. A faixa colorida embaixo de cada uma muda quando muda o produto.
3. No painel da direita, escolha o **tamanho do rolo**. Arquivos que já trazem o tamanho funcionam no modo automático.
4. Selecione o que imprimir e clique em **Imprimir**, **Exportar PDF** ou **Salvar ZPL**.

**Biblioteca:** em um arquivo aberto, clique em **Salvar na biblioteca…**. Aparecem as etiquetas diferentes, já separadas das colunas. Marque as que quer guardar, dê nome e tags e salve. Se alguma já estiver salva, o app avisa com o nome usado. Para imprimir, vá na aba **Biblioteca**, adicione as etiquetas à fila com a quantidade e clique em **Imprimir**. Use **Exportar/Importar** para levar a biblioteca para outro computador.

**Criador:** na aba **Criador**, escolha o tamanho da etiqueta (e se o rolo tem 2 colunas), adicione elementos e arraste para posicionar. As setas movem 0,5 mm (Shift: 5 mm). Use os botões **+ data**, **+ validade**, **+ nº seq.** e **+ lote** para inserir variáveis. Salve na biblioteca para reutilizar. Na hora de imprimir, o app pede os valores (lote, número inicial…) e mostra a faixa que vai sair (ex.: "de 001 até 050").

**Configurações:** impressoras de rede, linguagem de cada impressora (ZPL, TSPL ou EPL), pasta monitorada, servidor na rede, integração com sites, idioma e tema (claro ou escuro) ficam na aba **Configurações**.

**Integração com sites:** um sistema web pode mandar etiquetas direto para a impressora do computador, pelo navegador, através de uma API local em `http://127.0.0.1:9180`. Cada site pede permissão uma vez. Como integrar, com exemplos e referência: [integração com sites](https://gabrielfelizardoo.github.io/OficinaZPL/integracao.html). O cliente pronto em JavaScript é o [`docs/oficinazpl.js`](docs/oficinazpl.js).

> A conversão para TSPL e EPL e o envio por IP ainda não foram testados em impressoras reais. Se a etiqueta sair "em negativo", marque **Inverter preto/branco** e conte numa issue qual é a impressora.

**Dicas:**
- Trocou o rolo? **Calibre**: pelo botão do app ou segurando FEED na impressora até a luz piscar.
- Saiu deslocado? Use o **ajuste de posição** e confira com **Imprimir teste**.

## Compilar a partir do código

Requisitos: [Go 1.23+](https://go.dev/dl/), [Node.js 20+](https://nodejs.org/) e o [Wails v2](https://wails.io/docs/gettingstarted/installation).

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails doctor          # confere se falta alguma dependência do sistema
wails dev             # abre em modo de desenvolvimento
wails build           # gera o app em build/bin
go test ./...         # testes
```

No Linux, instale antes `libgtk-3-dev` e `libwebkit2gtk-4.1-dev` e compile com `wails build -tags webkit2_41`.

### Estrutura

```
main.go, app.go           janela e ligação entre a interface e o resto
internal/zpl              separar etiquetas, grupos, colunas, separadores, ajustes
internal/render           desenhar etiquetas (usa o zebrash)
internal/pdf              exportar PDF
internal/printer          imprimir em modo RAW (CUPS no macOS/Linux, spooler no Windows)
internal/library          biblioteca de etiquetas
internal/store            preferências e histórico
internal/files            ler .zpl/.txt/.prn/.zip
internal/designer         criador de etiquetas: desenho → ZPL, códigos de barras e variáveis
internal/graphic          imagem → ZPL (^GFA comprimido), TSPL e EPL
internal/sheet            leitura de planilhas CSV e XLSX (sem dependências)
internal/watch            pasta monitorada
internal/server           servidor na rede local (página para celular, PIN)
internal/bridge           integração com sites: API em 127.0.0.1 com autorização por site
frontend/                 interface (HTML, CSS e JavaScript, sem framework)
exemplos/                 etiquetas fictícias para testar
```

## Contribuindo

Contribuições são bem-vindas: relatos de impressoras testadas, correções, traduções e novas funções. Leia o [CONTRIBUTING.md](CONTRIBUTING.md). **Nunca anexe etiquetas reais** com nome, endereço ou dados de clientes. Use os arquivos de `exemplos/` ou crie dados fictícios.

## Créditos

- Desenho das etiquetas: [zebrash](https://github.com/ingridhq/zebrash) (MIT)
- Leitura de PDF: [pdf.js](https://github.com/mozilla/pdf.js) (Apache 2.0)
- Janela multiplataforma: [Wails](https://wails.io) (MIT)

Avisos completos em [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md).

ZPL é uma marca da Zebra Technologies. A OficinaZPL é um projeto independente, sem ligação com a Zebra ou com qualquer fabricante de impressoras.

## Licença

Copyright (C) 2026 gabrielfelizardoo e contribuidores da OficinaZPL.

A OficinaZPL é software livre, distribuído sob a **[GNU GPL v3](LICENSE)**:

- ✅ Qualquer pessoa ou empresa pode **usar** livremente, inclusive no trabalho e na produção.
- ✅ Pode estudar, modificar e compartilhar.
- ⚠️ Quem **distribuir** uma versão modificada, ou um programa que **incorpore** o código da OficinaZPL, precisa publicar o código completo também sob a GPL v3. Não é permitido embutir a OficinaZPL em software fechado.

A exceção é o cliente de integração [`docs/oficinazpl.js`](docs/oficinazpl.js), que os sites copiam para imprimir pelo app: ele está sob a licença MIT (texto no próprio arquivo) e pode entrar em qualquer sistema, inclusive fechado.

Interessado em usar o código num produto comercial fechado? Abra uma [issue](../../issues) para conversar sobre licenciamento.

---

<a id="english"></a>
## English

**Project page and downloads:** https://gabrielfelizardoo.github.io/OficinaZPL/en/

**Help center (in Portuguese):** https://github.com/gabrielfelizardoo/OficinaZPL/wiki

**OficinaZPL** is a free, lightweight, offline desktop tool to **preview, organize and print ZPL labels** on thermal printers. It runs on Windows, macOS and Linux.

- Preview `.zpl`, `.txt`, `.prn` and `.zip` files, with each label rendered locally.
- Pick which labels to print (click, Shift-click, or ranges like `1-5, 8`).
- Insert separator labels between different products.
- Detects 2-column label rolls and splits rows into single labels.
- **Label designer**: build labels from scratch (text, EAN-13, UPC-A, EAN-8, Code 128, Code 39, ITF, DataMatrix, PDF417, QR, lines, boxes) with drag-and-drop, on-label editing and exact preview; GTIN check digits are validated, and it warns about anything cut off or likely to stop a code from scanning.
- **Variables**: `{{data}}` (date), `{{data+30}}`, `{{hora}}`, `{{seq}}` (auto-continuing serial number) and any `{{name}}` asked at print time, also inside barcodes and QR codes.
- **Label library**: save recurring labels (products, warnings) with name and tags, with duplicate detection, organized in folders and subfolders. Then print any quantity, and rows are rebuilt for your roll.
- **Sizes and calibration**: save the rolls you use (label size, columns and gaps) and align each printer once with a ruler test label. The offset is saved per printer and per roll, so switching printers never misaligns the others.
- Export PDF (one label per page, custom page size, or A4 sheets with cut lines), save adjusted ZPL, print history and reprint.
- PDF to thermal: opens marketplace PDF labels, auto-detects labels on each sheet and converts them to 4x6 (or any size).
- **Backups**: the library and preferences are copied automatically after each change and before risky actions, as a .zip package, optionally to a second folder (cloud drive or USB stick). Restore either only what is missing or everything back to a moment.
- Spreadsheet batch printing (XLSX/CSV), barcode-scanner station mode, watched folder, network printers by IP, TSPL/EPL printers, images/logos in the designer, LAN print server for phones and tablets (PIN required). UI in Portuguese, English and Spanish.
- Prints in RAW mode: CUPS on macOS/Linux, the Windows spooler on Windows. No driver conversion, so text and barcodes come out crisp.
- Private by design: no account, no server, no telemetry.

Download from [Releases](../../releases). Build with `wails build` (see above). Contributions are welcome. Please never attach real customer labels. The UI is currently in Brazilian Portuguese, and translations are welcome.

ZPL is a trademark of Zebra Technologies. OficinaZPL is an independent project, not affiliated with Zebra or any printer manufacturer.

Licensed under the **[GNU GPL v3](LICENSE)**: free to use (including commercially, in your own operation), study, modify and share. Anyone who distributes a modified version, or software that incorporates OficinaZPL code, must release the full source under GPL v3 too. Embedding it in closed-source software is not allowed. The exception is the integration client [`docs/oficinazpl.js`](docs/oficinazpl.js), which is MIT-licensed (text in the file) so any website, open or closed source, can copy it. For other licensing, open an issue.
