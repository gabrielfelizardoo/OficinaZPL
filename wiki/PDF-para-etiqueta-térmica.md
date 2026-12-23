# PDF para etiqueta térmica

Shopee, Amazon, Magalu, Correios, Melhor Envio e outros entregam as etiquetas em **PDF**, muitas vezes várias numa folha A4. A OficinaZPL encontra cada etiqueta da folha e converte para o tamanho do rolo da térmica, normalmente 10 x 15.

## Converter

1. Na aba **Arquivos**, arraste o PDF para a janela ou clique em **Escolher arquivos…**.
2. Abre a janela **Converter PDF para etiqueta térmica**, com as páginas desenhadas e cada recorte numerado.
3. Escolha as opções (veja abaixo) e **confira os recortes**. Embaixo aparece quantas etiquetas serão criadas.
4. Clique em **Converter**.

As etiquetas convertidas aparecem na aba Arquivos como um arquivo novo, com "(PDF)" no fim do nome. Daí em diante é igual a qualquer arquivo: escolha o que imprimir e clique em **Imprimir**. Veja [Abrir e imprimir arquivos](Abrir-e-imprimir-arquivos).

## As opções

**Tamanho da etiqueta:** o tamanho do rolo onde a etiqueta vai sair.

- Envio 100 x 150 mm (10 x 15)
- 100 x 100 mm
- 100 x 50 mm
- 60 x 40 mm
- Personalizado… (você digita largura e altura em mm)

**Recorte:** como achar as etiquetas na página.

| Opção | Quando usar |
|---|---|
| **Encontrar as etiquetas automaticamente** | Quase sempre. O app procura as faixas brancas entre as etiquetas e acha 1, 2, 4, 6 ou mais por página. |
| **Página inteira = 1 etiqueta** | O PDF já tem uma etiqueta por página. |
| **2 por folha (uma em cima da outra)** | Duas etiquetas empilhadas na folha. |
| **2 por folha (lado a lado)** | Duas etiquetas lado a lado. |
| **4 por folha (2 x 2)** | Quatro etiquetas em grade. |

Se o automático errar (cortar uma etiqueta ao meio, por exemplo), troque para a opção que corresponde à sua folha.

**Girar para caber melhor:** gira a etiqueta quando ela está deitada na folha e o rolo está em pé (ou o contrário). Deixe ligado.

**Pontilhar fotos/logos:** transforma tons de cinza em pontinhos, o que melhora fotos e logos. **Deixe desligado** para etiquetas com código de barras: o pontilhado pode atrapalhar a leitura.

## Dicas

- O app lê até 200 páginas por PDF. Se o arquivo tiver mais, a janela avisa e só as 200 primeiras entram. Para PDFs maiores, divida o arquivo antes.
- Tudo acontece no computador: o PDF não é enviado para lugar nenhum.
- Se o código de barras sair fraco, aumente a **Densidade** no painel da direita. Veja [Configurar a impressora](Configurar-a-impressora#velocidade-e-densidade).
- A conversão gera uma imagem de cada etiqueta, em alta resolução, ajustada aos 203 dpi da térmica.

## Veja também

- [Pasta monitorada](Pasta-monitorada): PDFs de lista de separação ou DANFE que vêm dentro de um `.zip` podem sair sozinhos numa impressora comum.
- [Exportar PDF e salvar ZPL](Exportar-PDF-e-salvar-ZPL): o caminho contrário, de etiqueta para PDF.
