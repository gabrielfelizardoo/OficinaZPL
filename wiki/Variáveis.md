# Variáveis

Variáveis são partes da etiqueta que mudam a cada impressão: a data de hoje, a validade, o lote, o número de série. Escreva o nome da variável entre chaves duplas, num texto, código de barras ou QR code feito no [Criador](Criador-de-etiquetas). Na hora de imprimir, o app troca cada variável pelo valor certo.

## Datas e hora

Estas variáveis vêm do relógio do computador e não perguntam nada.

| Variável | Vira | Exemplo |
|---|---|---|
| `{{data}}` | data de hoje (dd/mm/aaaa) | 08/12/2026 |
| `{{data+30}}` | data daqui a 30 dias | 07/01/2027 |
| `{{data-1}}` | data de ontem | 07/12/2026 |
| `{{dia}}` | só o dia | 08 |
| `{{mes}}` | só o mês | 12 |
| `{{ano}}` | só o ano | 2026 |
| `{{hora}}` | hora atual (hh:mm) | 14:30 |

`{{dia}}`, `{{mes}}` e `{{ano}}` também aceitam dias somados ou tirados. Por exemplo, `{{mes+30}}/{{ano+30}}` dá o mês e o ano da validade.

**Exemplo de validade:** escreva `Fabricação: {{data}}` numa linha e `Validade: {{data+180}}` na outra.

## Número sequencial

`{{seq}}` numera as etiquetas da impressão: a primeira recebe o número inicial, a segunda o seguinte, e assim por diante.

Na hora de imprimir, o app pergunta:

- **Número inicial**: onde começa a contagem;
- **Dígitos**: quantos algarismos, completando com zeros. Com 3, sai 001, 002, 003…

A janela mostra o intervalo antes de imprimir: "Vai de 001 até 050."

**A numeração continua de onde parou.** Numa etiqueta da [Biblioteca](Biblioteca), o app lembra o último número impresso e sugere o próximo. Imprimiu de 001 a 050 hoje? Amanhã ele sugere começar em 051, e mostra "Última impressa: 050". Para recomeçar do 1, clique em **Recomeçar do 1**, ao lado dela. Vale também para a fila da Biblioteca e para o [Modo estação](Modo-estação).

Use `{{seq}}` também dentro de um código: `LOTE-{{seq}}` num Code 128 gera um código diferente para cada etiqueta.

## Variáveis que você inventa

Qualquer outro nome entre chaves duplas vira uma pergunta na hora de imprimir: `{{lote}}`, `{{cor}}`, `{{tamanho}}`, `{{cliente}}`…

- O nome pode ter letras sem acento, números e `_`, e começa com uma letra. Por exemplo, `{{lote}}`, `{{nome_cliente}}` e `{{cor2}}` valem; `{{número}}` e `{{nome cliente}}` não viram variável.
- Maiúsculas e minúsculas tanto faz: `{{Lote}}` e `{{lote}}` são a mesma variável.
- A mesma variável pode aparecer em vários lugares. Ela é perguntada uma vez só.

Antes de imprimir, uma janela pede o valor de cada uma. Todas precisam ser preenchidas. Se ficar alguma vazia, o app avisa: "Preencha {{lote}}".

## Onde as variáveis são preenchidas

| Onde você imprime | Como o app pede os valores |
|---|---|
| [Criador](Criador-de-etiquetas) | Janela antes de imprimir, PDF ou ZPL. Já vem com os **Valores de teste**. |
| Fila da [Biblioteca](Biblioteca) | Janela antes de imprimir, para cada etiqueta da fila que tem variáveis. |
| [Modo estação](Modo-estação) | Na primeira leitura do produto. Depois o app repete os mesmos valores por até 8 horas, no mesmo dia. |
| [Imprimir de planilha](Imprimir-de-planilha) | Cada variável vem de uma coluna da planilha. |
| [Celular](Imprimir-pelo-celular) | No formulário de imprimir, no próprio celular. |

## Dicas

- Na Biblioteca, as etiquetas com variáveis têm o selo **variáveis**.
- `{{data}}` e `{{hora}}` usam a data e a hora do computador. Se a data sair errada, confira o relógio do computador.
- Para uma data fixa, que não muda, escreva a data no texto, sem variável.
- Em código de barras, cuidado com o tipo: um EAN-13 só aceita números, então `{{lote}}` precisa ser um número. Para lotes com letras, use Code 128.
