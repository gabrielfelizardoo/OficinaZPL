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

  // Erro com o código da API (ex.: "nao_autorizado", "impressora_inexistente").
  function apiError(code, message, status) {
    var e = new Error(message || code);
    e.name = 'OficinaZPLError';
    e.code = code;
    e.status = status || 0;
    return e;
  }

  function call(method, path, body, timeoutMs) {
    var ctrl = typeof AbortController === 'function' ? new AbortController() : null;
    var timer = ctrl ? setTimeout(function () { ctrl.abort(); }, timeoutMs) : null;
    var opts = { method: method, signal: ctrl ? ctrl.signal : undefined };
    if (body) {
      opts.headers = { 'Content-Type': 'application/json' };
      opts.body = JSON.stringify(body);
    }
    return fetch(BASE + path, opts).then(function (res) {
      return res.json().catch(function () { return {}; }).then(function (data) {
        if (timer) clearTimeout(timer);
        if (!res.ok || data.ok === false) {
          throw apiError(data.error || 'erro_http', data.message || ('HTTP ' + res.status), res.status);
        }
        return data;
      });
    }, function (err) {
      if (timer) clearTimeout(timer);
      if (err && err.name === 'AbortError') throw apiError('tempo_esgotado', 'O OficinaZPL não respondeu a tempo.');
      throw apiError('app_fechado', 'O OficinaZPL não está aberto neste computador, ou a integração com sites está desligada.');
    });
  }

  var OficinaZPL = {
    /** Troca o endereço da API (normalmente não precisa). */
    setBase: function (url) { BASE = String(url).replace(/\/$/, ''); },

    /** {app, version, api, printer, authorized}, ou null quando o app não está aberto. */
    status: function () {
      return call('GET', '/status', null, 3000).catch(function (e) {
        if (e.code === 'app_fechado' || e.code === 'tempo_esgotado') return null;
        throw e;
      });
    },

    /** {printers: [...], default: "..."}. Pede permissão na primeira vez. */
    printers: function () { return call('GET', '/printers', null, 150000); },

    /**
     * Imprime ZPL. options: {printer, copies, title}.
     * Na primeira vez o app pergunta se o site pode imprimir: a promessa espera a resposta (até 2 min).
     */
    printZPL: function (zpl, options) {
      options = options || {};
      return call('POST', '/print', { zpl: zpl, printer: options.printer || '', copies: options.copies || 1, title: options.title || '' }, 150000);
    },

    /** Imprime uma etiqueta da Biblioteca do app pelo código de barras, SKU ou nome. options: {printer, vars}. */
    printLibrary: function (code, quantity, options) {
      options = options || {};
      return call('POST', '/print/library', { code: code, quantity: quantity || 1, printer: options.printer || '', vars: options.vars || {} }, 150000);
    }
  };

  if (typeof module === 'object' && module.exports) module.exports = OficinaZPL;
  else root.OficinaZPL = OficinaZPL;
})(typeof globalThis !== 'undefined' ? globalThis : this);
