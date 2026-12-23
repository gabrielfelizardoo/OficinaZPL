# Criador de etiquetas

O Criador desenha uma etiqueta do zero, sem saber ZPL: textos, códigos de barras, QR codes, linhas, caixas e logos. A prévia mostra a etiqueta como ela vai sair na impressora.

![O Criador com uma etiqueta de produto: nome, preço, código de barras e validade](https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/criador.png)

## O tamanho da etiqueta

Sem nada selecionado, a coluna da direita mostra **Etiqueta**:

- **Rolo ou tamanho**: escolha um rolo cadastrado em [Tamanhos e calibração](Tamanhos-e-calibração), e largura, altura, colunas e distância são preenchidas. Se as medidas digitadas baterem com um rolo, o nome dele aparece embaixo. Em **Outro tamanho**, você digita as medidas.
- **Largura** x **Altura**, em milímetros (mínimo 10 x 5).
- **Colunas**: 1, 2 ou 3. Num rolo de 2 colunas, cada linha do rolo sai com a etiqueta repetida lado a lado.
- **Distância entre colunas**: a distância do começo de uma coluna até o começo da próxima. É a largura da etiqueta mais o espaço entre elas.

Uma etiqueta nova começa com o rolo que está escolhido no painel de impressão, se houver. Use as medidas do rolo que está na impressora. Se não souber, veja [Tamanhos e calibração](Tamanhos-e-calibração).

A área de desenho mostra a etiqueta em tamanho ajustado à janela. Os botões **−**, a porcentagem e **+** mudam o zoom; **Ajustar** volta a usar toda a área livre. Com **Ctrl** (ou ⌘) e a roda do mouse, o zoom segue o cursor. **100%** é o tamanho real na tela.

## Colocar elementos

Na coluna da esquerda, em **Adicionar**, clique no que quer pôr na etiqueta. O elemento aparece no desenho e as opções dele aparecem à direita. Um texto novo já abre para digitar, em cima da própria etiqueta.

| Elemento | Opções |
|---|---|
| **Texto** | O texto (Enter quebra a linha), **Tamanho da letra** em mm (botões − e +, de 0,5 em 0,5), **Negrito**, alinhamento (esquerda, centro, direita), **Largura do texto** (Automática ou Fixa) e **Rotação**. |
| **Código de barras** | **Tipo**, **Conteúdo**, **Altura**, **Largura da barra** (2 é o comum; aumente se o leitor não lê), **Mostrar número embaixo** e **Rotação**. |
| **QR code** | **Conteúdo** (um link ou qualquer texto) e **Tamanho**, de 1 a 10. |
| **Linha** | **Comprimento**, **Espessura** e **Direção** (horizontal ou vertical). |
| **Caixa** | **Largura**, **Altura** e **Espessura** da borda. |
| **Imagem / logo** | **Escolher imagem…** (PNG ou JPG), **Largura**, **Altura** e **Pontilhar**. |

**Largura do texto:** em **Automática**, o texto tem o tamanho que precisa. Em **Fixa**, você escolhe a largura em mm e o texto quebra de linha sozinho. Com a largura fixa, aparece **Máximo de linhas**; **Sem limite** deixa o texto quebrar quantas linhas precisar.

**Alinhamento de texto:** os três botões (esquerda, centro e direita) alinham o texto sem mudar onde ele está na etiqueta. Num texto de largura automática, o centro cria um bloco em volta do texto, e o botão **Centralizar na horizontal**, em **Posição e tamanho**, centraliza na etiqueta inteira: o texto continua no centro mesmo quando `{{nome}}` muda de tamanho.

**Nomes de tamanhos diferentes:** marque **Diminuir a letra até caber**. Cada linha fica inteira, e a letra só diminui quando o texto é comprido demais para a largura. Serve bem para a impressão de planilha. Sem essa opção, na largura fixa o texto quebra de linha e pode descer por cima do que está embaixo.

**Imagens:** a imagem é ajustada à área escolhida, sem distorcer. Para logos de uma cor só, deixe **Pontilhar** desligado. Para fotos e degradês, ligue: os tons de cinza viram pontinhos.

