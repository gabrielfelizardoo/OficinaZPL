# Perguntas frequentes

## Sobre o app

### A OficinaZPL é paga?

Não. É gratuita e de código aberto, sob a licença GPL v3. Não tem versão paga, anúncio ou limite de etiquetas.

### Precisa de internet?

Não. Abrir, ver, converter e imprimir etiquetas funciona sem internet. O app só usa a internet para procurar [atualizações](Atualizações), e isso pode ser desligado.

### Minhas etiquetas são enviadas para algum lugar?

Não. Tudo acontece no seu computador. Não há conta, servidor ou coleta de dados. Os PDFs convertidos e as planilhas também não saem do computador.

### Funciona no Mac e no Linux?

Sim. Há versões para Windows, macOS e Linux. Veja [Instalação](Instalação).

### Tem em inglês ou espanhol?

Sim. Em **Configurações → Idioma e aparência**, escolha Português (Brasil), English ou Español. Lá também dá para escolher o tema claro ou escuro.

### Dá para usar em mais de um computador?

Sim. Instale em cada um. Para levar a Biblioteca, use **Exportar…** e **Importar…** na Biblioteca, ou restaure uma [cópia de segurança](Cópia-de-segurança#restaurar-de-outro-lugar). Com a segunda pasta das cópias numa nuvem (Google Drive, OneDrive, Dropbox), fica fácil passar de um computador para outro.

### Como desinstalar?

- **Windows:** Configurações → Aplicativos → OficinaZPL → Desinstalar. Na versão portátil, apague a pasta.
- **macOS:** arraste a OficinaZPL da pasta Aplicativos para o Lixo.
- **Linux:** apague `~/.local/bin/OficinaZPL`, `~/.local/share/applications/oficinazpl.desktop` e `~/.local/share/icons/hicolor/256x256/apps/oficinazpl.png`.

Os seus dados (Biblioteca, preferências e cópias) ficam numa pasta separada e não são apagados. Para apagar também, veja onde eles ficam em [Cópia de segurança](Cópia-de-segurança#onde-ficam-os-dados).

## Impressoras

### Quais impressoras funcionam?

- **Impressoras ZPL**, como Zebra, Elgin L42 e a maioria das térmicas de etiqueta. É o caso mais comum.
- **Impressoras TSPL** (TSC e muitas chinesas) e **EPL** (Zebras antigas): o app converte cada etiqueta em imagem.
- **Qualquer impressora com driver**, pela opção **PDF / driver do sistema**.

Veja [Configurar a impressora](Configurar-a-impressora).

### Preciso instalar driver?

- **Windows:** a impressora precisa estar instalada, mas qualquer driver serve, até o "Genérico / Somente Texto".
- **Impressora de rede com IP:** não precisa de driver. Adicione pelo IP no app.
- **macOS e Linux:** a impressora precisa de uma fila no sistema. Veja [Instalação](Instalação).

### Dá para imprimir numa impressora comum, de papel A4?

Sim. Em **Exportar PDF**, escolha **Várias por folha A4 (com linhas de corte)** e imprima o PDF como qualquer documento. Bom para folha adesiva. Veja [Exportar PDF e salvar ZPL](Exportar-PDF-e-salvar-ZPL).

### Uso duas impressoras. Preciso calibrar de novo ao trocar?

Não. A calibração fica guardada **por impressora e por rolo**. Calibre cada uma uma vez. Veja [Tamanhos e calibração](Tamanhos-e-calibração).

## Arquivos e etiquetas

### Funciona com as etiquetas do Mercado Livre, Shopee, Amazon…?

Sim.

- O Mercado Livre e muitos ERPs entregam as etiquetas em **ZPL** (arquivos `.zpl`, `.txt` ou `.zip`): abra direto na aba Arquivos. Veja [Abrir e imprimir arquivos](Abrir-e-imprimir-arquivos).
- Shopee, Amazon, Magalu, Correios, Melhor Envio e outros entregam em **PDF**: o app converte para a térmica. Veja [PDF para etiqueta térmica](PDF-para-etiqueta-térmica).

### Qual o tamanho da etiqueta de envio?

A etiqueta de envio padrão é **10 x 15 cm** (100 x 150 mm). No app, o rolo se chama **Envio**.

### Tem limite de etiquetas por arquivo?

Não há limite fixo. Arquivos com milhares de etiquetas abrem e imprimem normalmente. Para PDF, o limite é de 200 páginas por arquivo. Para planilhas, 50.000 linhas.

### Às vezes o app pede confirmação antes de imprimir. Por quê?

A janela mostra a impressora, o rolo e a quantidade. Ela aparece quando vão sair mais de 50 etiquetas, quando o tamanho da etiqueta não bate com o rolo, ou quando você manda de novo a mesma impressão. É para não gastar papel à toa. Nos outros casos, a etiqueta sai direto. Veja [Problemas comuns](Problemas-comuns#o-app-avisa-antes-de-imprimir).

### Dá para imprimir só algumas etiquetas do arquivo?

Sim. Clique nas etiquetas que quer, use Shift para marcar um intervalo, ou digite `1-5, 8, 10-12`. Veja [Abrir e imprimir arquivos](Abrir-e-imprimir-arquivos#escolher-o-que-imprimir).

### Dá para mudar o texto de uma etiqueta que veio do sistema?

Sim, depois de salvar a etiqueta na [Biblioteca](Biblioteca#editar-uma-etiqueta): o lápis abre os textos para editar, com prévia. Códigos de barras e QR codes ficam travados, para não estragar o que o sistema gerou.

### Dá para criar etiquetas do zero, com código de barras?

Sim, no [Criador de etiquetas](Criador-de-etiquetas). Para muitos produtos de uma vez, use [Imprimir de planilha](Imprimir-de-planilha).

## Automação

### Dá para o app imprimir sozinho, sem ninguém clicar?

Sim, de três jeitos:

- [Pasta monitorada](Pasta-monitorada): o ERP salva o arquivo numa pasta e ele sai sozinho;
- [Integração com sites](Integração-com-sites): o sistema web manda a etiqueta direto;
- [Modo estação](Modo-estação): o operador só bipa o código do produto.

### Dá para imprimir do celular?

Sim, com o servidor na rede local. Veja [Imprimir pelo celular](Imprimir-pelo-celular).
