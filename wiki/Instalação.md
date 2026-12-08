# Instalação

A OficinaZPL é grátis. Baixe sempre pela [página do projeto](https://gabrielfelizardoo.github.io/OficinaZPL/) ou pela página de [versões no GitHub](https://github.com/gabrielfelizardoo/OficinaZPL/releases/latest). O instalador tem cerca de 10 a 15 MB.

| Sistema | Arquivo |
|---|---|
| Windows 10 e 11 | `OficinaZPL-windows-amd64-installer.exe` (instalador) ou `OficinaZPL-windows-amd64-portatil.zip` (portátil, sem instalar) |
| macOS 11 ou mais novo (Intel e Apple Silicon) | `OficinaZPL-macos-universal.zip` |
| Linux (Ubuntu 22.04+, Debian 12+, Mint) | `OficinaZPL-linux-amd64.tar.gz` |

> O app não tem assinatura paga da Microsoft nem da Apple. Por isso, **na primeira vez** o sistema mostra um aviso. Os passos abaixo explicam como passar por ele. Depois disso o app abre normalmente e se atualiza sozinho.

## Windows

1. Baixe e abra o **instalador** (`…-installer.exe`).
2. Se aparecer a tela azul "O Windows protegeu o computador", clique em **Mais informações** e depois em **Executar assim mesmo**.
3. Siga o instalador. O atalho fica no menu Iniciar.

**Versão portátil:** descompacte o `.zip` numa pasta onde você possa gravar (por exemplo, Documentos) e abra o `OficinaZPL.exe`. Ela não precisa de instalação nem de administrador. Para que as [atualizações](Atualizações) funcionem, a pasta precisa permitir gravação.

### A impressora no Windows

A OficinaZPL manda a etiqueta **direto para a impressora**, sem o driver mexer nela. Por isso:

- A impressora precisa estar instalada no Windows (aparecer em Impressoras e scanners).
- **Qualquer driver serve**, até o "Genérico / Somente Texto". O driver do fabricante também funciona.

## macOS

1. Baixe o `.zip` e abra (ele descompacta sozinho).
2. Arraste o **OficinaZPL** para a pasta **Aplicativos**.
3. Na primeira vez, clique com o **botão direito** no app e escolha **Abrir**. Confirme em **Abrir** de novo.

Abra sempre pela pasta Aplicativos. Se abrir direto da pasta Downloads, o macOS isola o app e ele não consegue se atualizar sozinho.

### A impressora no Mac

A impressora precisa ter uma fila no sistema (Ajustes do Sistema → Impressoras e Scanners). Pode ser a do driver do fabricante. Se a etiqueta sair com letras estranhas ou não sair, veja [Problemas comuns](Problemas-comuns#sai-um-monte-de-texto-ou-símbolos-em-vez-da-etiqueta).

## Linux

1. Baixe e descompacte o `.tar.gz`.
2. Dentro da pasta, rode `./instalar.sh`. Ele instala só para o seu usuário, sem pedir senha de administrador.
3. Procure **OficinaZPL** no menu de aplicativos.

O app usa o `libwebkit2gtk-4.1` e o `libgtk-3`, que já vêm na maioria das distribuições com interface gráfica.

### A impressora no Linux

A impressora precisa de uma fila no CUPS. Pode ser a do driver do fabricante ou uma fila "crua" (raw), que entrega a etiqueta sem mudar nada:

```bash
lpinfo -v                      # mostra o endereço usb:// da impressora
sudo lpadmin -p Etiquetas -E -v usb://SUA/IMPRESSORA -m raw
```

Troque `usb://SUA/IMPRESSORA` pelo endereço que o `lpinfo -v` mostrou. A fila vai aparecer como "Etiquetas" na OficinaZPL.

## Impressora de rede (qualquer sistema)

Se a impressora tem cabo de rede ou Wi-Fi e um IP, ela pode receber as etiquetas **sem instalar driver nenhum**. Veja [Configurar a impressora](Configurar-a-impressora#impressoras-de-rede).

## Depois de instalar

Siga os [Primeiros passos](Primeiros-passos) para conhecer a tela e imprimir a primeira etiqueta.
