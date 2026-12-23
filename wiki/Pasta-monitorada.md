# Pasta monitorada

Com a pasta monitorada, a OficinaZPL imprime sozinha todo arquivo de etiqueta que chega numa pasta do computador. Serve para quando o ERP, o sistema da loja ou o navegador salva as etiquetas numa pasta: ninguém precisa abrir o arquivo no app.

## Ligar

1. Abra a aba **Configurações** e vá até **Pasta monitorada**.
2. Clique em **Escolher…** e escolha a pasta onde os arquivos chegam. Por exemplo, a pasta onde o ERP salva as etiquetas, ou uma pasta própria, como `Etiquetas para imprimir`.
3. Marque **Monitorar esta pasta**.
4. No painel da direita, escolha a **impressora** e o **rolo**. A pasta monitorada usa os mesmos ajustes de uma impressão normal.

Pronto. A partir daí, cada arquivo que chega na pasta sai na impressora em poucos segundos.

### Se a pasta já tem arquivos

Ao ligar, se a pasta já tem arquivos de etiqueta, o app pergunta o que fazer com eles:

| Botão | O que acontece |
|---|---|
| **Imprimir agora** | Imprime todos os que já estão lá. |
| **Deixar de lado** | Move os arquivos para a subpasta `ignorados`, sem imprimir e sem apagar. Só os que chegarem depois são impressos. |
| **Cancelar** | Não liga a pasta monitorada. |

Use **Deixar de lado** quando a pasta tem arquivos antigos que já foram impressos de outro jeito.

## Que arquivos ela imprime

Arquivos `.zpl`, `.txt`, `.prn` e `.zip`. Outros arquivos na pasta são ignorados e ficam onde estão.

Os arquivos saem com **tudo o que está escolhido no painel da direita**: rolo, ajuste de posição, velocidade, densidade e [separador entre produtos](Separador-entre-produtos).

O app espera o arquivo terminar de ser gravado antes de imprimir. Um arquivo que chega de uma vez sai depois de 3 s parado. Se ele vai crescendo na pasta (arquivo grande, que demora para chegar), o app só imprime depois de 15 s sem mudar, para não sair pela metade. Um arquivo que parece incompleto (um `.zpl` sem `^XZ` no fim, ou um `.zip` que não abre) espera até 60 s sem mudar; passado esse tempo, o `.zpl` vai para `com-erro` sem imprimir. Se o arquivo cresce enquanto está saindo, ele também vai para `com-erro`, com o aviso para conferir antes de imprimir de novo. Depois de impresso, o arquivo continua vigiado por 60 s: se o programa que gravou ainda escrever nele (comum em Mac e Linux), aparece um aviso "o arquivo X continuou sendo gravado depois de impresso: as etiquetas do fim podem não ter saído; confira". O app não imprime de novo sozinho.

## Para onde vão os arquivos depois

Dentro da pasta monitorada, o app cria as subpastas:

| Subpasta | O que vai para lá |
|---|---|
| `impressos` | Arquivos que saíram certo. O nome ganha a data e a hora na frente, como `20261208-143005_pedido.zpl`. |
| `com-erro` | Arquivos que deram problema. Junto vai um arquivo `.erro.txt` com o motivo. |
| `ignorados` | Arquivos deixados de lado ao ligar a pasta. |

Nada é apagado. Limpe as subpastas de vez em quando, se quiser.

**Para imprimir de novo** um arquivo de `impressos` ou `com-erro`, copie ou mova o arquivo de volta para a pasta monitorada. Também dá para reimprimir pelo [Histórico](Histórico-e-reimpressão).

Um `.zip` sai como **um trabalho só**: uma linha no Histórico, com o nome do `.zip`, e as etiquetas de todos os arquivos dele na ordem. Se um arquivo dentro do `.zip` não puder ser lido, **nada** é impresso e o `.zip` vai para `com-erro` dizendo qual arquivo tem problema. Se a impressora falhar no meio do envio, parte das etiquetas pode ter saído: confira antes de pôr o arquivo de volta na pasta.

## PDFs dentro de um .zip

Alguns sistemas mandam um `.zip` com as etiquetas e, junto, PDFs como a lista de separação ou a DANFE. Em **PDFs dentro de um .zip**, escolha:

- **Ignorar os PDFs**: só as etiquetas saem;
- **Imprimir em …**: os PDFs saem na impressora escolhida, normalmente uma impressora comum (laser ou jato de tinta). As etiquetas continuam indo para a impressora de etiquetas.

Só aparecem impressoras instaladas no computador. Impressoras de rede adicionadas pelo IP no app não imprimem PDF.

Se as etiquetas saem e o PDF falha, o arquivo vai para `com-erro` com o aviso "etiquetas impressas, mas o PDF … falhou". Nesse caso, **não** coloque o arquivo de volta na pasta, ou as etiquetas saem de novo. Imprima só o PDF, abrindo pelo computador.

## Acompanhar

Embaixo das opções, o registro mostra as últimas impressões da pasta, com a hora, o nome do arquivo e o resultado, por exemplo "12 etiquetas enviadas para Elgin_L42DT". Linhas em vermelho deram erro.

## Bom saber

- A pasta só é monitorada **com o app aberto**. Arquivos que chegarem com o app fechado saem assim que você abrir o app.
- A escolha fica guardada: ao abrir o app, a pasta volta a ser monitorada sozinha.
- Use uma pasta só para etiquetas. Se outro programa também mexe nos arquivos dessa pasta, eles podem disputar os mesmos arquivos.
- A pasta pode ser uma pasta compartilhada na rede, desde que o computador consiga abri-la.

## Problemas

- **"a pasta … não existe"**: a pasta foi apagada, renomeada ou o pendrive/rede não está conectado. Escolha a pasta de novo.
- **O arquivo foi para `com-erro`**: abra o `.erro.txt` ao lado dele para ver o motivo. "nenhuma etiqueta no arquivo" quer dizer que o arquivo não tem etiquetas ZPL.
- **Nada acontece**: confira se **Monitorar esta pasta** está marcado e se o arquivo tem uma das extensões aceitas. Arquivos com nome começando por ponto são ignorados.
