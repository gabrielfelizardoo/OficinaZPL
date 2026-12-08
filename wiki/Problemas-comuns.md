# Problemas comuns

Procure o que está acontecendo na lista abaixo. Se não achar, veja as [Perguntas frequentes](Perguntas-frequentes) ou [relate o problema](Relatar-um-problema).

**Antes de tudo:** clique em **Imprimir teste**, em **Ferramentas**, no painel da direita. Ele manda uma etiqueta simples e ajuda a separar problema da impressora de problema do arquivo.

## A impressora não aparece na lista

A OficinaZPL lista as impressoras **instaladas no computador**.

1. Confira se a impressora está ligada e conectada (cabo USB ou rede).
2. Confira se ela aparece no sistema:
   - **Windows:** Configurações → Bluetooth e dispositivos → **Impressoras e scanners**;
   - **macOS:** Ajustes do Sistema → **Impressoras e Scanners**;
   - **Linux:** rode `lpstat -a` no terminal.
3. Se não aparece, instale a impressora no sistema. No Windows, qualquer driver serve, até o "Genérico / Somente Texto". Veja [Instalação](Instalação).
4. Volte à OficinaZPL e clique no botão de **atualizar a lista**, ao lado da impressora no alto da tela.

**Impressora de rede (com IP):** não precisa instalar no sistema. Adicione pelo IP em [Configurações → Impressoras de rede](Configurar-a-impressora#impressoras-de-rede).

**Linux, "não consegui listar as impressoras (o CUPS está instalado?)":** instale o CUPS pelo gerenciador de pacotes da sua distribuição.

## Sai um monte de texto ou símbolos em vez da etiqueta

A impressora não entende a "linguagem" que está recebendo. Duas causas comuns:

**1. A impressora não é ZPL.** Muitas térmicas, como as TSC e várias chinesas, usam TSPL, e Zebras antigas usam EPL.

1. Abra **Configurações → Linguagem da impressora**.
2. Escolha a impressora e troque a **Linguagem** para **TSPL**. Clique em **Salvar**.
3. Clique em **Imprimir teste**. Se ainda sair errado, tente **EPL**.

Veja [Configurar a impressora](Configurar-a-impressora#linguagem-da-impressora).

**2. A fila do sistema não entrega a etiqueta direto.** A OficinaZPL manda a etiqueta "crua", para a impressora ler sem tradução. Algumas filas, principalmente no Mac e no Linux, tratam isso como texto comum.

- **macOS e Linux:** crie uma fila "crua" (raw) para a impressora e escolha essa fila na OficinaZPL. No Linux, veja o comando em [Instalação](Instalação#a-impressora-no-linux).
- **Qualquer sistema:** como alternativa, escolha a linguagem **PDF / driver do sistema**. A etiqueta vai como página, e o driver cuida do resto.

## Não sai nada

1. Veja a mensagem que o app mostrou ao imprimir. Ela costuma dizer o motivo.
2. Confira se a impressora está ligada, com papel, com a tampa fechada e sem luz de erro piscando.
3. Abra a fila de impressão do sistema e veja se ela está **pausada** ou com trabalhos travados. Cancele os trabalhos travados.
4. Confira se a impressora escolhida no alto da tela é a certa.
5. Teste a **linguagem**: uma impressora TSPL que recebe ZPL às vezes não imprime nada. Veja o item anterior.

**Impressora de rede:**

- "não consegui conectar em …: verifique o IP, a porta e se a impressora está ligada na rede": confira o IP no painel da impressora ou na etiqueta de configuração dela (a maioria imprime uma segurando o botão de avanço).
- A porta quase sempre é **9100**.
- Use **Testar conexão**, em **Configurações → Impressoras de rede**.

## A etiqueta sai cortada ou deslocada

Quase sempre é o **tamanho** ou a **posição**.

1. **Escolha o rolo certo** em **Tamanho / rolo**, no painel da direita. Por exemplo, **Envio** (100 x 150 mm) para etiquetas de envio 10 x 15.
2. **Calibre o sensor** da impressora: **Ferramentas → Calibrar**. A impressora avança algumas etiquetas e aprende onde cada uma começa.
3. **Acerte a posição** uma vez, em [Tamanhos e calibração](Tamanhos-e-calibração): imprima o teste, meça quanto saiu deslocado e ajuste para cima, baixo, esquerda ou direita. O ajuste fica guardado para aquela impressora com aquele rolo.

Outros casos:

- **Só a borda da direita ou de baixo some:** a etiqueta do arquivo é maior que o rolo. O app avisa antes de imprimir: "Há etiqueta de …, mas o rolo escolhido no painel é …". Use o rolo do tamanho certo.
- **A etiqueta vai "subindo" aos poucos, a cada uma que sai:** o espaço entre etiquetas está errado. Confira o **espaço entre etiquetas** do rolo em [Tamanhos e calibração](Tamanhos-e-calibração) e calibre o sensor.
- **Rolo de 2 colunas e saem metade das etiquetas, ou só a da esquerda:** escolha em **Tamanho / rolo** um rolo com 2 colunas, como **Produto 2 colunas**.
- **A etiqueta sai pequena, num canto:** a impressora é de 300 dpi. Os arquivos ZPL dos marketplaces são feitos para impressoras de 203 dpi e, numa de 300 dpi, saem com cerca de 2/3 do tamanho.

## Sai uma etiqueta em branco entre uma e outra

- **Calibre o sensor:** **Ferramentas → Calibrar**. Na maioria das vezes, resolve.
- Confira o [separador entre produtos](Separador-entre-produtos): com **Etiqueta em branco**, ele põe uma etiqueta vazia quando o produto muda. Isso é de propósito.
- Confira se o tamanho do rolo escolhido é igual ao do papel. Um rolo cadastrado mais alto que o papel faz a impressora pular uma etiqueta.

## A impressão está fraca, falhada ou o código de barras não lê

1. Suba a **Densidade** no painel da direita (de 8 para 10 ou 12) e imprima de novo.
2. Diminua a **Velocidade** (por exemplo, para 3 pol/s). Mais devagar, a impressão fica mais escura.
3. **Limpe a cabeça de impressão** com um cotonete e álcool isopropílico, com a impressora desligada e fria.
4. Confira o papel. Etiqueta térmica velha ou guardada no sol imprime fraco.

Veja [Velocidade e densidade](Configurar-a-impressora#velocidade-e-densidade).

Se a impressão sair **borrada ou manchada**, faça o contrário: baixe a densidade.

## Saiu em negativo (fundo preto, letras brancas)

Acontece com impressoras TSPL e EPL. Em **Configurações → Linguagem da impressora**, marque **Inverter preto/branco** e salve.

## O app avisa antes de imprimir

O app pede confirmação quando:

- vão sair **mais de 50 etiquetas**;
- a etiqueta tem **tamanho diferente do rolo** escolhido, **tamanhos misturados** ou **não diz o tamanho**;
- você manda **de novo a mesma impressão**.

São avisos para evitar desperdício de papel. Leia o aviso e confirme se estiver tudo certo.

## O app não abre

- **Windows, tela azul "O Windows protegeu o computador":** clique em **Mais informações** e depois em **Executar assim mesmo**.
- **macOS, "não pode ser aberto":** clique com o botão direito no app, escolha **Abrir** e confirme. Só precisa na primeira vez.
- **Linux:** confira se o `libwebkit2gtk-4.1` e o `libgtk-3` estão instalados.

## Sumiu uma etiqueta da Biblioteca

Restaure pela cópia de segurança, com **Trazer só o que falta**: nada que existe hoje é apagado. Veja [Cópia de segurança](Cópia-de-segurança#restaurar).

## O PDF do marketplace não converteu direito

Veja [PDF para etiqueta térmica](PDF-para-etiqueta-térmica). Na maioria das vezes, trocar o **Recorte** para a opção que corresponde à folha resolve.

## O celular não abre a página

Veja [Imprimir pelo celular](Imprimir-pelo-celular#não-abre-no-celular).

## Nada disso resolveu

[Relate o problema](Relatar-um-problema). Conte o modelo da impressora, o sistema e o que aparece na tela.
