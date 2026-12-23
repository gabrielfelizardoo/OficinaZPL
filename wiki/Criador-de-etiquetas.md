# Criador de etiquetas

O Criador desenha uma etiqueta do zero, sem saber ZPL: textos, códigos de barras, QR codes, linhas, caixas e logos. A prévia mostra a etiqueta como ela vai sair na impressora.

![O Criador com uma etiqueta de produto: nome, preço, código de barras e validade](https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/criador.png)

## O tamanho da etiqueta

Na barra de cima:

- **Tamanho**: largura x altura da etiqueta, em milímetros (mínimo 10 x 5).
- **Colunas no rolo**: 1, 2 ou 3. Num rolo de 2 colunas, cada linha do rolo sai com a etiqueta repetida lado a lado.
- **Distância entre colunas**: a distância do começo de uma coluna até o começo da próxima. É a largura da etiqueta mais o espaço entre elas.

Use as medidas do rolo que está na impressora. Se não souber, veja [Tamanhos e calibração](Tamanhos-e-calibração).

## Colocar elementos

Na coluna da esquerda, em **Adicionar**, clique no que quer pôr na etiqueta. O elemento aparece no desenho e as opções dele aparecem à direita.

| Elemento | Opções |
|---|---|
| **Texto** | O texto (Enter quebra a linha), **Altura da letra** em mm, **Negrito**, **Largura do bloco** (0 = livre), **Linhas**, **Alinhamento** e **Rotação**. |
| **Código de barras** | **Tipo**, **Conteúdo**, **Altura**, **Largura da barra**, **Mostrar número embaixo** e **Rotação**. |
| **QR code** | **Conteúdo** (um link ou qualquer texto) e **Tamanho**, de 1 a 10. |
| **Linha** | **Comprimento**, **Espessura** e **Direção** (horizontal ou vertical). |
| **Caixa** | **Largura**, **Altura** e **Espessura** da borda. |
| **Imagem / logo** | **Escolher imagem…** (PNG ou JPG), **Largura**, **Altura** e **Pontilhar**. |

**Alinhamento de texto:** para centralizar um texto, dê a ele uma **Largura do bloco** (por exemplo, a largura da etiqueta) e escolha **Centro**. Sem bloco, o texto começa no ponto onde está.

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

- **Arraste** o elemento no desenho para mudar a posição, ou digite **X** e **Y** em mm.
- Ao arrastar, ele **encaixa** nas bordas e no centro da etiqueta. Segure **Alt** para soltar livre.
- **Setas do teclado** movem 0,5 mm. Com **Shift**, 5 mm. Com **Alt**, 0,1 mm.
- **Shift + clique** em outros elementos seleciona vários. A barra **Alinhar** passa a alinhar os selecionados entre si.
- Com um só selecionado, **Alinhar na etiqueta** encosta o elemento na borda ou no centro.
- **Duplicar** (ou Ctrl+D) faz uma cópia. **Apagar** (ou a tecla Delete) remove o elemento.
- **Esc** tira a seleção.

**Desfazer e refazer:** botões **Desfazer** e **Refazer**, ou **Ctrl+Z** e **Ctrl+Shift+Z** (no Mac, ⌘Z e ⌘⇧Z). O app guarda até 100 passos.

Sem nada selecionado, o painel da direita mostra a **lista de elementos** (clique num para selecioná-lo) e os **Valores de teste** das variáveis.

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
- "Código de barras 1 passa 12 mm da borda direita: vai sair cortado": o elemento sai cortado na borda. Mova-o para dentro da etiqueta se quiser o desenho inteiro.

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

## Várias etiquetas de uma planilha

Para imprimir uma etiqueta por produto de uma planilha (nome, SKU, EAN, preço…), clique em **Imprimir de planilha…**. Veja [Imprimir de planilha](Imprimir-de-planilha).
