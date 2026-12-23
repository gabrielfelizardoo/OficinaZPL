# Separador entre produtos

Quando o arquivo tem vários produtos em sequência (por exemplo, 30 etiquetas da caneca azul e depois 20 da verde), fica difícil achar onde termina um e começa o outro na bancada. O separador resolve: **quando o produto muda, entra uma etiqueta separadora**.

## Ligar

No painel da direita, em **Separador entre produtos**, escolha:

| Opção | O que sai entre um produto e outro |
|---|---|
| **Nenhum** | Nada. As etiquetas saem como vieram. |
| **Etiqueta em branco** | Uma etiqueta sem nada impresso. |
| **Etiqueta com o nome do próximo** | Uma etiqueta escrita ">>> PROXIMO <<<", com o SKU (ou o nome) do próximo produto e quantas etiquetas ele tem. |

A escolha fica guardada e vale para as próximas impressões. A barra de baixo mostra quantos separadores vão entrar, por exemplo "8 selecionadas · 1 separador entre produtos".

## Como o app sabe que o produto mudou

O app compara cada etiqueta com a anterior. **Etiquetas iguais em sequência são o mesmo produto.** Quando aparece uma diferente, começa outro produto. A faixa colorida embaixo de cada etiqueta, na aba Arquivos, muda de cor nesse ponto.

## Regras

- **Etiqueta de envio (10 x 15) nunca recebe separador.** Cada etiqueta de envio é um pacote diferente, e o separador só gastaria papel.
- **Os separadores que já vieram no arquivo são trocados** pelos do app, para não sair separador em dobro. Com "Nenhum", eles ficam como vieram.
- **Rolo de 2 ou mais colunas:** cada produto começa numa linha nova do rolo, e o separador ocupa a linha inteira.

O separador também funciona na fila da [Biblioteca](Biblioteca) e ao reimprimir pelo [Histórico](Histórico-e-reimpressão), onde dá para trocar a opção só para aquela reimpressão. Se o trabalho não tinha separador, as etiquetas que só diferem em números (como "Caixa 1" e "Caixa 2") contam como um produto só.
