# Imprimir de planilha

Tem uma lista de produtos numa planilha, com nome, SKU, código de barras e preço? Desenhe **uma** etiqueta no [Criador](Criador-de-etiquetas) e o app imprime uma para cada linha da planilha, cada uma com os dados da sua linha.

## 1. Prepare a etiqueta

No Criador, escreva [variáveis](Variáveis) onde os dados da planilha devem entrar. Por exemplo:

- um texto `{{nome}}`;
- um texto `R$ {{preco}}`;
- um código de barras EAN-13 com o conteúdo `{{ean}}`;
- um texto `SKU: {{sku}}`.

Se os nomes das variáveis forem iguais aos títulos das colunas da planilha, o app liga tudo sozinho. Maiúsculas, acentos e espaços não atrapalham: `{{preco}}` acha a coluna "Preço".

## 2. Prepare a planilha

- A **primeira linha** com conteúdo é o título das colunas. Os dados começam na linha de baixo.
- Uma linha por produto.
- Se quiser várias etiquetas do mesmo produto, crie uma coluna de **quantidade**. O app reconhece sozinho colunas chamadas "Qtd", "Qtde", "Quant", "Quantidade" ou "Qty".

| Nome | SKU | EAN | Preço | Qtd |
|---|---|---|---|---|
| Caneca azul | CAN-AZ | 7890000000017 | 39,90 | 6 |
| Caneca verde | CAN-VD | 7890000000024 | 39,90 | 4 |

**Formatos aceitos:** Excel `.xlsx` (só a primeira aba visível; abas escondidas são puladas), `.csv`, `.txt` e `.tsv`.

- No CSV, a coluna pode ser separada por ponto e vírgula, vírgula ou tabulação. O app descobre qual é.
- Acentos funcionam em arquivos salvos tanto pelo Excel quanto por outros programas.
- Datas e horas saem como no Excel: `25/12/2026` e `14:30`. Números saem no padrão brasileiro: `39,90` e `1.234,50`. O símbolo da moeda (R$) não entra, porque a etiqueta já traz o seu.
- O Excel antigo (`.xls`) e o LibreOffice (`.ods`) não são aceitos. Abra no programa e use **Salvar como** `.xlsx` ou `.csv`.

**Limites:** até 50.000 linhas e 20 MB. Para listas maiores, divida em partes.

## 3. Imprima

1. No Criador, clique em **Imprimir de planilha…** e escolha o arquivo.
2. A janela mostra o nome da planilha, quantas linhas ela tem e uma amostra das primeiras linhas.
3. Para cada variável da etiqueta, confira a **coluna** ligada a ela. Troque se o app errou.
4. Em **Quantidade de cada linha**, escolha a coluna de quantidade. Sem coluna, sai 1 etiqueta por linha.
5. Se a etiqueta usa `{{seq}}`, escolha o **Nº sequencial começa em** e os **Dígitos**. A numeração segue de uma linha para a outra.
6. Confira a contagem embaixo, por exemplo "✓ 10 etiquetas em 6 linhas do rolo".
7. Clique em **Imprimir**, ou em **PDF** ou **Salvar ZPL** para gerar o arquivo.

Cada linha da planilha começa numa linha nova do rolo. Com o [separador entre produtos](Separador-entre-produtos) ligado, ele entra entre uma linha da planilha e outra.

## Quando algo dá errado

O app confere todas as linhas antes de imprimir. Se uma linha tem problema, nada é impresso e ele avisa qual linha corrigir, contando como no Excel (a linha do título é a 1):

- "linha 5 da planilha: … dígito verificador errado (o certo é 3)": o EAN dessa linha está errado;
- "linha 12 da planilha: … EAN-13 aceita só números";
- "nenhuma linha com quantidade para imprimir": a coluna de quantidade está vazia ou zerada.
- "linha 7 da planilha: a coluna Preço tem o erro #N/D": uma célula de erro (#N/D, #VALOR!…) numa coluna usada para a etiqueta. Corrija a planilha e tente de novo.

Estes são **avisos**: a etiqueta sai mesmo assim, e a janela os lista com as linhas certas:

- "linhas 3, 4 da planilha: Texto 1 não cabe na etiqueta e vai sair cortado": o valor dessas linhas é mais comprido que a etiqueta. Encurte o texto na planilha, ou aumente a etiqueta no Criador. O app confere os valores mais compridos da coluna, não todas as linhas.

Célula vazia numa coluna ligada sai como texto vazio, sem erro.

Linhas com quantidade vazia ou zero são puladas. Assim, dá para usar a mesma planilha de estoque e imprimir só o que tem quantidade. Linhas escondidas ou filtradas no Excel também não saem. A quantidade aceita milhar: `1.000` vale mil. Fração, como `2,5`, dá erro.

**Se a etiqueta não tem variáveis**, a janela avisa: todas as etiquetas sairiam iguais. Volte ao Criador e use, por exemplo, `{{sku}}`, `{{nome}}` e `{{ean}}`.

## Códigos de barras no Excel

- **Prefira o `.xlsx`.** O app lê o número completo do código mesmo quando o Excel mostra `7,89E+12` na célula.
- **No `.csv` salvo pelo Excel**, o arquivo guarda o número do jeito que aparece na tela. Se a coluna mostra `7,89E+12`, os dígitos se perdem. Antes de salvar, formate a coluna como **Número** sem casas decimais, ou como **Texto**.
- **Código que começa com zero:** o Excel apaga o zero da frente quando a coluna é numérica. Formate a coluna como **Texto** antes de digitar os códigos.
