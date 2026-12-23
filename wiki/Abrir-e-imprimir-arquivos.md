# Abrir e imprimir arquivos

A aba **Arquivos** é onde você abre o arquivo de etiquetas, confere cada uma e imprime só o que quiser.

![A aba Arquivos com um arquivo de 2 colunas aberto e o separador ligado](https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/arquivos.png)

## Abrir

- **Arraste** os arquivos para a janela, ou
- clique em **Escolher arquivos…** (com arquivos já abertos, o botão vira **+ Abrir mais arquivos**).

| Tipo de arquivo | De onde costuma vir |
|---|---|
| `.zpl`, `.txt`, `.prn` | Mercado Livre, ERPs, sistemas de etiqueta de produto |
| `.zip` | Mercado Livre e outros: o app abre sozinho os arquivos de etiqueta de dentro |
| `.pdf` | Shopee, Amazon, Magalu, Correios, Melhor Envio… Veja [PDF para etiqueta térmica](PDF-para-etiqueta-térmica) |

Dá para abrir vários arquivos de uma vez. Cada um aparece em um bloco, com o nome e um resumo, por exemplo:

> **produtos-2-colunas-40x25.zpl** · 14 etiquetas em 7 linhas · 2 diferente(s) · 2 colunas

Nada vai para a internet: as etiquetas são desenhadas no próprio computador.

### O que o resumo quer dizer

- **14 etiquetas em 7 linhas · 2 colunas:** o rolo tem duas etiquetas lado a lado. O app percebeu isso e conta cada linha do rolo como uma impressão.
- **2 diferente(s):** quantos produtos diferentes há no arquivo.
- **1 separador(es):** o arquivo já veio com etiquetas separadoras. Veja [Separador entre produtos](Separador-entre-produtos).
- **sem tamanho no arquivo** (em amarelo): o arquivo não diz o tamanho da etiqueta. Escolha o rolo em **Tamanho / rolo**, no painel da direita. Sem isso, a impressora usa o último tamanho que guardou. Em TSPL e EPL o app não imprime sem o rolo: escolha antes.

### A faixa colorida

Embaixo de cada etiqueta há uma faixa colorida. **A cor muda quando muda o produto.** Etiquetas iguais em sequência têm a mesma cor, o que ajuda a conferir as pilhas.

Dê **dois cliques** numa etiqueta para vê-la grande.

## Escolher o que imprimir

Quando o arquivo abre, todas as etiquetas já vêm marcadas (✓). Para mudar:

| Para… | Faça |
|---|---|
| Marcar ou desmarcar uma | Clique nela (ou use Tab até ela e aperte Espaço) |
| Marcar um intervalo | Clique na primeira e, segurando **Shift**, clique na última |
| Marcar todas ou nenhuma | **Todas** ou **Nenhuma**, na barra de cima |
| Marcar pelos números | Digite na caixa, por exemplo `1-5, 8, 10-12`, e clique em **Aplicar** |

Os números contam todas as etiquetas abertas, na ordem da tela, mesmo com vários arquivos.

Para fechar um arquivo, clique no **✕** do bloco dele. **Fechar todos** fecha tudo.

## Imprimir

A barra de baixo mostra quantas estão marcadas e quantos separadores vão entrar.

1. Confira a impressora no alto da tela e o rolo em **Tamanho / rolo**.
2. Se quiser, mude **Cópias** (de 1 a 999). Cada etiqueta marcada sai esse número de vezes.
3. Clique em **Imprimir**. O botão diz quanto vai sair, por exemplo "Imprimir 8 linhas" num rolo de 2 colunas. Ao lado aparece para onde vai: impressora e rolo.

O app pede confirmação quando são mais de 50 etiquetas, quando a mesma impressão acabou de sair ou quando algo não bate, como uma etiqueta de tamanho diferente do rolo escolhido. A janela mostra a impressora, o rolo e a quantidade.

Cada impressão fica no [Histórico](Histórico-e-reimpressão), com o botão para reimprimir.

### Outras saídas

- **Exportar PDF:** gera um PDF das etiquetas marcadas. Veja [Exportar PDF e salvar ZPL](Exportar-PDF-e-salvar-ZPL).
- **Salvar ZPL:** salva as etiquetas marcadas, já ajustadas, num arquivo `.zpl` para usar em outro programa.

## Guardar na Biblioteca

Etiquetas que você imprime sempre (produtos, avisos) podem ir para a [Biblioteca](Biblioteca): clique em **Salvar na biblioteca…** no bloco do arquivo.

## Abrir com dois cliques

No Windows e no Mac, os arquivos `.zpl` podem abrir direto na OficinaZPL com dois cliques. Se o sistema perguntar com qual programa abrir, escolha a OficinaZPL.

## Veja também

- [Separador entre produtos](Separador-entre-produtos)
- [Tamanhos e calibração](Tamanhos-e-calibração)
- [Problemas comuns](Problemas-comuns)