### Tipos de código de barras

| Tipo | Para quê |
|---|---|
| **EAN-13** | Código de produto (GTIN), o mais comum no varejo. |
| **UPC-A** | Produto importado dos Estados Unidos. |
| **EAN-8** | Produto pequeno. Aparece na prévia e sai normal na impressora. |
| **Code 128** | SKU, lote, códigos internos e logística. Aceita letras e números. |
| **Code 39** | Indústria. Só letras sem acento, números e `- . $ / + %`. |
| **ITF / 2 de 5** | Caixas de embarque (ITF-14). Só números. |
| **DataMatrix** | Peças pequenas. |
| **PDF417** | Documentos. |

No **EAN-13**, **UPC-A** e **EAN-8**, você pode digitar o número com ou sem o último dígito (o verificador). Sem ele, o app calcula. Com ele, o app confere e avisa se estiver errado.

## Mexer nos elementos

- **Clique** num elemento para selecioná-lo. **Shift + clique** soma ou tira outro da seleção. **Arrastar no vazio** desenha um retângulo que seleciona tudo o que estiver dentro (moldura e imagem precisam estar inteiras). **Clique no vazio** tira a seleção.
- **Arraste** o elemento para mudar a posição, ou digite **X** e **Y** em mm. Ao arrastar, ele **encaixa** nas bordas, no centro da etiqueta e nos outros elementos; as linhas-guia mostram onde. Segure **Alt** para soltar o encaixe.
- Com um só elemento selecionado, aparecem **alças** nas bordas e nos cantos para mudar o tamanho. A medida aparece enquanto você arrasta. Texto e código de barras mudam de tamanho de forma proporcional; a linha muda só o comprimento; a imagem mantém a proporção pelos cantos.
- **Setas do teclado** movem 0,5 mm. Com **Shift**, 5 mm. Com **Alt**, 0,1 mm.
- Com vários selecionados, **Alinhar** alinha entre eles, e **Distribuir** (com três ou mais) deixa os espaços iguais.
- Com um só selecionado, **Alinhar na etiqueta** encosta o elemento na borda ou no centro.
- **Duplicar** (ou Ctrl/⌘+D) faz uma cópia. **Copiar**, **Recortar** e **Colar** (Ctrl/⌘+C, X e V) também funcionam entre etiquetas: cada colagem desloca a cópia 2 mm.
- **Apagar** (ou a tecla Delete) remove os selecionados.
- **Travar**: um elemento travado não se move, não se apaga e não é pego com o mouse. Trave e destrave pela lista da esquerda (o cadeado de cada linha) ou pelo botão do painel.
- **Para frente** e **para trás** mudam a ordem de desenho: o de cima é o que aparece por cima dos outros. Use os botões embaixo da lista ou os colchetes **[** e **]**.
- **Duplo clique** num texto abre a edição em cima da etiqueta. Digite à vontade; **Ctrl/⌘+Enter** confirma e **Esc** cancela. Texto que ficar vazio é apagado. Duplo clique num código de barras ou QR code leva o cursor ao campo de conteúdo; num logo, abre a escolha de arquivo.
- **Esc** tira a seleção. **Tab** na área de desenho passa de um elemento para o próximo.

**Desfazer e refazer:** botões **Desfazer** e **Refazer**, ou **Ctrl+Z** e **Ctrl+Shift+Z** (no Mac, ⌘Z e ⌘⇧Z). Mudanças feitas em menos de meio segundo formam um passo só. O app guarda até 100 passos.

**Atalhos:** o botão **?** na barra de cima mostra a lista completa.

Sem nada selecionado, a coluna da direita mostra **Etiqueta** e os **Valores de teste** das variáveis. A coluna da esquerda sempre mostra a **lista de elementos**, do de cima para o de baixo: clique num nome para selecioná-lo.

## Variáveis: data, lote, numeração

Textos e códigos podem ter partes que mudam a cada impressão, escritas entre chaves duplas:

