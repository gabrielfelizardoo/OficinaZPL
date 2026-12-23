// OficinaZPL · textos da página do celular em português, inglês e espanhol.
// O idioma vem do navegador (navigator.languages). Sem correspondência, português.
// Nomes de etiquetas nunca passam por aqui.
//
// Mensagens do servidor (Go) ficam em português; as mais comuns são traduzidas
// aqui, pelo texto exato (SERVER) ou por padrão (PATTERNS).
(function (win) {
  "use strict";

  var TEXTS = {
    pt: {
      "title.index": "OficinaZPL · Impressão pela rede",
      "title.login": "OficinaZPL · Entrar",
      "app.heading": "OficinaZPL · Impressão pela rede",
      "login.label": "Digite o PIN mostrado no computador da impressora (Configurações › Servidor na rede local)",
      "login.submit": "Entrar",
      "printer.label": "Impressora:",
      "printer.none": "(nenhuma selecionada)",
      "search.label": "Buscar etiqueta",
      "search.placeholder": "Buscar etiqueta por nome ou tag",
      "labels.heading": "Etiquetas",
      "status.loading": "Carregando…",
      "status.one": "{n} etiqueta",
      "status.count": "{n} etiquetas",
      "search.refresh": "Atualizar",
      "logout.button": "Sair",
      "status.none": "Nenhuma etiqueta encontrada.",
      "status.empty": "A biblioteca está vazia.",
      "status.error": "Erro ao carregar: ",
      "upload.heading": "Enviar arquivo ZPL",
      "upload.hint": "Arquivos .zpl, .txt ou .prn são enviados para a impressora com o rolo, a posição e o tamanho escolhidos no painel do computador.",
      "upload.submit": "Enviar e imprimir",
      "sheet.close": "Fechar",
      "sheet.qty": "Quantidade",
      "sheet.minus": "Diminuir",
      "sheet.plus": "Aumentar",
      "sheet.start": "Número inicial",
      "sheet.digits": "Dígitos",
      "sheet.print": "Imprimir",
      "sheet.printing": "Imprimindo…",
      "msg.choose": "Escolha um arquivo.",
      "msg.qty": "A quantidade deve ser de 1 a 9999.",
      "msg.start": "Digite o número inicial.",
      "msg.connlost": "A conexão caiu. Confira se as etiquetas saíram antes de imprimir de novo.",
      "msg.sent": "Enviado.",
      "msg.printfail": "Falha ao imprimir.",
      "msg.sendfail": "Falha ao enviar.",
      "msg.expired": "Sessão expirada.",
      "msg.badresponse": "Resposta inválida do servidor."
    },
    en: {
      "title.index": "OficinaZPL · Printing over the network",
      "title.login": "OficinaZPL · Sign in",
      "app.heading": "OficinaZPL · Printing over the network",
      "login.label": "Enter the PIN shown on the printer computer (Settings › Local network server)",
      "login.submit": "Sign in",
      "printer.label": "Printer:",
      "printer.none": "(none selected)",
      "search.label": "Search label",
      "search.placeholder": "Search label by name or tag",
      "labels.heading": "Labels",
      "status.loading": "Loading…",
      "status.one": "{n} label",
      "status.count": "{n} labels",
      "search.refresh": "Refresh",
      "logout.button": "Sign out",
      "status.none": "No labels found.",
      "status.empty": "The library is empty.",
      "status.error": "Error loading: ",
      "upload.heading": "Send ZPL file",
      "upload.hint": "Files .zpl, .txt or .prn are sent to the printer with the roll, position and size set on the computer's panel.",
      "upload.submit": "Send and print",
      "sheet.close": "Close",
      "sheet.qty": "Quantity",
      "sheet.minus": "Decrease",
      "sheet.plus": "Increase",
      "sheet.start": "Start number",
      "sheet.digits": "Digits",
      "sheet.print": "Print",
      "sheet.printing": "Printing…",
      "msg.choose": "Choose a file.",
      "msg.qty": "Quantity must be from 1 to 9999.",
      "msg.start": "Type the start number.",
      "msg.connlost": "The connection dropped. Check whether the labels came out before printing again.",
      "msg.sent": "Sent.",
      "msg.printfail": "Printing failed.",
      "msg.sendfail": "Sending failed.",
      "msg.expired": "Session expired.",
      "msg.badresponse": "Invalid response from the server."
    },
    es: {
      "title.index": "OficinaZPL · Impresión por la red",
      "title.login": "OficinaZPL · Entrar",
      "app.heading": "OficinaZPL · Impresión por la red",
      "login.label": "Escriba el PIN que aparece en la computadora de la impresora (Configuración › Servidor en la red local)",
      "login.submit": "Entrar",
      "printer.label": "Impresora:",
      "printer.none": "(ninguna seleccionada)",
      "search.label": "Buscar etiqueta",
      "search.placeholder": "Buscar etiqueta por nombre o palabra clave",
      "labels.heading": "Etiquetas",
      "status.loading": "Cargando…",
      "status.one": "{n} etiqueta",
      "status.count": "{n} etiquetas",
      "search.refresh": "Actualizar",
      "logout.button": "Salir",
      "status.none": "No se encontró ninguna etiqueta.",
      "status.empty": "La biblioteca está vacía.",
      "status.error": "Error al cargar: ",
      "upload.heading": "Enviar archivo ZPL",
      "upload.hint": "Los archivos .zpl, .txt o .prn se envían a la impresora con el rollo, la posición y el tamaño elegidos en el panel de la computadora.",
      "upload.submit": "Enviar e imprimir",
      "sheet.close": "Cerrar",
      "sheet.qty": "Cantidad",
      "sheet.minus": "Disminuir",
      "sheet.plus": "Aumentar",
      "sheet.start": "Número inicial",
      "sheet.digits": "Dígitos",
      "sheet.print": "Imprimir",
      "sheet.printing": "Imprimiendo…",
      "msg.choose": "Elija un archivo.",
      "msg.qty": "La cantidad debe ser de 1 a 9999.",
      "msg.start": "Escriba el número inicial.",
      "msg.connlost": "Se cortó la conexión. Revise si las etiquetas salieron antes de volver a imprimir.",
      "msg.sent": "Enviado.",
      "msg.printfail": "No se pudo imprimir.",
      "msg.sendfail": "No se pudo enviar.",
      "msg.expired": "La sesión expiró.",
      "msg.badresponse": "Respuesta no válida del servidor."
    }
  };

  // Mensagens fixas do servidor, pelo texto exato em português.
  var SERVER = {
    "Escolha uma etiqueta.": { en: "Choose a label.", es: "Elija una etiqueta." },
    "Envie o pedido em JSON.": { en: "Send the request as JSON.", es: "Envíe el pedido en JSON." },
    "Pedido inválido.": { en: "Invalid request.", es: "Pedido no válido." },
    "Pedido grande demais.": { en: "Request too large.", es: "Pedido demasiado grande." },
    "Origem da requisição não permitida.": { en: "Request origin not allowed.", es: "Origen de la solicitud no permitido." },
    "A impressora está ocupada com outro pedido da rede. Tente de novo em alguns segundos.": {
      en: "The printer is busy with another request from the network. Try again in a few seconds.",
      es: "La impresora está ocupada con otro pedido de la red. Intente de nuevo en unos segundos."
    },
    "Só são aceitos arquivos .zpl, .txt ou .prn.": {
      en: "Only .zpl, .txt or .prn files are accepted.", es: "Solo se aceptan archivos .zpl, .txt o .prn."
    },
    "Escolha um arquivo para enviar.": { en: "Choose a file to send.", es: "Elija un archivo para enviar." },
    "Envio inválido.": { en: "Invalid upload.", es: "Envío no válido." },
    "O arquivo não parece ser ZPL (falta ^XA).": {
      en: "The file does not look like ZPL (^XA is missing).", es: "El archivo no parece ZPL (falta ^XA)."
    },
    "Não foi possível ler o arquivo.": { en: "Could not read the file.", es: "No se pudo leer el archivo." },
    "Arquivo grande demais (máximo 20 MB).": { en: "File too large (maximum 20 MB).", es: "Archivo demasiado grande (máximo 20 MB)." },
    "Variáveis demais.": { en: "Too many variables.", es: "Demasiadas variables." },
    "Nome de variável grande demais.": { en: "Variable name too long.", es: "Nombre de variable demasiado largo." },
    "Sessão expirada ou PIN necessário. Recarregue a página.": {
      en: "Session expired or PIN required. Reload the page.", es: "Sesión vencida o PIN necesario. Recargue la página."
    },
    "PIN incorreto.": { en: "Incorrect PIN.", es: "PIN incorrecto." },
    "Requisição inválida.": { en: "Invalid request.", es: "Solicitud no válida." },
    "Página não encontrada": { en: "Page not found", es: "Página no encontrada" }
  };

  function waitEn(s) {
    return s.replace(/^1 segundo$/, "1 second").replace(/(\d+) segundos$/, "$1 seconds")
      .replace(/^1 minuto$/, "1 minute").replace(/(\d+) minutos$/, "$1 minutes");
  }
  function waitEs(s) {
    return s.replace(/^1 segundo$/, "1 segundo").replace(/(\d+) segundos$/, "$1 segundos")
      .replace(/(\d+) minutos$/, "$1 minutos");
  }

  function sentToEn(m) { return m[1] + (m[1] === "1" ? " label sent to " : " labels sent to ") + m[2]; }
  function sentToEs(m) { return m[1] + (m[1] === "1" ? " etiqueta enviada a " : " etiquetas enviadas a ") + m[2]; }

  // Mensagens com números ou esperas: o texto em português é casado por padrão.
  var PATTERNS = [
    { re: /^A quantidade deve ser de 1 a (\d+)\.$/,
      en: function (m) { return "Quantity must be from 1 to " + m[1] + "."; },
      es: function (m) { return "La cantidad debe ser de 1 a " + m[1] + "."; } },
    { re: /^A numeração passaria de (\d+) dígitos\. Use um número inicial menor\.$/,
      en: function (m) { return "The numbering would go past " + m[1] + " digits. Use a smaller start number."; },
      es: function (m) { return "La numeración pasaría de " + m[1] + " dígitos. Use un número inicial menor."; } },
    { re: /^Os dígitos devem ser de 0 a (\d+)\.$/,
      en: function (m) { return "Digits must be from 0 to " + m[1] + "."; },
      es: function (m) { return "Los dígitos deben ser de 0 a " + m[1] + "."; } },
    { re: /^O valor de “(.*)” passa de (\d+) caracteres\.$/,
      en: function (m) { return "The value of “" + m[1] + "” is longer than " + m[2] + " characters."; },
      es: function (m) { return "El valor de “" + m[1] + "” supera los " + m[2] + " caracteres."; } },
    { re: /^Muitas etiquetas em pouco tempo pela rede \(o limite é (\d+) por minuto\)\. Aguarde (.+) e tente de novo\.$/,
      en: function (m) { return "Too many labels in a short time over the network (the limit is " + m[1] + " per minute). Wait " + waitEn(m[2]) + " and try again."; },
      es: function (m) { return "Demasiadas etiquetas en poco tiempo por la red (el límite es " + m[1] + " por minuto). Espere " + waitEs(m[2]) + " y vuelva a intentarlo."; } },
    { re: /^Muitas tentativas erradas\. Aguarde (.+) e tente de novo\.$/,
      en: function (m) { return "Too many wrong attempts. Wait " + waitEn(m[1]) + " and try again."; },
      es: function (m) { return "Demasiados intentos fallidos. Espere " + waitEs(m[1]) + " y vuelva a intentarlo."; } },
    { re: /^Muitas tentativas erradas na rede\. A entrada com PIN está pausada por (.+) para todos os aparelhos\. Quem já entrou continua usando\.$/,
      en: function (m) { return "Too many wrong attempts on the network. PIN sign-in is paused for " + waitEn(m[1]) + " on all devices. Devices already signed in keep working."; },
      es: function (m) { return "Demasiados intentos fallidos en la red. El ingreso con PIN está pausado por " + waitEs(m[1]) + " en todos los dispositivos. Los que ya entraron siguen usándolo."; } },
    { re: /^Pela rede saem no máximo (\d+) etiquetas por pedido; este pede (\d+)\.$/,
      en: function (m) { return "Up to " + m[1] + " labels per request can be sent over the network; this one asks for " + m[2] + "."; },
      es: function (m) { return "Por la red salen como máximo " + m[1] + " etiquetas por pedido; este pide " + m[2] + "."; } },
    // Contagem enviada: o servidor escreve "etiquetas enviadas" (antes escrevia "etiqueta(s) enviada(s)").
    { re: /^(\d+) etiqueta\(s\) enviada\(s\) para (.*)$/, en: sentToEn, es: sentToEs },
    { re: /^(\d+) etiquetas? enviadas? para (.*)$/, en: sentToEn, es: sentToEs },
    { re: /^Não foi possível imprimir: (.*)$/,
      en: function (m) { return "Could not print: " + m[1]; },
      es: function (m) { return "No se pudo imprimir: " + m[1]; } }
  ];

  function lang() {
    var list = (win.navigator && win.navigator.languages && win.navigator.languages.length) ?
      win.navigator.languages : [(win.navigator && win.navigator.language) || "pt"];
    for (var i = 0; i < list.length; i++) {
      var code = String(list[i] || "").slice(0, 2).toLowerCase();
      if (TEXTS[code]) return code;
    }
    return "pt";
  }

  var current = lang();

  function t(key, vars) {
    var s = (TEXTS[current][key] !== undefined) ? TEXTS[current][key] : TEXTS.pt[key];
    if (vars) {
      for (var k in vars) s = s.split("{" + k + "}").join(String(vars[k]));
    }
    return s;
  }

  // serverText devolve a mensagem do servidor no idioma da página.
  function serverText(msg) {
    if (current === "pt" || typeof msg !== "string") return msg;
    var exact = SERVER[msg];
    if (exact && exact[current]) return exact[current];
    for (var i = 0; i < PATTERNS.length; i++) {
      var m = PATTERNS[i].re.exec(msg);
      if (m && PATTERNS[i][current]) return PATTERNS[i][current](m);
    }
    return msg;
  }

  // apply troca os textos marcados com data-i18n (conteúdo) e
  // data-i18n-attr="atributo:chave;atributo:chave" (atributos), e traduz o erro
  // do servidor marcado com data-i18n-server.
  function apply(root) {
    if (!root || !root.querySelectorAll) return;
    var nodes = root.querySelectorAll("[data-i18n]");
    for (var i = 0; i < nodes.length; i++) nodes[i].textContent = t(nodes[i].getAttribute("data-i18n"));
    nodes = root.querySelectorAll("[data-i18n-attr]");
    for (var j = 0; j < nodes.length; j++) {
      var pairs = nodes[j].getAttribute("data-i18n-attr").split(";");
      for (var p = 0; p < pairs.length; p++) {
        var pair = pairs[p].split(":");
        nodes[j].setAttribute(pair[0], t(pair[1]));
      }
    }
    nodes = root.querySelectorAll("[data-i18n-server]");
    for (var k = 0; k < nodes.length; k++) nodes[k].textContent = serverText(nodes[k].textContent);
  }

  win.OZI18n = {
    lang: function () { return current; },
    t: t,
    serverText: serverText,
    apply: apply,
    texts: TEXTS // para conferência (teste)
  };

  if (typeof document !== "undefined") {
    if (current !== "pt") document.documentElement.lang = current;
    else document.documentElement.lang = "pt-BR";
    apply(document);
  }
})(typeof window !== "undefined" ? window : globalThis);
