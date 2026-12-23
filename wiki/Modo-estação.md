# Modo estação

O Modo estação transforma o computador num posto de etiquetagem: o operador **bipa o código de barras** do produto com um leitor e a etiqueta sai na hora. Não precisa procurar nada na tela nem usar o mouse.

![O Modo estação depois de uma leitura: a etiqueta da caneca azul saiu e aparece nas últimas leituras](https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/estacao.png)

## Antes de começar

1. **Guarde as etiquetas na [Biblioteca](Biblioteca).** O Modo estação só imprime etiquetas que estão lá.
2. **Escolha a impressora e o rolo** no painel da direita, como numa impressão normal.
3. **Conecte o leitor de código de barras.** Qualquer leitor USB que "digita" o código e aperta Enter funciona. A maioria vem assim de fábrica.

## Usar

1. Abra a aba **Estação**.
2. Bipe o código do produto, ou digite e aperte **Enter**.
3. A etiqueta sai. A tela mostra em verde o nome e a quantidade, com um bipe agudo.

Se o código não é de nenhuma etiqueta, a tela fica vermelha, com um bipe grave: "nenhuma etiqueta da biblioteca tem o código …".

O campo de código fica sempre pronto para a próxima leitura. Embaixo, **Últimas leituras** mostra as 30 mais recentes, com a hora e o resultado de cada uma.

## Como o app acha a etiqueta

O app procura na Biblioteca, nesta ordem:

1. uma etiqueta com o **mesmo código de barras, QR code ou SKU**;
2. se não achar, uma etiqueta com o **mesmo nome**.

Maiúsculas e espaços não importam: "caneca azul" acha "Caneca Azul".

Dá para usar o nome como "código": imprima uma folha com códigos de barras dos nomes (por exemplo, em Code 128) e deixe na bancada, para produtos que não têm código de barras.

Se duas etiquetas têm o mesmo código, sai a primeira que o app encontrar. Evite códigos repetidos na Biblioteca.

O leitor pode ler o mesmo produto de jeitos diferentes, e o app reconhece todos: EAN-13 com ou sem o último número (verificador), UPC-A com ou sem o zero da frente, e também letras minúsculas e o prefixo que alguns leitores mandam (`]C1`, `]E0`). Um código com verificador errado não casa com nada.

## Quantidade por leitura

**Quantidade por leitura** define quantas etiquetas saem a cada bipe, de 1 a 9999. Use **−** e **+**, ou digite. A quantidade fica guardada para a próxima vez.

Por exemplo, para uma caixa com 12 unidades, ponha 12: um bipe na caixa imprime as 12 etiquetas.

## Etiquetas com variáveis

**Lote, validade e outros valores que você inventou** (como `{{lote}}`): na primeira leitura de uma etiqueta que pede um valor, o app mostra um campo para preencher. Digite e aperte **Enter** ou clique em **Imprimir**. Daí em diante, ele **repete o mesmo valor** em todas as leituras, inclusive de outros produtos que usam a mesma variável.

Esse valor aparece em cima da tela, em **Valendo agora** (por exemplo, `lote = A123`), com os botões **Trocar** (pergunta de novo, já com o valor atual) e **Limpar**. Ele vale até você fechar o app, mas só por **8 horas** e só no mesmo dia: depois disso, o app pergunta de novo.

Se o leitor bipar um produto enquanto o campo do lote está aberto, o app não usa esse código como lote: avisa para terminar de preencher o lote antes de ler o próximo. Leituras feitas em sequência entram na fila e saem uma de cada vez, na ordem.

**Datas** (`{{data}}`, `{{data+30}}`…) usam o dia de hoje, sem perguntar.

**Numeração** (`{{seq}}`): continua de onde parou na última impressão dessa etiqueta, com 3 dígitos (001, 002…). Veja [Variáveis](Variáveis#número-sequencial).

## Tela cheia

**⛶ Tela cheia** ocupa a tela inteira e esconde as abas e o painel da direita, deixando só o Modo estação. Bom para um monitor na bancada. Clique de novo para sair.

## Dicas

- Se o leitor bipa mas nada acontece, clique no campo "Bipe ou digite o código…" e bipe de novo. O campo precisa estar selecionado.
- Teste o leitor num bloco de notas: o código deve aparecer e o cursor deve pular de linha. Se não pular, configure o leitor para mandar **Enter** no fim (veja o manual dele).
- O [separador entre produtos](Separador-entre-produtos) não entra no Modo estação: cada leitura é uma impressão separada.
- Cada leitura aparece também no [Histórico](Histórico-e-reimpressão).
