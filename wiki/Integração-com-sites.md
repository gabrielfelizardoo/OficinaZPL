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
- **Recusar**: nada é impresso, e o app não pergunta de novo por esse site até você fechar e abrir o app.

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
- **Safari** costuma bloquear. No computador da expedição, use Chrome ou Edge.
- A integração só funciona com a OficinaZPL **aberta**, no computador ligado à impressora.

## Não imprime?

- Confira se **Deixar sites imprimirem por aqui** está marcado e se aparece "Ligada em …".
- Se aparece um erro no lugar, outro programa pode estar usando a porta 9180. Feche programas de impressão parecidos e ligue de novo.
- Se você clicou em **Recusar** sem querer, feche e abra a OficinaZPL e mande imprimir de novo: a janela volta a aparecer.
- Se a janela não aparece, veja se a OficinaZPL está aberta e se o navegador não é o Safari.

## Para quem desenvolve o site

A API, a biblioteca `oficinazpl.js`, exemplos e erros estão em [Integração com sites: guia para desenvolvedores](https://gabrielfelizardoo.github.io/OficinaZPL/integracao.html). O botão **Como integrar um site…**, nas Configurações, abre a mesma página.
