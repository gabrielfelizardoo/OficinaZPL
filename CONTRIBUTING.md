# Contribuindo com a OficinaZPL

Obrigado pelo interesse! Toda ajuda conta: testar em outra impressora, corrigir um erro, melhorar um texto ou criar uma função nova.

## Regra número 1: privacidade

**Nunca anexe etiquetas reais** em issues, pull requests ou exemplos. Etiquetas de envio têm nome, endereço e dados de clientes. Use os arquivos da pasta `exemplos/` ou crie etiquetas com dados fictícios. Se precisar mostrar um problema com um arquivo real, troque nomes, endereços, CEPs, CPFs/CNPJs e códigos de rastreio antes.

## Testou com uma impressora?

Conte pelo formulário **[Testei com a minha impressora](https://github.com/gabrielfelizardoo/OficinaZPL/issues/new?template=2-impressora-testada.yml)**, mesmo que tudo tenha funcionado. Ele pede:
- modelo da impressora (ex.: Zebra ZD220, Elgin L42 Pro, Argox OS-214);
- sistema (Windows 11, macOS 15, Ubuntu 24.04…) e como a impressora está instalada (driver do fabricante, "Genérico / Somente Texto", fila Raw…);
- o que funcionou e o que não funcionou (imprimir, teste, calibrar, rolo de 2 colunas…).

## Central de ajuda (wiki)

As páginas da [central de ajuda](https://github.com/gabrielfelizardoo/OficinaZPL/wiki) ficam na pasta [`wiki/`](wiki/) deste repositório. Edite lá e mande um pull request: quando a mudança entra na `main`, o workflow **Wiki** publica na wiki do GitHub. Não edite pela página da wiki, porque a próxima publicação substitui o que foi mudado lá.

- Um arquivo por página. O nome do arquivo é o título, com `-` no lugar dos espaços (`Modo-estação.md` vira "Modo estação"). Links entre páginas usam o nome do arquivo sem `.md`: `[Modo estação](Modo-estação)`.
- `Home.md` é a página inicial; `_Sidebar.md` e `_Footer.md` são a barra lateral e o rodapé.
- Imagens ficam em `wiki/imagens/` e entram nas páginas pelo endereço completo: `https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/nome.png`.
- Capturas de tela só com dados fictícios, como as dos arquivos em `exemplos/`.
- Escreva como o app fala: português simples, frases curtas, o nome exato dos botões em **negrito**.

## Preparando o ambiente

1. Instale [Go](https://go.dev/dl/), [Node.js](https://nodejs.org/) e o Wails: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
2. Rode `wails doctor` para ver o que falta no seu sistema.
3. `wails dev` abre o app com recarga automática da interface.
4. `go test ./...` roda os testes.

## Enviando uma mudança

1. Faça um fork e crie um branch com um nome que diga o que muda (ex.: `separador-com-codigo-de-barras`).
2. Mantenha o código formatado (`gofmt`) e os testes passando. Se mexer em `internal/zpl`, acrescente um teste com etiqueta fictícia.
3. Descreva no pull request o que mudou e como testar.

## Ideias de contribuição

- Tradução da interface (hoje em português do Brasil).
- Lista de impressoras testadas no README.
- Suporte a outros formatos de etiqueta (EPL, TSPL).
- Editor simples de etiquetas para a biblioteca.

Ao contribuir, você concorda que sua contribuição será distribuída sob a [licença GNU GPL v3](LICENSE), ou sob a licença MIT quando for no cliente `docs/oficinazpl.js`.
