# Relatar um problema

Achou um erro, algo que não funciona com a sua impressora ou tem uma ideia? Conte numa **issue** no GitHub:

**[Abrir uma issue](https://github.com/gabrielfelizardoo/OficinaZPL/issues/new)**

Antes, dê uma olhada nas [issues abertas](https://github.com/gabrielfelizardoo/OficinaZPL/issues): alguém pode já ter relatado o mesmo problema. Nesse caso, comente lá com o seu caso.

Para abrir uma issue, é preciso ter uma conta no GitHub. É gratuita.

## Privacidade: nunca mande etiquetas reais

Etiquetas de envio têm **nome, endereço, CEP, CPF e código de rastreio de clientes**. Uma issue é pública: qualquer pessoa na internet pode ler.

- **Não anexe** arquivos de etiqueta reais, PDFs de marketplace, fotos ou prints que mostrem dados de clientes.
- Para mostrar o problema, use os arquivos de exemplo da pasta [`exemplos`](https://github.com/gabrielfelizardoo/OficinaZPL/tree/main/exemplos) ou crie uma etiqueta com dados inventados no [Criador](Criador-de-etiquetas).
- Se o problema só acontece com um arquivo real, abra o arquivo num editor de texto e troque nomes, endereços, CEPs, CPFs/CNPJs e códigos de rastreio antes de anexar. Confira se a etiqueta ainda mostra o problema depois da troca.
- Em prints de tela, cubra os dados de clientes.

## O que contar

Quanto mais detalhes, mais rápido dá para achar a causa:

1. **O que você fez**, passo a passo. Por exemplo: "abri o arquivo, marquei as etiquetas 1 a 5 e cliquei em Imprimir".
2. **O que aconteceu** e **o que você esperava** que acontecesse.
3. **A mensagem que apareceu na tela**, copiada do jeito que está.
4. **A versão da OficinaZPL**: está em **Configurações → Atualizações**, em "Versão instalada".
5. **O sistema**: Windows 11, macOS 15, Ubuntu 24.04…
6. **A impressora**: marca e modelo (por exemplo, Zebra ZD220 ou Elgin L42 Pro), como ela está ligada (USB ou rede) e a **linguagem** escolhida no app (ZPL, TSPL, EPL ou PDF).
7. **Como a impressora está instalada** no sistema: driver do fabricante, "Genérico / Somente Texto", fila raw…
8. **O rolo**: tamanho da etiqueta e quantas colunas.

Uma **foto da etiqueta impressa** ajuda muito em problemas de posição, corte ou impressão fraca, desde que não mostre dados de clientes. Use o **Imprimir teste** para ter uma etiqueta sem dados.

## Testou com uma impressora?

Mesmo que tudo tenha funcionado, conte! A lista de impressoras testadas ajuda outras pessoas. Diga o modelo, o sistema, a linguagem e o que funcionou: imprimir, teste, calibrar, rolo de 2 colunas…

A conversão para TSPL e EPL e o envio por IP ainda foram pouco testados em impressoras reais. Relatos dessas impressoras são especialmente bem-vindos.

## Melhorar esta ajuda

Faltou alguma coisa nesta ajuda, ou algo está errado? Abra uma issue dizendo qual página e o que mudar. Se você sabe usar o GitHub, as páginas ficam na pasta [`wiki`](https://github.com/gabrielfelizardoo/OficinaZPL/tree/main/wiki) do repositório e aceitam pull requests.
