# Primeiros passos

Esta página mostra a tela do app e leva você até a primeira etiqueta impressa. Leva uns cinco minutos.

![A aba Arquivos com etiquetas de produto fictícias em 2 colunas](https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/arquivos.png)

## A tela

**No alto**, as abas:

| Aba | Para que serve |
|---|---|
| **Arquivos** | Abrir arquivos de etiqueta, conferir e imprimir. É onde o app abre. |
| **Biblioteca** | Etiquetas guardadas para reimprimir em qualquer quantidade. |
| **Criador** | Montar uma etiqueta do zero. |
| **Estação** | Bipar um código com o leitor e a etiqueta sair na hora. |
| **Histórico** | As últimas impressões, com o botão Reimprimir. |
| **Tamanhos e calibração** | Os rolos que você usa e o ajuste de cada impressora. |
| **Configurações** | Impressoras de rede, linguagem da impressora, pasta monitorada, servidor, integração, atualizações, cópia de segurança, idioma e tema. |

![A aba Configurações, com impressoras de rede, linguagem, pasta monitorada, servidor, integração, atualizações, cópia de segurança e idioma](https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/configuracoes.png)

**No canto de cima, à direita**, fica a **Impressora**: é para ela que vão todas as impressões. O botão ao lado atualiza a lista, se você acabou de ligar ou instalar uma impressora.

**No painel da direita** (aba Arquivos), ficam as escolhas que valem para a impressão:

- **Tamanho / rolo**: o rolo que está na impressora. "Usar o do arquivo (automático)" serve para arquivos que já dizem o tamanho.
- **Velocidade** e **Densidade**: veja [Configurar a impressora](Configurar-a-impressora#velocidade-e-densidade).
- **Ajuste de posição**: o acerto desta impressora com este rolo. Veja [Tamanhos e calibração](Tamanhos-e-calibração).
- **Separador entre produtos**: veja [Separador entre produtos](Separador-entre-produtos).
- **PDF**: o formato usado em "Exportar PDF". Veja [Exportar PDF e salvar ZPL](Exportar-PDF-e-salvar-ZPL).
- **Ferramentas**: **Imprimir teste**, **Avançar etiqueta** e **Calibrar**.

## A primeira impressão

1. **Escolha a impressora** no alto da tela. Se ela não aparece, veja [Problemas comuns](Problemas-comuns#a-impressora-não-aparece-na-lista).
2. **Calibre**, se acabou de colocar o rolo: clique em **Calibrar** no painel da direita, ou segure o botão FEED da impressora até a luz piscar.
3. **Abra um arquivo**: arraste o arquivo de etiquetas para a janela, ou clique em **Escolher arquivos…**. Aceita `.zpl`, `.txt`, `.prn`, `.zip` e PDF.
4. **Confira** as etiquetas desenhadas. Todas já vêm marcadas.
5. **Escolha o rolo** em **Tamanho / rolo**, se o arquivo não trouxer o tamanho (aparece o aviso "sem tamanho no arquivo").
6. Clique em **Imprimir** na barra de baixo. O botão mostra quantas vão sair, por exemplo "Imprimir 12 etiquetas".

Não tem um arquivo para testar? Baixe um dos [exemplos fictícios](https://github.com/gabrielfelizardoo/OficinaZPL/tree/main/exemplos) do projeto, como `envio-ficticio-100x150.zpl`.

### Antes de imprimir muito

O app pergunta antes de imprimir quando:

- são **mais de 50** etiquetas;
- há algo estranho, como rolos misturados;
- você está mandando **de novo a mesma impressão** que acabou de sair.

A janela mostra a impressora, o rolo e a quantidade. Assim nada sai por engano.

## Saiu torta, cortada ou fora do lugar?

Cadastre o rolo e acerte a posição uma vez, em [Tamanhos e calibração](Tamanhos-e-calibração). O ajuste fica guardado para aquela impressora com aquele rolo.

## Idioma e tema

Em **Configurações → Idioma e aparência** dá para trocar o idioma (português, inglês ou espanhol) e o tema (claro, escuro ou igual ao sistema). No tema escuro, as etiquetas continuam brancas, como o papel.

## Próximos passos

- Guarde as etiquetas que você usa sempre na [Biblioteca](Biblioteca).
- Ligue o [Separador entre produtos](Separador-entre-produtos) para separar as pilhas na bancada.
- Configure uma segunda pasta para a [Cópia de segurança](Cópia-de-segurança).
