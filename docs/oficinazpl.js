/*!
 * oficinazpl.js: imprime etiquetas do seu site pelo OficinaZPL instalado no computador.
 * Documentação: https://gabrielfelizardoo.github.io/OficinaZPL/integracao.html
 * Licença: MIT, diferente do app OficinaZPL (GPL v3). Copie este arquivo para o seu
 * site, de código aberto ou fechado, mantendo este aviso.
 *
 *   const s = await OficinaZPL.status();            // null se o app não estiver aberto
 *   await OficinaZPL.printZPL('^XA^FO50,50^A0N,40,40^FDOla^FS^XZ', { copies: 2 });
 *   await OficinaZPL.printLibrary('PG-9P', 30);     // etiqueta salva na Biblioteca do app
 *
 * MIT License
 *
 * Copyright (c) 2026 gabrielfelizardoo
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 */
(function (root) {
  'use strict';

  var BASE = 'http://127.0.0.1:9180/v1';
  // Prazo do status enquanto o navegador espera a pessoa responder à pergunta de acesso.
  var PRAZO_PERGUNTA = 60000;
  var MSG_FECHADO = 'O OficinaZPL não está aberto neste computador, ou a integração com sites está desligada.';
  var MSG_PERGUNTA = 'O OficinaZPL não respondeu. Se o navegador perguntou se este site pode acessar a rede local, responda Permitir e tente de novo. Se não perguntou, abra o OficinaZPL neste computador.';
  var MSG_BLOQUEADO = 'O navegador bloqueou o acesso a este computador. Libere em Configurações do site → Acesso à rede local (ou Apps no dispositivo) e tente de novo.';
  var MSG_CORTADA = 'O OficinaZPL respondeu, mas a resposta veio cortada. Confira se a impressão saiu antes de tentar de novo.';

  // Erro com o código da API (ex.: "nao_autorizado", "impressora_inexistente").
  function apiError(code, message, status) {
    var e = new Error(message || code);
    e.name = 'OficinaZPLError';
    e.code = code;
    e.status = status || 0;
    return e;
  }

  // Permissão do navegador para falar com o computador (Chrome: "rede local" ou "apps no
  // dispositivo"). Devolve 'denied', 'prompt', 'granted' ou 'unknown'. Testa os dois nomes
  // que o Chrome usou; um nome que o navegador não conhece é ignorado.
  function permissaoLocal() {
    var nomes = ['loopback-network', 'local-network-access'];
    var consultas = nomes.map(function (nome) {
      try {
        return navigator.permissions.query({ name: nome }).then(function (r) { return r.state; }, function () { return null; });
      } catch (e) {
        return Promise.resolve(null);
      }
    });
    return Promise.all(consultas).then(function (estados) {
      if (estados.indexOf('denied') >= 0) return 'denied';
      if (estados.indexOf('prompt') >= 0) return 'prompt';
      if (estados.indexOf('granted') >= 0) return 'granted';
      return 'unknown';
    }, function () { return 'unknown'; });
  }

  function call(method, path, body, timeoutMs) {
    var ctrl = typeof AbortController === 'function' ? new AbortController() : null;
    var timer = ctrl ? setTimeout(function () { ctrl.abort(); }, timeoutMs) : null;
    var opts = { method: method, signal: ctrl ? ctrl.signal : undefined };
    if (body) {
      opts.headers = { 'Content-Type': 'application/json' };
      opts.body = JSON.stringify(body);
    }
    function fim() { if (timer) clearTimeout(timer); }
    // Lê a resposta. Resposta cortada ou que não é JSON não é sucesso: é erro, e o site
    // precisa conferir se a impressão saiu.
    function ler(res, txt) {
      fim();
      if (ctrl && ctrl.signal.aborted) throw apiError('tempo_esgotado', 'O OficinaZPL não respondeu a tempo.');
      var data = null;
      if (txt !== null) {
        try { data = JSON.parse(txt); } catch (e) { data = null; }
      }
      if (!res.ok || (data && data.ok === false)) {
        var code = (data && data.error) || 'erro_http';
        var msg = (data && data.message) || ('HTTP ' + res.status);
        throw apiError(code, msg, res.status);
      }
      if (!data || typeof data !== 'object' || data.ok !== true) throw apiError('resposta_invalida', MSG_CORTADA, res.status);
      return data;
    }
    return fetch(BASE + path, opts).then(function (res) {
      return res.text().then(function (txt) { return ler(res, txt); }, function () { return ler(res, null); });
    }, function (err) {
      fim();
      if (err && err.name === 'AbortError') throw apiError('tempo_esgotado', 'O OficinaZPL não respondeu a tempo.');
      // a falha de rede pode ser o navegador bloqueando o acesso: aí não é que o app esteja fechado
      return permissaoLocal().then(function (estado) {
        if (estado === 'denied') throw apiError('bloqueado_pelo_navegador', MSG_BLOQUEADO);
        throw apiError('app_fechado', estado === 'prompt' ? MSG_PERGUNTA : MSG_FECHADO);
      });
    });
  }

  var OficinaZPL = {
    /** Troca o endereço da API (normalmente não precisa). */
    setBase: function (url) { BASE = String(url).replace(/\/$/, ''); },

    /**
     * {app, version, api, printer, authorized}, ou null quando o app não está aberto.
     * Se o navegador estiver perguntando se o site pode acessar o computador, espera até 60 s.
     * Se ele bloqueou o acesso, a promessa é rejeitada com code "bloqueado_pelo_navegador".
     */
    status: function () {
      return permissaoLocal().then(function (estado) {
        return call('GET', '/status', null, estado === 'prompt' ? PRAZO_PERGUNTA : 3000);
      }).catch(function (e) {
        if (e.code === 'app_fechado' || e.code === 'tempo_esgotado') return null;
        throw e;
      });
    },

    /** {printers: [...], default: "..."}. Pede permissão na primeira vez. */
    printers: function () { return call('GET', '/printers', null, 150000); },

    /**
     * Imprime ZPL. options: {printer, copies, title}. copies ausente vale 1; 0 ou negativo
     * é recusado pelo app (code "quantidade_invalida").
     * Na primeira vez o app pergunta se o site pode imprimir: a promessa espera a resposta (até 2 min).
     */
    printZPL: function (zpl, options) {
      options = options || {};
      // undefined some do JSON: o app então usa 1 cópia
      return call('POST', '/print', { zpl: zpl, printer: options.printer || '', copies: options.copies, title: options.title || '' }, 150000);
    },

    /** Imprime uma etiqueta da Biblioteca do app pelo código de barras, SKU ou nome. options: {printer, vars}. quantity ausente vale 1. */
    printLibrary: function (code, quantity, options) {
      options = options || {};
      return call('POST', '/print/library', { code: code, quantity: quantity, printer: options.printer || '', vars: options.vars || {} }, 150000);
    }
  };

  if (typeof module === 'object' && module.exports) module.exports = OficinaZPL;
  else root.OficinaZPL = OficinaZPL;
})(typeof globalThis !== 'undefined' ? globalThis : this);
