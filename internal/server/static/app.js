// OficinaZPL · impressão pela rede.
// Todo texto vindo da biblioteca é inserido com textContent (nunca innerHTML).
// Os textos da página vêm de i18n.js (window.OZI18n), carregado antes deste arquivo.
(function () {
  "use strict";

  var T = window.OZI18n;
  var $ = function (id) { return document.getElementById(id); };
  var current = null;
  var toastTimer = 0;
  var searchTimer = 0;
  var searchSeq = 0;
  var lastFocus = null;   // botão que abriu a folha; o foco volta para ele
  var seqTouched = false; // a pessoa mexeu no número inicial?

  function el(tag, cls, text) {
    var e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text != null) e.textContent = text;
    return e;
  }

  // "rede:Nome" é como o computador chama a impressora de rede: a página mostra só "Nome".
  function cleanName(s) { return String(s || "").replace(/rede:(?=\S)/g, ""); }

  // Erro de rede (a conexão caiu no meio): api() marca o erro com network.
  function networkFailed(e) { return !!(e && e.network); }

  function toast(msg, ok) {
    // Com a folha aberta, o aviso fica dentro dela: o toast cobriria o botão Imprimir.
    if (!$("sheet").hidden) { showSheetMsg(msg, ok); return; }
    var t = $("toast");
    t.textContent = msg;
    t.className = ok ? "toast" : "toast err";
    t.hidden = false;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(hideToast, ok ? 4000 : 7000);
  }

  function hideToast() { $("toast").hidden = true; }

  function showSheetMsg(msg, ok) {
    var m = $("sheet-msg");
    m.textContent = msg;
    m.className = ok ? "sheet-msg ok" : "sheet-msg";
    m.setAttribute("role", ok ? "status" : "alert");
    m.hidden = false;
  }

  function clearSheetMsg() {
    var m = $("sheet-msg");
    m.hidden = true;
    m.textContent = "";
  }

  function api(url, opts) {
    opts = opts || {};
    opts.credentials = "same-origin";
    return fetch(url, opts).catch(function () {
      var err = new Error("network");
      err.network = true;
      throw err;
    }).then(function (r) {
      if (r.status === 401) {
        location.reload(); // sessão expirou: volta para a tela de PIN
        throw new Error(T.t("msg.expired"));
      }
      return r.json().catch(function () { return { ok: false, message: T.t("msg.badresponse") }; })
        .then(function (body) { return { status: r.status, body: body }; });
    });
  }

  // Sair: o servidor apaga a sessão; a página volta para a tela do PIN.
  function logout() {
    fetch("/logout", { method: "POST", credentials: "same-origin" })
      .catch(function () { /* sem rede: a sessão expira sozinha */ })
      .then(function () { location.replace("/"); });
  }

  // Atualizar: recarrega as etiquetas e a impressora atual.
  function refresh() {
    loadInfo();
    loadItems();
  }

  // Mostra a impressora atual (pode ter sido trocada no computador).
  function loadInfo() {
    return api("/api/info").then(function (res) {
      var name = res.body && res.body.printer;
      $("printer").textContent = name ? cleanName(name) : T.t("printer.none");
    }).catch(function () {});
  }

  function loadItems() {
    var q = $("search").value.trim();
    var mySeq = ++searchSeq;
    $("status").textContent = T.t("status.loading");
    api("/api/items?q=" + encodeURIComponent(q)).then(function (res) {
      if (mySeq !== searchSeq) return;
      var items = Array.isArray(res.body) ? res.body : [];
      render(items);
      $("status").textContent = items.length ? T.t(items.length === 1 ? "status.one" : "status.count", { n: items.length }) :
        (q ? T.t("status.none") : T.t("status.empty"));
    }).catch(function (e) {
      if (mySeq === searchSeq) $("status").textContent = T.t("status.error") + e.message;
    });
  }

  function render(items) {
    var list = $("list");
    list.replaceChildren();
    items.forEach(function (it) {
      var li = el("li");
      var b = el("button", "item");
      b.type = "button";
      var img = el("img");
      img.alt = "";
      img.loading = "lazy";
      img.src = "/api/thumb?w=240&id=" + encodeURIComponent(it.id);
      var info = el("span");
      info.appendChild(el("span", "name", it.name));
      if (it.tags && it.tags.length) {
        var tags = el("span", "tags");
        it.tags.forEach(function (t) { tags.appendChild(el("span", "tag", t)); });
        info.appendChild(tags);
      }
      b.appendChild(img);
      b.appendChild(info);
      b.addEventListener("click", function () { openSheet(it, b); });
      li.appendChild(b);
      list.appendChild(li);
    });
  }

  function openSheet(it, button) {
    lastFocus = button; // no iPhone, tocar num botão não dá foco a ele
    loadInfo(); // confere a impressora atual, sem fazer a pessoa esperar a rede
    buildSheet(it);
  }

  function buildSheet(it) {
    current = it;
    seqTouched = false;
    clearSheetMsg();
    $("sheet-title").textContent = it.name;
    $("sheet-size").textContent = it.widthMM && it.heightMM ?
      fmt(it.widthMM) + " × " + fmt(it.heightMM) + " mm" : "";
    $("qty").value = "1";

    var vars = $("vars");
    vars.replaceChildren();
    (it.vars || []).forEach(function (name, i) {
      var id = "var-" + i;
      var lab = el("label", null, name);
      lab.htmlFor = id;
      var inp = el("input");
      inp.type = "text";
      inp.id = id;
      inp.dataset.var = name;
      inp.maxLength = 256; // o servidor recusa valores maiores
      inp.autocomplete = "off";
      vars.appendChild(lab);
      vars.appendChild(inp);
    });

    $("seq").hidden = !it.usesSeq;
    if (it.usesSeq) {
      // Sem mexer no número, a página não manda número: o computador escolhe o próximo
      // na hora de imprimir (outro aparelho pode ter impresso nesse meio-tempo).
      $("seq-start").value = String((it.lastSeq || 0) + 1);
      $("seq-digits").value = "3";
    }
    $("sheet").hidden = false;
    $("qty").focus();
  }

  function closeSheet() {
    $("sheet").hidden = true;
    clearSheetMsg();
    current = null;
    var back = lastFocus && document.body.contains(lastFocus) ? lastFocus : $("search");
    lastFocus = null;
    if (back && back.focus) back.focus();
  }

  // Foco preso na folha aberta: Tab e Shift+Tab não saem dela.
  function focusables() {
    return Array.prototype.filter.call(
      $("print-form").querySelectorAll("button, input, select, textarea"),
      function (x) { return !x.disabled && x.closest("[hidden]") === null; });
  }

  function trapFocus(e) {
    var f = focusables();
    if (!f.length) return;
    var first = f[0], last = f[f.length - 1];
    var inside = $("print-form").contains(document.activeElement);
    if (!inside) {
      e.preventDefault();
      first.focus();
    } else if (e.shiftKey && document.activeElement === first) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && document.activeElement === last) {
      e.preventDefault();
      first.focus();
    }
  }

  // Ao tocar num campo numérico, o número inteiro fica selecionado: digitar 5 dá 5.
  function selectOnFocus(e) {
    var input = e.target;
    // No iPhone a seleção feita durante o toque some: adia um instante.
    setTimeout(function () {
      try { input.select(); input.setSelectionRange(0, 99); } catch (err) { /* campo sem seleção */ }
    }, 0);
  }

  function fmt(n) { return String(Math.round(n * 10) / 10).replace(".", ","); }

  function clampQty(v) {
    v = parseInt(v, 10);
    if (isNaN(v) || v < 1) v = 1;
    if (v > 9999) v = 9999;
    return v;
  }

  function stepQty(d) {
    clearSheetMsg();
    $("qty").value = String(clampQty(clampQty($("qty").value) + d));
  }

  function submitPrint(ev) {
    ev.preventDefault();
    if (!current) return;
    var raw = $("qty").value.trim();
    var qty = /^[0-9]+$/.test(raw) ? parseInt(raw, 10) : NaN;
    if (isNaN(qty) || qty < 1 || qty > 9999) {
      toast(T.t("msg.qty"), false);
      return;
    }
    var req = { id: current.id, quantity: qty, vars: {} };
    Array.prototype.forEach.call($("vars").querySelectorAll("input"), function (inp) {
      req.vars[inp.dataset.var] = inp.value;
    });
    var usedSeq = !!current.usesSeq;
    if (usedSeq) {
      if (seqTouched) {
        // Número digitado: vale também o 0. seqSet diz que a página o mandou de propósito.
        var n = parseInt($("seq-start").value, 10);
        if (isNaN(n)) {
          toast(T.t("msg.start"), false);
          return;
        }
        req.seqStart = n;
        req.seqSet = true;
      } else {
        req.seqStart = null; // continuar de onde parou (decidido no computador)
      }
      req.seqDigits = parseInt($("seq-digits").value, 10) || 0;
    }
    var btn = $("print-btn");
    btn.disabled = true;
    btn.textContent = T.t("sheet.printing");
    api("/api/print", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(req)
    }).then(function (res) {
      var ok = res.body && res.body.ok;
      var msg = cleanName((res.body && res.body.message) || (ok ? T.t("msg.sent") : T.t("msg.printfail")));
      if (ok) {
        closeSheet();
        toast(T.serverText(msg), true);
        if (usedSeq) loadItems(); // atualiza o último número da sequência
      } else {
        toast(T.serverText(msg), false);
      }
      loadInfo();
    }).catch(function (e) {
      toast(networkFailed(e) ? T.t("msg.connlost") : e.message, false);
    }).then(function () {
      btn.disabled = false;
      btn.textContent = T.t("sheet.print");
    });
  }

  function submitUpload(ev) {
    ev.preventDefault();
    var file = $("upload-file").files[0];
    if (!file) { toast(T.t("msg.choose"), false); return; }
    var fd = new FormData();
    fd.append("file", file, file.name);
    var btn = ev.target.querySelector("button");
    btn.disabled = true;
    api("/api/upload", { method: "POST", body: fd }).then(function (res) {
      var ok = res.body && res.body.ok;
      var msg = cleanName((res.body && res.body.message) || (ok ? T.t("msg.sent") : T.t("msg.sendfail")));
      toast(T.serverText(msg), ok);
      if (ok) {
        ev.target.reset();
        $("upload-box").open = false; // enviou: recolhe o formulário
      }
      loadInfo();
    }).catch(function (e) {
      toast(networkFailed(e) ? T.t("msg.connlost") : e.message, false);
    }).then(function () { btn.disabled = false; });
  }

  document.addEventListener("DOMContentLoaded", function () {
    $("search").addEventListener("input", function () {
      clearTimeout(searchTimer);
      searchTimer = setTimeout(loadItems, 250);
    });
    $("qty-minus").addEventListener("click", function () { stepQty(-1); });
    $("qty-plus").addEventListener("click", function () { stepQty(1); });
    $("print-form").addEventListener("submit", submitPrint);
    $("print-form").addEventListener("input", clearSheetMsg); // mexeu em um campo: o aviso some
    $("seq-start").addEventListener("input", function () { seqTouched = true; });
    $("upload-form").addEventListener("submit", submitUpload);
    $("logout").addEventListener("click", logout);
    $("refresh").addEventListener("click", refresh);
    Array.prototype.forEach.call(document.querySelectorAll("[data-close]"), function (b) {
      b.addEventListener("click", closeSheet);
    });
    ["qty", "seq-start", "seq-digits"].forEach(function (id) {
      $(id).addEventListener("focus", selectOnFocus);
    });
    $("toast").addEventListener("click", hideToast);
    document.addEventListener("keydown", function (e) {
      if ($("sheet").hidden) return;
      if (e.key === "Escape") closeSheet();
      else if (e.key === "Tab") trapFocus(e);
    });
    // Ao voltar para a página (outra aba, tela apagada), a impressora pode ter mudado.
    document.addEventListener("visibilitychange", function () {
      if (!document.hidden) loadInfo();
    });
    loadInfo();
    loadItems();
  });
})();
