# Integração com sites

Alguns sistemas web, como um painel de vendas ou um ERP online, conseguem mandar etiquetas **direto para a impressora** pela OficinaZPL: você clica em "Imprimir etiqueta" no site e ela sai, sem baixar arquivo nem abrir nada.

Para isso, o site precisa ter sido preparado para conversar com a OficinaZPL. Se você não sabe se o seu sistema faz isso, pergunte a quem cuida dele e mande o link da [documentação para quem integra](https://gabrielfelizardoo.github.io/OficinaZPL/integracao.html).

## Ligar

1. Abra a aba **Configurações** e vá até **Integração com sites**.
2. Marque **Deixar sites imprimirem por aqui**.
3. Aparece "Ligada em http://127.0.0.1:9180. Só este computador alcança esse endereço."

Escolha a impressora e o rolo no painel da direita, como numa impressão normal.

## A primeira vez de cada site

Na primeira vez que um site tenta imprimir, o app mostra a janela **Um site quer imprimir**, com o endereço do site.

- **Permitir**: a etiqueta sai, e das próximas vezes esse site imprime direto, sem perguntar.
- **Recusar**: nada é impresso, e o app não pergunta de novo por esse site por 2 minutos. Para perguntar antes, clique em **Perguntar de novo** ao lado do site, em Configurações → Integração com sites.
- Se o site desistir antes de você responder (fechou a página, a conexão caiu), a pergunta some da tela e nada é impresso. Se você permitir depois, o site fica liberado, mas o pedido que desistiu não sai.

Só permita sites que você usa e conhece.

## Tirar a permissão de um site

Em **Configurações → Integração com sites**, a lista **Sites que podem imprimir** mostra os sites permitidos. Clique em **Remover** ao lado do site. Na próxima vez que ele tentar imprimir, o app pergunta de novo.

Para desligar tudo, desmarque **Deixar sites imprimirem por aqui**.

## É seguro?

- O endereço da integração só existe **dentro do computador**. Ninguém da rede ou da internet chega nele.
- Cada site precisa da sua permissão, uma vez.
- Programas instalados no próprio computador (um ERP instalado, por exemplo) podem imprimir sem pedir permissão, porque não são sites.

## Navegadores

- **Chrome, Edge e Firefox** funcionam.
- O **Chrome** pode perguntar se o site pode acessar a rede local (ou os apps no dispositivo). Responda **Permitir**. Se a permissão ficou bloqueada, o site mostra a mensagem de bloqueio: libere em Configurações do site → Acesso à rede local (ou Apps no dispositivo) e tente de novo.
- **Safari** costuma bloquear. No computador da expedição, use Chrome ou Edge.
- A integração só funciona com a OficinaZPL **aberta**, no computador ligado à impressora.

## Não imprime?

- Confira se **Deixar sites imprimirem por aqui** está marcado e se aparece "Ligada em …".
- Se aparece um erro no lugar, outro programa pode estar usando a porta 9180. Feche programas de impressão parecidos e ligue de novo.
- Se você clicou em **Recusar** sem querer, clique em **Perguntar de novo** ao lado do site, em Configurações → Integração com sites, ou espere 2 minutos e mande imprimir de novo.
- Se a janela não aparece, veja se a OficinaZPL está aberta e se o navegador não é o Safari.

## Modo Browser Print

Alguns sites, como o painel de vendedores de marketplaces, só conversam com o **Zebra Browser Print**, um programa que eles esperam encontrar no computador. Com o modo **Responder como o Browser Print** ligado, o OficinaZPL responde no lugar dele: esses sites imprimem pelo OficinaZPL, em qualquer impressora que você tiver, com os ajustes do app.

**Como ligar**

1. Em **Configurações → Integração com sites**, marque **Responder como o Browser Print**.
2. A linha abaixo mostra "Ligado nas portas 9100 e 9101". Só este computador alcança esses endereços.
3. Clique em **Liberar no navegador…**, uma vez. Ela abre uma página que faz o navegador aceitar o certificado do OficinaZPL, que vale só para `localhost`.

**Antes de ligar**

- Não use junto com o Zebra Browser Print instalado: os dois disputam as mesmas portas (9100 e 9101). Se a porta estiver ocupada, o app avisa e não liga.
- Sites abertos em `http://` falam com a porta 9100; sites em `https://` falam com a 9101.

**A permissão**

- A pergunta **“Um site quer imprimir. Permitir?”** é a mesma da integração. Um site liberado em um dos dois modos imprime nos dois, e os sites liberados aparecem na mesma lista.
- Um site recusado fica 2 minutos sem perguntar de novo, e o botão **Perguntar de novo** tira esse tempo.
- O registro **O que os sites pediram**, na própria seção, mostra cada pedido em uma linha: o site, o que ele pediu e se deu certo. Ele nunca mostra o conteúdo das etiquetas.

**Limites**

- Cada pedido tem até 20 MB.
- Até 5 sites podem esperar resposta ao mesmo tempo; os que chegam depois são recusados sem aparecer na tela.
- Cada pedido imprime **uma** cópia. O modo não aceita arquivo por endereço (`url`): o site precisa mandar o ZPL.
- Perguntas de estado e de configuração do navegador (como a versão do programa) são respondidas pelo OficinaZPL, sem imprimir nada.
- A lista de impressoras mostra todas as do computador, inclusive as de papel comum.
- Se o site pedir uma impressora que não existe mais, a etiqueta sai na impressora do app, e o registro diz onde ela saiu.
- Comandos de ZPL que gravam configurações na impressora (como `^JUS` e os `setvar`) são ignorados, e o app diz quais foram. Vale também para a integração.

**Desligar**

Desmarque **Responder como o Browser Print**. As perguntas abertas são recusadas na hora e as portas são fechadas.

## Para quem desenvolve o site

A API, a biblioteca `oficinazpl.js`, exemplos e erros estão em [Integração com sites: guia para desenvolvedores](https://gabrielfelizardoo.github.io/OficinaZPL/integracao.html). O botão **Como integrar um site…**, nas Configurações, abre a mesma página.
