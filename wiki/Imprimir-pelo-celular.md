# Imprimir pelo celular

Com o servidor na rede local, qualquer celular, tablet ou outro computador **da mesma rede** imprime etiquetas da [Biblioteca](Biblioteca) pela impressora ligada a este computador. Não precisa instalar nada no celular: basta o navegador.

Útil para imprimir do estoque, do balcão ou de outro computador da loja, sem ir até a impressora.

## Ligar o servidor

1. Abra a aba **Configurações** e vá até **Servidor na rede local**.
2. Se quiser, escolha um **PIN de acesso**, de 4 a 8 números. Recomendado: sem PIN, qualquer pessoa na rede pode imprimir.
3. Marque **Ligar servidor**.
4. Aparecem um **QR code** e os endereços para abrir no celular, como `http://192.168.0.10:8787`.

![O servidor ligado, com o QR code e o endereço para abrir no celular](https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/servidor-na-rede.png)

Na primeira vez, o Windows ou o macOS pode perguntar se a OficinaZPL pode receber conexões da rede. Permita, pelo menos na rede privada (a da loja ou de casa).

A escolha fica guardada: ao abrir o app, o servidor volta a ligar sozinho.

## Abrir no celular

1. Conecte o celular no **mesmo Wi-Fi** do computador.
2. Aponte a câmera para o QR code, ou digite o endereço no navegador.
3. Se você escolheu um PIN, digite o PIN e toque em **Entrar**. O celular fica conectado por 12 horas.

<img src="https://raw.githubusercontent.com/wiki/gabrielfelizardoo/OficinaZPL/imagens/celular.png" width="300" alt="A página no celular, com a busca e a lista de etiquetas da biblioteca">

Dica: salve a página na tela inicial do celular, pelo menu do navegador, para abrir com um toque.

## Imprimir uma etiqueta da Biblioteca

1. Ache a etiqueta: role a lista ou use **Buscar etiqueta por nome ou tag**.
2. Toque na etiqueta.
3. Escolha a **Quantidade**.
4. Se a etiqueta tem [variáveis](Variáveis), preencha os valores (lote, por exemplo). Se ela usa numeração, confira o **Número inicial** e os **Dígitos**. O número inicial já vem continuando de onde parou.
5. Toque em **Imprimir**.

A etiqueta sai na impressora escolhida no computador, que aparece no alto da página ("Impressora: …"), com o rolo e os ajustes do painel da direita.

## Enviar um arquivo ZPL

Em **Enviar arquivo ZPL**, escolha um arquivo `.zpl`, `.txt` ou `.prn` do celular e toque em **Enviar e imprimir**. Todas as etiquetas do arquivo saem na hora, com o rolo, o ajuste de posição, a velocidade e a densidade escolhidos no computador. O [separador entre produtos](Separador-entre-produtos) não entra. Tamanho máximo: 20 MB.

Para escolher só algumas etiquetas do arquivo, abra o arquivo no computador, pela aba **Arquivos**.

## Segurança

- **Use PIN.** Sem PIN, qualquer aparelho na mesma rede pode imprimir.
- Depois de 5 PINs errados, o app bloqueia novas tentativas por um tempo ("Muitas tentativas erradas. Aguarde … segundos").
- A conexão **não é criptografada**. Use só na rede da loja ou de casa, nunca em Wi-Fi público.
- O servidor é feito para a rede local. Não libere a porta dele no roteador para a internet.
- Para desligar, desmarque **Ligar servidor**.

## Não abre no celular?

- **Confira o Wi-Fi.** O celular precisa estar na mesma rede do computador. Redes de visitante costumam isolar os aparelhos.
- **Firewall.** Se você negou a permissão na primeira vez, libere a OficinaZPL no firewall do Windows (Painel de Controle → Firewall do Windows Defender → Permitir um aplicativo) ou do macOS (Ajustes do Sistema → Rede → Firewall).
- **Endereço mudou.** O endereço usa o IP do computador, que pode mudar ao reiniciar o roteador. Abra a aba Configurações e use o endereço novo.
- **Porta em uso.** Se outro programa usa a porta 8787, troque o número em **Porta** (por exemplo, 8788) e ligue de novo.
- **"PIN incorreto"**: o PIN é o que está no campo **PIN de acesso** do computador.
