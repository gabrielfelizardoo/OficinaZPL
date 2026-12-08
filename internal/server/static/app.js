// OficinaZPL · impressão pela rede.
// Todo texto vindo da biblioteca é inserido com textContent (nunca innerHTML).
(function () {
  "use strict";

  var $ = function (id) { return document.getElementById(id); };
  var current = null;
  var toastTimer = 0;
  var searchTimer = 0;
  var searchSeq = 0;

  function el(tag, cls, text) {
    var e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text != null) e.textContent = text;
    return e;
  }

  function toast(msg, ok) {
    var t = $("toast");
    t.textContent = msg;
    t.className = ok ? "toast" : "toast err";
    t.hidden = false;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(function () { t.hidden = true; }, ok ? 4000 : 7000);
  }

  function api(url, opts) {
    opts = opts || {};
    opts.credentials = "same-origin";
    return fetch(url, opts).then(function (r) {
      if (r.status === 401) {
        location.reload(); // sessão expirou: volta para a tela de PIN
        throw new Error("Sessão expirada.");
      }
      return r.json().catch(function () { return { ok: false, message: "Resposta inválida do servidor." }; })
        .then(function (body) { return { status: r.status, body: body }; });
    });
  }

  function loadInfo() {
    api("/api/info").then(function (res) {
      $("printer").textContent = (res.body && res.body.printer) || "(nenhuma selecionada)";
    }).catch(function () {});
  }

  function loadItems() {
    var q = $("search").value.trim();
    var mySeq = ++searchSeq;
    $("status").textContent = "Carregando…";
    api("/api/items?q=" + encodeURIComponent(q)).then(function (res) {
      if (mySeq !== searchSeq) return;
      var items = Array.isArray(res.body) ? res.body : [];
      render(items);
      $("status").textContent = items.length ? items.length + " etiqueta(s)" :
        (q ? "Nenhuma etiqueta encontrada." : "A biblioteca está vazia.");
    }).catch(function (e) {
      if (mySeq === searchSeq) $("status").textContent = "Erro ao carregar: " + e.message;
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
      b.addEventListener("click", function () { openSheet(it); });
      li.appendChild(b);
      list.appendChild(li);
    });
  }

  function openSheet(it) {
    current = it;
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
      $("seq-start").value = String((it.lastSeq || 0) + 1);
      // Guarda o número sugerido: se a pessoa não mexer, quem decide é o computador,
      // na hora de imprimir (outro aparelho pode ter impresso nesse meio-tempo).
      $("seq-start").dataset.suggested = $("seq-start").value;
      $("seq-digits").value = "3";
    }
    $("sheet").hidden = false;
    $("qty").focus();
  }

  function closeSheet() {
    $("sheet").hidden = true;
    current = null;
  }

  function fmt(n) { return String(Math.round(n * 10) / 10).replace(".", ","); }

  function clampQty(v) {
    v = parseInt(v, 10);
    if (isNaN(v) || v < 1) v = 1;
    if (v > 9999) v = 9999;
    return v;
  }

  function stepQty(d) { $("qty").value = String(clampQty(clampQty($("qty").value) + d)); }

  function submitPrint(ev) {
    ev.preventDefault();
    if (!current) return;
    var qty = parseInt($("qty").value, 10);
    if (isNaN(qty) || qty < 1 || qty > 9999) {
      toast("A quantidade deve ser de 1 a 9999.", false);
      return;
    }
    var req = { id: current.id, quantity: qty, vars: {}, seqStart: 0, seqDigits: 0 };
    Array.prototype.forEach.call($("vars").querySelectorAll("input"), function (inp) {
      req.vars[inp.dataset.var] = inp.value;
    });
    if (current.usesSeq) {
      var start = $("seq-start");
      // 0 = continuar de onde parou (decidido no computador, sem repetir números).
      req.seqStart = start.value === start.dataset.suggested ? 0 : (parseInt(start.value, 10) || 0);
      req.seqDigits = parseInt($("seq-digits").value, 10) || 0;
    }
    var usedSeq = !!current.usesSeq;
    var btn = $("print-btn");
    btn.disabled = true;
    btn.textContent = "Imprimindo…";
    api("/api/print", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(req)
    }).then(function (res) {
      var ok = res.body && res.body.ok;
      toast((res.body && res.body.message) || (ok ? "Enviado." : "Falha ao imprimir."), ok);
      if (ok) {
        closeSheet();
        if (usedSeq) loadItems(); // atualiza o último número da sequência
      }
    }).catch(function (e) {
      toast("Erro de conexão: " + e.message, false);
    }).then(function () {
      btn.disabled = false;
      btn.textContent = "Imprimir";
    });
  }

  function submitUpload(ev) {
    ev.preventDefault();
    var file = $("upload-file").files[0];
    if (!file) { toast("Escolha um arquivo.", false); return; }
    var fd = new FormData();
    fd.append("file", file, file.name);
    var btn = ev.target.querySelector("button");
    btn.disabled = true;
    api("/api/upload", { method: "POST", body: fd }).then(function (res) {
      var ok = res.body && res.body.ok;
      toast((res.body && res.body.message) || (ok ? "Enviado." : "Falha ao enviar."), ok);
      if (ok) ev.target.reset();
    }).catch(function (e) {
      toast("Erro de conexão: " + e.message, false);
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
    $("upload-form").addEventListener("submit", submitUpload);
    Array.prototype.forEach.call(document.querySelectorAll("[data-close]"), function (b) {
      b.addEventListener("click", closeSheet);
    });
    document.addEventListener("keydown", function (e) {
      if (e.key === "Escape" && !$("sheet").hidden) closeSheet();
    });
    loadInfo();
    loadItems();
  });
})();
