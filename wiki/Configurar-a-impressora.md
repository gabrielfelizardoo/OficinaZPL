# Configurar a impressora

A OficinaZPL funciona com a impressora que você já tem: térmicas que entendem ZPL (Zebra, Elgin L42 e a maioria), térmicas baratas que só entendem TSPL ou EPL, impressoras de rede e até qualquer impressora instalada no computador.

## Escolher a impressora

No alto da tela, à direita, fica a caixa **Impressora**. Tudo o que você imprime vai para a impressora escolhida ali. O botão ao lado (seta em círculo) atualiza a lista. Use depois de ligar, conectar ou instalar uma impressora.

A lista mostra:

- as impressoras instaladas no computador (Windows) ou as filas do CUPS (Mac e Linux);
- as impressoras de rede que você cadastrou, com `rede:` na frente do nome.

A impressora precisa estar instalada no sistema. Veja como em [Instalação](Instalação#a-impressora-no-windows).

## Linguagem da impressora

Cada impressora recebe as etiquetas numa "linguagem". Escolha em **Configurações → Linguagem da impressora**:

1. Em **Impressora**, escolha qual vai configurar.
2. Em **Linguagem**, escolha uma das opções abaixo.
3. Clique em **Salvar**.

| Linguagem | Para quais impressoras | Como a etiqueta vai |
|---|---|---|
| **ZPL** | Zebra, Elgin L42 e a maioria das térmicas | Como veio do arquivo, sem perder nada. É o padrão. |
| **TSPL** | TSC e muitas térmicas chinesas | Cada etiqueta vira imagem antes de ir. |
| **EPL** | Zebras antigas, como a LP2844 | Cada etiqueta vira imagem antes de ir. |
| **PDF / driver do sistema** | Qualquer impressora instalada no computador | Cada etiqueta vai como uma página do tamanho dela, pelo driver. |

**Não sabe qual é a sua?** Comece com ZPL e clique em **Imprimir teste**. Se sair um monte de letras e símbolos, ou nada, tente TSPL. Se ainda não der certo, tente EPL. O manual ou a etiqueta embaixo da impressora costumam dizer qual linguagem ela usa.

**Códigos que o app não desenha:** o GS1 DataBar (`^BR`) não tem desenho no app. Em ZPL a etiqueta sai normal (a prévia só não mostra o código). Em TSPL, EPL ou PDF o app não imprime a etiqueta e diz qual é, para você usar uma impressora ZPL.

### Opções do TSPL e do EPL

- **Espaço entre etiquetas (mm):** o vão de papel entre uma etiqueta e a próxima, normalmente 2 ou 3 mm. Vazio: TSPL usa 2 mm e EPL usa 3 mm. Se a etiqueta sair "subindo" aos poucos, confira essa medida (ela também fica no cadastro do rolo, em [Tamanhos e calibração](Tamanhos-e-calibração)).
- **Inverter preto/branco:** se a etiqueta sair "em negativo" (fundo preto e letras brancas), marque esta opção.

### Opção PDF / driver do sistema

Serve para qualquer impressora que tenha driver no computador, inclusive as que não são térmicas. O tamanho do papel e o espaço entre etiquetas são os que estão no driver: confira no driver se eles estão iguais ao rolo. Não funciona com impressoras de rede cadastradas por IP.

> A conversão para TSPL e EPL e o envio por IP ainda foram pouco testados em impressoras reais. Se funcionou (ou não) com a sua, conte numa [issue](https://github.com/gabrielfelizardoo/OficinaZPL/issues).

## Impressoras de rede

Impressoras com cabo de rede ou Wi-Fi podem receber as etiquetas direto pelo IP (porta 9100), **sem instalar driver**.

1. Descubra o IP da impressora. Muitas imprimem uma página de configuração com o IP quando você segura o botão FEED por alguns segundos. Veja no manual.
2. Vá em **Configurações → Impressoras de rede**.
3. Preencha **Nome** (por exemplo, "Expedição"), **IP** (por exemplo, `192.168.0.50`) e **Porta** (quase sempre `9100`). Se o IP vier com a porta (`192.168.0.50:9100`), o app separa sozinho; sem `http://` na frente.
4. Clique em **Testar conexão**. Se der certo, clique em **Adicionar**.

A impressora aparece na lista do alto como `rede:Expedição`. Para tirá-la, clique no ✕ ao lado dela, na lista de impressoras de rede.

**Dica:** peça para quem cuida da rede deixar o IP da impressora fixo. Se o IP mudar, o app perde a impressora.

## Velocidade e densidade

No painel da direita da aba Arquivos:

- **Velocidade:** de 2 pol/s (mais lenta) a 6 pol/s (mais rápida), ou "Da impressora", que usa o que estiver configurado nela. Velocidade mais baixa ajuda em letras pequenas e códigos de barras finos.
- **Densidade:** de 1 (mais clara) a 15 (mais escura), sendo 8 o normal, ou "Da impressora". Densidade mais alta escurece o preto e deixa o código de barras mais fácil de ler. Alta demais borra os detalhes.

Velocidade e densidade ficam guardadas no [Histórico](Histórico-e-reimpressão) de cada impressão, e dá para trocar na hora de reimprimir.

## Ferramentas

Também no painel da direita:

| Botão | O que faz |
|---|---|
| **Imprimir teste** | Imprime uma etiqueta de teste no tamanho do rolo escolhido, já com o ajuste de posição. |
| **Avançar etiqueta** | Faz a impressora puxar uma etiqueta em branco. |
| **Calibrar** | Manda a impressora medir o rolo de novo. |

**Calibre sempre que trocar o rolo.** Se o botão não resolver, segure o botão FEED da impressora até a luz piscar e solte: ela puxa algumas etiquetas e mede sozinha.

## Próximo passo

Cadastre os seus rolos e acerte a posição em [Tamanhos e calibração](Tamanhos-e-calibração).
