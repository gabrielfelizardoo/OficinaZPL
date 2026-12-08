# Tamanhos e calibração

Nesta aba você cadastra **os rolos que usa** e acerta **a posição de impressão** de cada impressora. Faça isso uma vez. O ajuste fica guardado para aquela impressora **com aquele rolo**: trocar de impressora ou de rolo não desalinha os outros.

![A aba Tamanhos e calibração com o rolo de 2 colunas escolhido](https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/tamanhos-e-calibracao.png)

## Seus rolos

O app já vem com três rolos:

| Rolo | Medidas |
|---|---|
| **Envio** | 100 x 150 mm (10 x 15), 1 coluna |
| **Produto 2 colunas** | 40 x 25 mm, 2 colunas |
| **Produto 1 coluna** | 40 x 25 mm, 1 coluna |

Dá para renomear, mudar as medidas ou apagar qualquer um, inclusive esses. Os rolos aparecem na caixa **Tamanho / rolo**, no painel da direita.

### Cadastrar um rolo

1. Clique em **+ Novo rolo**.
2. Pegue uma régua e meça no rolo:
   - **Nome:** como você chama o rolo, por exemplo "Gôndola 30 x 20".
   - **Largura de cada etiqueta (mm)** e **Altura (mm)**: de uma etiqueta só, não do rolo inteiro.
   - **Colunas:** quantas etiquetas há lado a lado (1 a 4).
   - **Vão entre colunas (mm):** o espaço entre uma etiqueta e a do lado. Só vale com 2 colunas ou mais.
   - **Vão entre linhas (mm):** o espaço entre uma etiqueta e a de baixo. As impressoras TSPL e EPL usam essa medida para a etiqueta não ir "subindo" aos poucos.
3. Confira o desenho do rolo, que muda enquanto você digita.
4. Clique em **Salvar rolo**.

Para apagar, escolha o rolo e clique em **Apagar rolo**. As calibrações dele também são apagadas. As etiquetas da [Biblioteca](Biblioteca) não mudam.

## Calibrar a posição

Use quando a etiqueta sai **cortada de um lado**, **mais para cima** ou **mais para baixo** do que devia.

![A calibração com a etiqueta de teste de 2 colunas e os botões de ajuste](https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/calibracao.png)

1. Coloque o rolo na impressora e calibre o sensor (veja [Medir o rolo](#medir-o-rolo) abaixo).
2. Em **Seus rolos**, escolha o rolo.
3. Em **Calibração das impressoras com este rolo**, clique na impressora. A tabela mostra o ajuste atual de cada uma e a linguagem dela (ZPL, TSPL…).
4. Clique em **Imprimir etiqueta de teste**. Sai uma moldura com régua na borda: cada risquinho vale 1 mm. A prévia ao lado mostra como ela deve sair.
5. Compare com a prévia:
   - Moldura cortada **à direita**? Clique em ◀ para mover para a esquerda.
   - Cortada **à esquerda**? Clique em ▶.
   - Cortada **embaixo**? Clique em ▲ para subir.
   - Cortada **em cima**? Clique em ▼ para descer.

   Cada clique move 0,5 mm. Conte os risquinhos da régua para saber quanto falta.
6. Imprima o teste de novo. Repita até a moldura caber inteira.

O ajuste vai de 15 mm para um lado até 15 mm para o outro. **Zerar** volta para "sem ajuste".

O ajuste é usado sempre que aquela impressora imprime com aquele rolo escolhido em **Tamanho / rolo**, no painel da direita: arquivos, Biblioteca, Criador, Estação, planilha, pasta monitorada e celular.

### Medir o rolo

**Medir rolo (sensor da impressora)** manda a impressora puxar algumas etiquetas para medir o tamanho e o vão do papel. Faça isso sempre que trocar de rolo, antes de ajustar a posição. É o mesmo que o botão **Calibrar** do painel da direita, ou segurar o botão FEED da impressora até a luz piscar.

## O painel "Ajuste de posição"

No painel da direita da aba Arquivos, **Ajuste de posição** mostra a impressora e o rolo escolhidos agora e o ajuste guardado para eles, por exemplo "Elgin_L42DT + Produto 2 colunas · 1 mm para a direita". O link **Calibrar…** abre esta aba já no rolo certo.

Com **Tamanho / rolo** em "Usar o do arquivo (automático)", não há rolo escolhido e o link pede para escolher um rolo primeiro.

## Quando usar "automático" e quando escolher o rolo

- **Usar o do arquivo (automático):** para arquivos que já dizem o tamanho da etiqueta, como os de envio do Mercado Livre.
- **Escolher o rolo:** quando o arquivo não diz o tamanho (aparece o aviso **sem tamanho no arquivo**), quando o rolo tem 2 ou mais colunas, ou quando você quer usar o ajuste de posição daquele rolo.

Se o tamanho que vem no arquivo for diferente do rolo escolhido, o app avisa antes de imprimir.

## Veja também

- [Configurar a impressora](Configurar-a-impressora): linguagem, velocidade e densidade
- [Problemas comuns](Problemas-comuns#a-etiqueta-sai-cortada-ou-deslocada)
