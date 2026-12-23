# Cópia de segurança

A OficinaZPL guarda sozinha cópias da sua **Biblioteca** e das **preferências** (rolos, calibração, impressoras). Se você apagar uma etiqueta sem querer, ou se o computador quebrar, dá para voltar.

## O que o app faz sozinho

Você não precisa fazer nada: o app faz uma cópia

- **alguns minutos depois de cada mudança** (etiqueta salva, rolo calibrado, impressora adicionada…);
- **antes de importar** uma Biblioteca, **antes de restaurar** uma cópia e **antes de apagar uma pasta** da Biblioteca.

Ficam guardadas:

| Tipo | Quantas ficam |
|---|---|
| Cópia do dia | as dos últimos 30 dias |
| Depois de uma mudança | as últimas 10 |
| Antes de importar, restaurar ou apagar uma pasta | as últimas 10 |
| Feitas à mão (**Fazer cópia agora**) | as últimas 20 |

As mais antigas saem sozinhas. Se as cópias passarem de 500 MB, o app apaga primeiro as automáticas (das mais antigas), depois as de antes de uma ação e só por último as feitas à mão. A mais nova nunca é apagada, e o app avisa.

Em **Configurações → Cópia de segurança**, a linha de status mostra quantas cópias existem, quando foi a última e quanto espaço ocupam.

**O que entra na cópia:** a Biblioteca inteira (etiquetas, pastas, tags) e as preferências. **O que não entra:** o [Histórico](Histórico-e-reimpressão) de impressões e os arquivos abertos na aba Arquivos.

## Fazer uma cópia agora

Clique em **Fazer cópia agora**. Útil antes de uma mudança grande, como reorganizar toda a Biblioteca.

## Guardar uma cópia fora do computador

As cópias ficam no mesmo computador. Se ele quebrar ou for roubado, elas vão junto. Para evitar isso, escolha uma **segunda pasta**:

1. Em **Segunda pasta**, clique em **Escolher pasta…**.
2. Escolha uma pasta do **Google Drive**, **OneDrive** ou **Dropbox** (a pasta que o programa deles sincroniza no computador), ou um **pen drive**.
3. O app cria lá dentro a pasta `OficinaZPL - copias de seguranca` e passa a copiar a cópia do dia para lá também.

O status mostra a última cópia feita lá. Se não der para copiar (pen drive desconectado, por exemplo), aparece o motivo, e o app tenta de novo na próxima cópia.

**Parar de copiar para lá** desliga a segunda pasta. As cópias que já estão lá não são apagadas.

## Restaurar

1. Clique em **Restaurar…**.
2. Escolha o **momento**. Cada linha mostra quando a cópia foi feita, o motivo (Cópia do dia, Depois de uma mudança, Feita por você, Antes de importar…) e quantas etiquetas ela tem.
3. Escolha **como** restaurar:

| Opção | O que faz |
|---|---|
| **Trazer só o que falta** | Acrescenta as etiquetas e pastas da cópia que não estão na Biblioteca. **Nada é apagado nem alterado.** Use para recuperar etiquetas apagadas sem perder o que você fez depois. |
| **Voltar tudo para aquele momento** | A Biblioteca fica **exatamente** como estava. Etiquetas criadas depois somem e as editadas voltam ao que eram. |

4. Com **Voltar tudo**, você pode marcar **Também voltar as preferências (rolos, calibração, impressoras)**.
5. Clique em **Trazer o que falta** ou **Voltar tudo…** e confirme.

![A janela Restaurar uma cópia, com o momento e as duas formas de restaurar](https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/restaurar-copia.png)

**Dá para desfazer.** Antes de restaurar, o app guarda o estado atual numa cópia chamada **Antes de restaurar**. Se você se arrepender, restaure essa cópia com **Voltar tudo**.

## Restaurar de outro lugar

Para trazer a Biblioteca de **outro computador**, de um **pen drive** ou da **nuvem**:

1. Clique em **Restaurar…**.
2. Clique em **Usar uma cópia de outro lugar (pen drive, nuvem, outro computador)…**.
3. Escolha o arquivo. Pode ser:
   - uma cópia de segurança (`.zip`), da pasta das cópias ou da segunda pasta;
   - um arquivo da Biblioteca salvo com **Exportar…** (`.json`). Esse arquivo só tem etiquetas, sem preferências.
4. Escolha como restaurar e confirme, como acima.

**Trocou de computador?** Instale a OficinaZPL no computador novo, abra e restaure a cópia mais recente da segunda pasta com **Voltar tudo** e **Também voltar as preferências**. Os rolos e a calibração vêm junto. Confira as impressoras: no computador novo, elas podem ter outro nome.

## Onde ficam os dados

Os dados do app ficam numa pasta do seu usuário:

| Sistema | Pasta |
|---|---|
| Windows | `%AppData%\OficinaZPL` |
| macOS | `~/Library/Application Support/OficinaZPL` |
| Linux | `~/.config/OficinaZPL` |

As cópias de segurança ficam dentro dela, na subpasta `copias-de-seguranca`. O botão **Abrir pasta das cópias** abre essa pasta.

Não mexa nos arquivos dessas pastas com o app aberto. Para levar os dados para outro lugar, use a segunda pasta ou **Restaurar de outro lugar**.

## Mensagens

- **"esta cópia foi feita por uma versão mais nova do app; atualize o app para restaurar"**: o arquivo veio de um computador com a OficinaZPL mais nova. Veja [Atualizações](Atualizações).
- **"este arquivo não é uma cópia da OficinaZPL"**: o arquivo escolhido não é uma cópia do app, ou está estragado. Tente outra cópia.
- **"a pasta não está disponível (pen drive desconectado ou nuvem fora do ar?)"**: a segunda pasta não foi encontrada. Conecte o pen drive ou confira o programa da nuvem.
