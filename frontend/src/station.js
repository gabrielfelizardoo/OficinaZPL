// Modo estação: o operador bipa o código e a etiqueta sai na hora.
import * as App from '../wailsjs/go/main/App';
import { criarFila, criarDetectorLeitura, valorVigente, empurrarRegistro, diaDe } from './estacao-logica.js';

let audio;
function beep(ok) {
  try {
    audio = audio || new (window.AudioContext || window.webkitAudioContext)();
    const o = audio.createOscillator(), g = audio.createGain();
    o.frequency.value = ok ? 880 : 220;
    g.gain.value = 0.08;
    o.connect(g); g.connect(audio.destination);
    o.start(); o.stop(audio.currentTime + (ok ? 0.12 : 0.4));
  } catch { /* sem som */ }
}

export function initStation(h) {
  const { $, esc, t } = h;
  const log = [];
  // variável → { v, em, dia }: valor digitado na pergunta. Vale até o app fechar, mas só por
  // 8 horas e só no mesmo dia (ver valorVigente).
  const fixed = {};
  let full = false;

  const qtyInput = $('#st-qty');
  const setQty = (n) => { qtyInput.value = Math.max(1, Math.min(9999, n || 1)); App.SetStationQty(parseInt(qtyInput.value)); };
  $('#st-minus').onclick = () => setQty(parseInt(qtyInput.value) - 1);
  $('#st-plus').onclick = () => setQty(parseInt(qtyInput.value) + 1);
  qtyInput.onchange = () => setQty(parseInt(qtyInput.value));
  $('#st-full').onclick = () => { full = !full; App.SetFullscreen(full); document.body.classList.toggle('station-full', full); focus(); };

  function focus() { setTimeout(() => $('#st-code').focus(), 30); }

  function renderLog() {
    $('#st-log').innerHTML = log.map((l) => `<div class="st-row ${l.ok ? 'ok' : 'err'}"><span>${esc(l.time)}</span><b translate="no">${esc(l.code)}</b><span>${esc(l.msg)}</span></div>`).join('') ||
      '<p class="muted small">Nenhuma leitura ainda. Cada código bipado aparece aqui, com o resultado.</p>';
  }
  // O registro guarda só as 30 últimas leituras (inclusive as com erro).
  function addLog(entrada) { empurrarRegistro(log, entrada); renderLog(); }
  function show(ok, title, msg) {
    const el = $('#st-last');
    el.className = 'station-last ' + (ok ? 'ok' : 'err');
    el.innerHTML = `<div class="st-big">${esc(title)}</div><div>${esc(msg)}</div>`;
    beep(ok);
  }

  // Valores de variáveis que ainda valem agora: { nome: valor }
  function vigentes() {
    const agora = Date.now(), out = {};
    for (const k of Object.keys(fixed)) {
      const v = valorVigente(fixed[k], agora);
      if (v !== null) out[k] = v;
    }
    return out;
  }
  // Mostra os valores fixos (ex.: lote = A123) com botões para trocar ou limpar.
  function paintFixos() {
    const box = $('#st-fixos'), v = vigentes(), nomes = Object.keys(v);
    box.innerHTML = nomes.length ? `<div class="st-fixos"><span class="st-fixos-titulo">${t('Valendo agora:')}</span>
      ${nomes.map((n) => `<span class="st-fixo"><span translate="no">${esc(n)} = ${esc(v[n])}</span>
        <button class="ghost small" data-trocar="${esc(n)}">${t('Trocar')}</button>
        <button class="ghost small" data-limpar="${esc(n)}">${t('Limpar')}</button></span>`).join('')}</div>` : '';
    box.querySelectorAll('[data-trocar]').forEach((b) => { b.onclick = () => fila.push({ tipo: 'trocar', nome: b.dataset.trocar }); });
    box.querySelectorAll('[data-limpar]').forEach((b) => { b.onclick = () => { delete fixed[b.dataset.limpar]; paintFixos(); }; });
  }

  // Pergunta os valores das variáveis. Resolve true quando preenchidos e false se cancelou (Esc).
  // atuais: valores que já aparecem nos campos (usado por "Trocar").
  function perguntar(titulo, nomes, atuais = {}) {
    return new Promise((resolve) => {
      const box = $('#st-vars');
      box.innerHTML = `<div class="st-varbox">
        ${titulo ? `<b translate="no">${esc(titulo)}</b> ${t('precisa de:')}` : t('Digite o valor:')}
        ${nomes.map((v) => `<label translate="no">{{${esc(v)}}}<input data-v="${esc(v)}" autocomplete="off" spellcheck="false"></label>`).join('')}
        <button id="st-vars-ok" class="primary big">${t(titulo ? 'Imprimir' : 'Confirmar')}</button>
        <p class="st-aviso" hidden></p>
      </div>`;
      const inputs = [...box.querySelectorAll('input[data-v]')];
      const aviso = box.querySelector('.st-aviso');
      const avisar = (msg) => { aviso.textContent = msg; aviso.hidden = false; beep(false); };
      let feito = false;
      const terminar = (ok) => {
        if (feito) return;
        feito = true;
        box.innerHTML = '';
        resolve(ok);
      };
      const confirmar = () => {
        const vazio = inputs.find((i) => !i.value.trim());
        if (vazio) { avisar(t(`Preencha “${vazio.dataset.v}”.`)); vazio.focus(); return; }
        const agora = Date.now();
        for (const i of inputs) fixed[i.dataset.v] = { v: i.value.trim(), em: agora, dia: diaDe(agora) };
        paintFixos();
        terminar(true);
      };
      // Um código do leitor que existe na biblioteca não pode virar valor de variável sem querer.
      const estaNaBiblioteca = async (codigo) => {
        try { await App.StationFind(codigo); return true; } catch { return false; }
      };

      inputs.forEach((input, i) => {
        const det = criarDetectorLeitura();
        input.value = atuais[input.dataset.v] || '';
        let anterior = input.value; // o que havia antes da leitura em andamento
        input.addEventListener('keydown', async (e) => {
          const agora = performance.now();
          if (e.key === 'Escape') {
            e.preventDefault();
            det.zera();
            // se algo foi digitado ou lido neste campo, Esc desfaz isso; sem nada, cancela a pergunta
            if (input.value !== anterior) { input.value = anterior; return; }
            terminar(false);
            return;
          }
          if (e.key === 'Enter') {
            e.preventDefault();
            det.tecla(agora);
            const foiLeitura = det.leitura();
            det.zera();
            const valor = input.value.trim();
            if (foiLeitura && valor && await estaNaBiblioteca(valor)) {
              input.value = anterior;
              avisar(t(`Termine de preencher “${input.dataset.v}” antes de ler o próximo código.`));
              return;
            }
            if (!valor) { avisar(t(`Preencha “${input.dataset.v}”.`)); return; }
            anterior = input.value;
            if (i === inputs.length - 1) confirmar();
            else inputs[i + 1].focus();
            return;
          }
          if (e.key.length === 1 && det.tecla(agora)) anterior = input.value; // começou uma leitura nova
        });
      });
      box.querySelector('#st-vars-ok').onclick = confirmar;
      const first = inputs[0];
      first && first.focus();
    });
  }

  async function lerCodigo(code, time) {
    let item;
    try {
      item = await App.StationFind(code);
    } catch (err) {
      const m = String(err).replace(/^Error:\s*/, '');
      show(false, t('Não encontrada'), m);
      addLog({ time, code, ok: false, msg: m });
      return;
    }
    // variáveis livres: pede quando não há valor vigente e reaproveita nas próximas leituras
    const agora = Date.now();
    const faltam = item.vars.custom.filter((v) => valorVigente(fixed[v], agora) === null);
    if (faltam.length && !(await perguntar(item.name, faltam))) {
      show(false, t('Cancelada'), t('nada foi impresso'));
      addLog({ time, code, ok: false, msg: t('cancelada: nada foi impresso') });
      return;
    }
    paintFixos();
    const qty = Math.max(1, parseInt(qtyInput.value) || 1);
    await h.settingsSaved();
    const r = await App.StationPrint({ id: item.id, quantity: qty, vars: vigentes(), seqStart: 0, seqDigits: 0 });
    show(r.ok, r.ok ? `✓ ${item.name} × ${qty}` : t('Erro ao imprimir'), r.message);
    addLog({ time, code, ok: r.ok, msg: r.message });
  }

  // Uma leitura de cada vez, na ordem: leitura que chega enquanto outra espera a pergunta entra na fila.
  async function tratar(item) {
    const time = new Date().toLocaleTimeString().slice(0, 8);
    if (item.tipo === 'trocar') {
      await perguntar('', [item.nome], { [item.nome]: vigentes()[item.nome] });
      paintFixos();
      focus();
      return;
    }
    try {
      await lerCodigo(item.code.trim(), time);
    } catch (err) {
      const m = String(err).replace(/^Error:\s*/, '');
      show(false, t('Erro ao imprimir'), m);
      addLog({ time, code: item.code.trim(), ok: false, msg: m });
    }
    focus();
  }
  const fila = criarFila(tratar);

  $('#st-code').addEventListener('keydown', (e) => {
    if (e.key === 'Enter') {
      const v = e.target.value;
      e.target.value = '';
      if (v.trim()) fila.push({ tipo: 'codigo', code: v });
    } else if (e.key === 'Escape') {
      e.target.value = ''; // Esc cancela o que estava sendo bipado
    }
  });

  renderLog();
  paintFixos();
  return {
    async show() {
      const s = await App.GetSettings();
      qtyInput.value = s.stationQty || 1;
      paintFixos();
      focus();
    },
    clearVars() { for (const k of Object.keys(fixed)) delete fixed[k]; paintFixos(); },
  };
}
