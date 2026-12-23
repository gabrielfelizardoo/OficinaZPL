# Biblioteca

A Biblioteca guarda as etiquetas que você imprime sempre: produtos, avisos como "FRÁGIL", etiquetas de caixa. Depois é só escolher a quantidade e imprimir, sem procurar o arquivo de novo.

![A Biblioteca com pastas à esquerda, etiquetas no meio e a fila para imprimir à direita](https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/biblioteca.png)

## Guardar etiquetas de um arquivo

1. Abra o arquivo na aba **Arquivos**.
2. No bloco do arquivo, clique em **Salvar na biblioteca…**.
3. A janela mostra **só as etiquetas diferentes**, já separadas das colunas do rolo. Se você tinha marcado só algumas etiquetas, aparecem só as diferentes entre as marcadas.
4. Para cada uma, confira o **nome** e, se quiser, escreva **tags** separadas por vírgula (por exemplo `produto, cozinha`). O campo **Tags para todas** coloca as mesmas tags em todas.
5. Desmarque as que não quer guardar e clique em **Salvar marcadas**.

![A janela Salvar na biblioteca com duas etiquetas diferentes](https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/salvar-na-biblioteca.png)

**Sem duplicidade:** se uma etiqueta já está na Biblioteca, ela aparece apagada, com o aviso "Já está salva como …".

**Colunas:** num rolo de 2 colunas, o app guarda **uma etiqueta só**, e não a linha inteira. Na hora de imprimir, ele monta as linhas de novo no formato do rolo. Se não der para separar as colunas, ele avisa e guarda a linha inteira.

**Modelos e imagens:** uma etiqueta que usa um modelo gravado no arquivo (`^XF`) ou uma imagem ampliada (`^XG` com fator) é guardada com o modelo e a imagem dentro dela, e sai igual. Se ela depende de um modelo ou de uma imagem que está gravada **na impressora** (e não no arquivo), a janela avisa: essa etiqueta só sai certa numa impressora que já tenha o desenho, e a prévia não mostra.

Etiquetas criadas no [Criador](Criador-de-etiquetas) vão para a Biblioteca pelo botão **Salvar na biblioteca…** do próprio Criador.

## Achar uma etiqueta

- **Buscar por nome, tag ou pasta:** a caixa no alto procura enquanto você digita. Não faz diferença entre maiúsculas e minúsculas nem acentos ("motos" acha "Motos").
- **Tags:** clique numa tag, logo abaixo da busca, para ver só as etiquetas dela. **Todas** mostra tudo.
- **Pastas:** veja abaixo.

Cada etiqueta mostra selos com a pasta, as tags e o tamanho. O selo **criador** indica que ela foi feita no Criador, e o selo **variáveis** indica que ela pede valores na hora de imprimir (lote, numeração…).

## Pastas

A coluna **Pastas**, à esquerda, organiza a Biblioteca em pastas e subpastas.

- **+ Nova pasta** cria uma pasta dentro da pasta aberta.
- **Arraste uma etiqueta até uma pasta** para guardá-la ali. Também dá para escolher a pasta na janela de editar (lápis).
- **Todas as etiquetas** mostra tudo. **Sem pasta** mostra as que não estão em nenhuma.
- Ao lado do nome da pasta ficam os botões **Nova subpasta**, **Renomear pasta** (lápis) e **Apagar pasta** (lixeira). **Apagar uma pasta não apaga as etiquetas:** elas vão para a pasta de cima. Antes de apagar, o app faz uma [cópia de segurança](Cópia-de-segurança).

## Imprimir em quantidade (a fila)

1. Em cada etiqueta, digite a **quantidade** e clique em **Adicionar**. Ela entra na **Fila para imprimir**, à direita. Adicionar de novo soma na quantidade.
2. Na fila, dá para mudar a quantidade ou tirar uma etiqueta (✕).
3. Confira a prévia "Como sai na impressora": ela mostra a primeira linha do rolo, com o ajuste de posição. O contorno laranja marca as etiquetas do rolo.
4. Clique em **Imprimir**. O botão mostra o total, e ao lado aparece a impressora e o rolo.

O app monta as linhas no formato do rolo escolhido em **Tamanho / rolo**. Por exemplo, 6 canecas azuis e 4 verdes num rolo de 2 colunas saem em "10 etiquetas em 6 linhas do rolo", porque cada produto começa numa linha nova. Com o [separador](Separador-entre-produtos) ligado, ele entra entre os produtos.

Se alguma etiqueta da fila tem [variáveis](Variáveis), o app pede os valores antes de imprimir (lote, número inicial da sequência…). Para começar a numeração de novo do 1, clique em **Recomeçar do 1**, ao lado de "Última impressa".

Depois de imprimir, a fila continua lá, com o aviso "Esta fila foi impressa às …". Clique em **Limpar fila** para começar outra.

**PDF** e **Salvar ZPL**, embaixo da fila, geram o arquivo em vez de imprimir.

## Editar uma etiqueta

Clique no **lápis** da etiqueta.

**Etiqueta vinda de arquivo:** dá para mudar o nome, as tags, a pasta e **os textos**, com prévia ao vivo. Códigos de barras, QR codes, posições e imagens ficam travados, para não estragar o que o sistema gerou.

![A janela Editar etiqueta com os textos editáveis e o código de barras travado](https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/editar-etiqueta.png)

- **Enter** quebra a linha num texto.
- Num rolo de 2 colunas, a opção **Mudar as 2 colunas juntas** já vem marcada. Desmarque para escrever um texto diferente em cada coluna.
- **Salvar alterações** muda a etiqueta. **Salvar como nova** mantém a original e cria outra, com "(variação)" no nome se você não trocar o nome.

**Etiqueta feita no Criador:** a janela muda nome, tags e pasta. Para mudar textos, códigos ou posições, clique em **Abrir no Criador**.

## Excluir

Clique na **lixeira** da etiqueta e confirme. Não dá para desfazer pela Biblioteca. Se a etiqueta já existia numa [cópia de segurança](Cópia-de-segurança), dá para trazê-la de volta com **Restaurar… → Trazer só o que falta**.

## Levar a Biblioteca para outro computador

- **Exportar…** salva a Biblioteca inteira num arquivo.
- No outro computador, **Importar…** traz as etiquetas desse arquivo. As que já existem não são duplicadas: o app avisa quais já existiam.

Outra forma é restaurar uma [cópia de segurança](Cópia-de-segurança#restaurar-de-outro-lugar), que também traz rolos, calibração e impressoras.

## Bibliotecas grandes

A Biblioteca aguenta milhares de etiquetas: ela mostra 120 por vez e carrega mais quando você rola a tela (ou clique em **Mostrar mais**).
