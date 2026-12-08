// Modo estação: o operador bipa o código e a etiqueta sai na hora.
import * as App from '../wailsjs/go/main/App';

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
  const { $, esc, t, toast } = h;
  const log = [];
  const fixed = {}; // valores das variáveis livres, mantidos entre leituras
  let full = false;

  const qtyInput = $('#st-qty');
  const setQty = (n) => { qtyInput.value = Math.max(1, Math.min(9999, n || 1)); App.SetStationQty(parseInt(qtyInput.value)); };
  $('#st-minus').onclick = () => setQty(parseInt(qtyInput.value) - 1);
  $('#st-plus').onclick = () => setQty(parseInt(qtyInput.value) + 1);
  qtyInput.onchange = () => setQty(parseInt(qtyInput.value));
  $('#st-full').onclick = () => { full = !full; App.SetFullscreen(full); document.body.classList.toggle('station-full', full); focus(); };

  function focus() { setTimeout(() => $('#st-code').focus(), 30); }

  // Mostra os valores guardados ({{lote}} = 123) com o botão para trocá-los sem fechar o app.
  // Os valores ficam em <code> para o tradutor da tela não mexer no que o operador digitou.
  function renderFixed() {
    const vals = Object.entries(fixed).filter(([, v]) => v !== '');
    $('#st-fixed').innerHTML = vals.length ? `<span>${t('Valores repetidos em cada leitura:')}</span>
      ${vals.map(([k, v]) => `<code>{{${esc(k)}}} = ${esc(v)}</code>`).join('')}
      <button id="st-fixed-clear" title="${esc(t('Apaga estes valores. A próxima leitura pergunta de novo.'))}">${t('Trocar valores')}</button>` : '';
  }
  function clearVars() {
    for (const k of Object.keys(fixed)) delete fixed[k];
    renderFixed();
  }
  $('#st-fixed').addEventListener('click', (e) => {
    if (!e.target.closest('#st-fixed-clear')) return;
    clearVars();
    toast(t('Valores apagados. Bipe o próximo código e digite os valores novos.'));
    focus();
  });

  function renderLog() {
    $('#st-log').innerHTML = log.map((l) => `<div class="st-row ${l.ok ? 'ok' : 'err'}"><span>${esc(l.time)}</span><b>${esc(l.code)}</b><span>${esc(l.msg)}</span></div>`).join('') ||
      '<p class="muted small">Nenhuma leitura ainda. Cada código bipado aparece aqui, com o resultado.</p>';
  }
  function show(ok, title, msg) {
    const el = $('#st-last');
    el.className = 'station-last ' + (ok ? 'ok' : 'err');
    el.innerHTML = `<div class="st-big">${esc(title)}</div><div>${esc(msg)}</div>`;
    beep(ok);
  }

  async function handle(code) {
    code = code.trim();
    if (!code) return;
    const time = new Date().toLocaleTimeString().slice(0, 8);
    let item;
    try {
      item = await App.StationFind(code);
    } catch (err) {
      const m = String(err).replace(/^Error:\s*/, '');
      show(false, t('Não encontrada'), m);
      log.unshift({ time, code, ok: false, msg: m });
      renderLog();
      return;
    }
    // variáveis livres: pede uma vez e reaproveita nas próximas leituras
    const missing = item.vars.custom.filter((v) => !fixed[v]);
    if (missing.length) {
      $('#st-fixed').innerHTML = ''; // enquanto pergunta, não dá para trocar os outros valores
      $('#st-vars').innerHTML = `<div class="st-varbox"><b>${esc(item.name)}</b> ${t('precisa de:')}
        ${missing.map((v) => `<label>{{${esc(v)}}}<input data-v="${esc(v)}"></label>`).join('')}
        <button id="st-vars-ok" class="primary big">${t('Imprimir')}</button></div>`;
      const first = $('#st-vars input');
      first && first.focus();
      await new Promise((res) => {
        $('#st-vars-ok').onclick = () => {
          document.querySelectorAll('#st-vars input').forEach((i) => { fixed[i.dataset.v] = i.value; });
          res();
        };
        document.querySelectorAll('#st-vars input').forEach((i) => i.addEventListener('keydown', (e) => { if (e.key === 'Enter') $('#st-vars-ok').click(); }));
      });
      $('#st-vars').innerHTML = '';
      renderFixed();
    }
    const qty = Math.max(1, parseInt(qtyInput.value) || 1);
    const r = await App.StationPrint({ id: item.id, quantity: qty, vars: { ...fixed }, seqStart: 0, seqDigits: 0 });
    show(r.ok, r.ok ? `✓ ${item.name} × ${qty}` : t('Erro ao imprimir'), r.message);
    log.unshift({ time, code, ok: r.ok, msg: r.message });
    if (log.length > 30) log.pop();
    renderLog();
    focus();
  }

  $('#st-code').addEventListener('keydown', (e) => {
    if (e.key === 'Enter') {
      const v = e.target.value;
      e.target.value = '';
      handle(v);
    }
  });

  renderLog();
  return {
    async show() {
      const s = await App.GetSettings();
      qtyInput.value = s.stationQty || 1;
      focus();
    },
    clearVars,
  };
}