- `{{data}}` vira a data de hoje, e `{{data+30}}` vira a data daqui a 30 dias (validade);
- `{{seq}}` numera as etiquetas: 1, 2, 3…;
- `{{lote}}`, ou qualquer nome que você inventar, é perguntado na hora de imprimir.

Os botões **+ data**, **+ validade**, **+ hora**, **+ nº seq.** e **+ lote**, embaixo do campo de texto, inserem a variável onde está o cursor. A lista completa está em [Variáveis](Variáveis).

Em **Valores de teste** você digita valores só para ver a prévia. Sem valor de teste, a prévia mostra o nome da variável em maiúsculas (por exemplo, LOTE). Na hora de imprimir, o app pergunta de novo, já preenchido com o que você testou.

## Avisos

Se algo não vai sair certo, um aviso aparece embaixo do desenho. Por exemplo:

- "dígito verificador errado (o certo é 7)": o número do EAN não confere;
- "EAN-13 aceita só números";
- "Code 128 não aceita acentos";
- "o QR code está vazio".

O aviso diz qual elemento tem o problema. Corrija antes de imprimir.

Alguns avisos só avisam, e a etiqueta sai mesmo assim. Por exemplo:

- "tem 12 números: parece um EAN-13 que perdeu o zero da frente": o código tem 12 números e forma um UPC-A válido;
- "{{descrição}} não é uma variável": use só letras sem acento, números e `_` (o aviso sugere o nome certo);
- "Código de barras 1 passa 12 mm da borda direita: vai sair cortado": o elemento sai cortado na borda. Mova-o para dentro da etiqueta se quiser o desenho inteiro. Vale para as quatro bordas (esquerda, direita, de cima e de baixo), a partir de 0,3 mm.
- "Código de barras 1: o primeiro número do código passa 1,5 mm da borda esquerda: vai sair cortado; mova o código para a direita": EAN-13 e UPC-A com números embaixo, encostados na borda esquerda. O primeiro número fica à esquerda das barras e some; afaste o código da borda.
- "Código de barras 2: Texto 1 está em cima do código", "falta espaço em branco" ou "está muito perto da borda": o leitor precisa de uma margem branca dos lados do código. Afaste o que está perto;
- "barra muito fina" e "QR code pequeno": o código sai, mas pode não ser lido. Aumente a **Largura da barra** (2 ou mais) ou o **Tamanho** do QR code (3 ou mais).

## Imprimir e salvar

Na barra de baixo:

- **Quantidade**: quantas etiquetas imprimir.
- **Imprimir**: manda para a impressora e o rolo escolhidos no painel da direita, que aparecem ao lado do botão.
- **PDF** e **Salvar ZPL**: geram o arquivo em vez de imprimir. Veja [Exportar PDF e salvar ZPL](Exportar-PDF-e-salvar-ZPL).
- **Salvar na biblioteca…**: guarda a etiqueta na [Biblioteca](Biblioteca), com nome e tags.

Se a etiqueta tem variáveis, uma janela pede os valores antes de imprimir: lote, número inicial da sequência, dígitos e assim por diante.

## Guardar e abrir de novo

- **Salvar na biblioteca…** numa etiqueta nova cria uma etiqueta na Biblioteca.
- Para mudar uma etiqueta que já existe, abra pela Biblioteca (lápis → **Abrir no Criador**). Ao salvar, escolha **Atualizar etiqueta** ou **Salvar como nova**.
- Enquanto você edita uma etiqueta da Biblioteca, o nome dela aparece no alto. **Fechar** volta para a Biblioteca.
- **Nova etiqueta** começa do zero. Se houver mudanças não salvas, o app pergunta antes.
- O Criador guarda um **rascunho** da etiqueta que está aberta, cerca de 0,4 s depois da última mudança. Se você fechar o app, ao abrir de novo a etiqueta volta, com a mensagem "Sua última etiqueta continua aqui." Salvar na biblioteca, Nova etiqueta e Fechar apagam o rascunho.

## Várias etiquetas de uma planilha

Para imprimir uma etiqueta por produto de uma planilha (nome, SKU, EAN, preço…), clique em **Imprimir de planilha…**. Veja [Imprimir de planilha](Imprimir-de-planilha).
