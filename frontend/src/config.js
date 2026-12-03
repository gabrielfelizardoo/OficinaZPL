// Configurações: impressoras de rede, linguagem, pasta monitorada, servidor e idioma.
import * as App from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime/runtime';

export function initConfig(h) {
  const { $, esc, showResult, toast, t, reloadPrinters, confirmDialog } = h;

  async function load() {
    const s = await App.GetSettings();
    // impressoras de rede
    $('#cfg-net-list').innerHTML = (s.netPrinters || []).map((p) => `<div class="net-row"><b>${esc(p.name)}</b><span class="muted">${esc(p.host)}:${p.port}</span>
      <button class="ghost danger" data-rm="${esc(p.name)}" title="${t('Remover')}">✕</button></div>`).join('') || `<p class="muted small">${t('Nenhuma cadastrada.')}</p>`;
    // linguagem
    const printers = await App.Printers();
    $('#cfg-lang-printer').innerHTML = printers.map((p) => `<option value="${esc(p)}">${esc(p)}</option>`).join('');
    $('#cfg-lang-printer').value = s.printer || printers[0] || '';
    fillLang(s);
    // pasta
    const w = await App.GetWatchStatus();
    $('#cfg-watch-dir').value = w.dir || '';
    $('#cfg-watch-on').checked = w.enabled;
    renderWatchLog(w.log || []);
    // servidor
    $('#cfg-srv-port').value = s.serverPort || 8787;
    $('#cfg-srv-pin').value = s.serverPin || '';
    $('#cfg-srv-on').checked = s.serverEnabled;
    renderServer(await App.GetServerStatus());
    $('#cfg-language').value = s.language || 'pt-BR';
    renderBackup(await App.GetBackupStatus());
  }

  function renderBackup(b) {
    $('#cfg-bkp-info').textContent = b.count
      ? `${b.count} ${t('cópia(s) guardada(s). Última:')} ${b.last.split('-').reverse().join('/')}`
      : t('Nenhuma cópia ainda. A primeira é feita quando houver etiquetas na biblioteca.');
  }
  $('#cfg-bkp-open').onclick = async () => showResult(await App.OpenBackupFolder());
  $('#cfg-bkp-restore').onclick = async () => { showResult(await App.RestoreBackup()); h.loadLibrary?.(); load(); };
  App.GetBackupStatus().then((b) => { if (b.recovered) toast(b.recovered.charAt(0).toUpperCase() + b.recovered.slice(1), 'error'); });

  function fillLang(s) {
    const l = (s.languages || {})[$('#cfg-lang-printer').value] || { lang: 'zpl', invert: false, gapMM: 2 };
    $('#cfg-lang').value = l.lang || 'zpl';
    $('#cfg-invert').checked = !!l.invert;
    $('#cfg-gap').value = l.gapMM || 2;
    langExtras();
  }
  // TSPL/EPL têm espaço e inverter; PDF explica o driver; ZPL não precisa de nada.
  function langExtras() {
    const v = $('#cfg-lang').value;
    $('#cfg-lang-extra').classList.toggle('hidden', v === 'zpl' || v === 'pdf');
    $('#cfg-lang-hint-inv').classList.toggle('hidden', v === 'zpl' || v === 'pdf');
    $('#cfg-lang-hint-pdf').classList.toggle('hidden', v !== 'pdf');
    // impressora de rede não imprime pelo driver
    const net = ($('#cfg-lang-printer').value || '').startsWith('rede:');
    const opt = $('#cfg-lang option[value=pdf]');
    if (opt) opt.disabled = net;
  }
  $('#cfg-lang-printer').onchange = async () => fillLang(await App.GetSettings());
  $('#cfg-lang').onchange = langExtras;
  $('#cfg-lang-save').onclick = async () => {
    const r = await App.SetPrinterLanguage($('#cfg-lang-printer').value, $('#cfg-lang').value, $('#cfg-invert').checked, parseFloat($('#cfg-gap').value) || 2);
    toast(r.ok ? t('Linguagem salva.') : r.message, r.ok ? 'ok' : 'error');
  };

  const net = () => ({ name: $('#cfg-net-name').value, host: $('#cfg-net-host').value, port: parseInt($('#cfg-net-port').value) || 9100 });
  $('#cfg-net-test').onclick = async (e) => { e.target.disabled = true; showResult(await App.TestNetPrinter(net().host, net().port)); e.target.disabled = false; };
  $('#cfg-net-add').onclick = async () => {
    const n = net();
    const r = await App.AddNetPrinter(n.name, n.host, n.port);
    showResult(r);
    if (r.ok) { $('#cfg-net-name').value = ''; $('#cfg-net-host').value = ''; await reloadPrinters(); load(); }
  };
  $('#cfg-net-list').addEventListener('click', async (e) => {
    const name = e.target.dataset.rm;
    if (!name) return;
    if (!(await confirmDialog(t('Remover impressora'), `${t('Remover a impressora de rede')} “${name}”?`, t('Remover'), true))) return;
    showResult(await App.RemoveNetPrinter(name));
    await reloadPrinters();
    load();
  });

  // pasta monitorada
  function renderWatchLog(log) {
    $('#cfg-watch-log').innerHTML = log.slice(0, 12).map((ev) => `<div class="${ev.ok ? 'ok' : 'err'}">${esc(ev.time)} · <b>${esc(ev.file)}</b> · ${esc(ev.message)}</div>`).join('');
  }
  $('#cfg-watch-choose').onclick = async () => {
    const dir = await App.ChooseWatchDir();
    if (dir) {
      $('#cfg-watch-dir').value = dir;
      if ($('#cfg-watch-on').checked) showResult(await App.SetWatch(true, dir));
    }
  };
  $('#cfg-watch-on').onchange = async () => {
    const r = await App.SetWatch($('#cfg-watch-on').checked, $('#cfg-watch-dir').value);
    showResult(r);
    if (!r.ok) $('#cfg-watch-on').checked = false;
  };
  EventsOn('pasta', async () => renderWatchLog((await App.GetWatchStatus()).log || []));

  // servidor
  function renderServer(st) {
    $('#cfg-srv-info').innerHTML = st.running
      ? `<div class="srv-info">${st.qr ? `<img src="${st.qr}" alt="QR">` : ''}<div><p>${t('Abra no celular ou em outro computador:')}</p>
         ${st.urls.map((u) => `<code>${esc(u)}</code>`).join('<br>')}${st.hasPin ? `<p class="hint">${t('Será pedido o PIN.')}</p>` : ''}</div></div>`
      : '';
  }
  const applyServer = async () => {
    const r = await App.SetServer($('#cfg-srv-on').checked, parseInt($('#cfg-srv-port').value) || 8787, $('#cfg-srv-pin').value);
    showResult(r);
    if (!r.ok) $('#cfg-srv-on').checked = false;
    renderServer(await App.GetServerStatus());
  };
  $('#cfg-srv-on').onchange = applyServer;
  $('#cfg-srv-port').onchange = () => { if ($('#cfg-srv-on').checked) applyServer(); };
  $('#cfg-srv-pin').onchange = () => { if ($('#cfg-srv-on').checked) applyServer(); };

  // idioma
  $('#cfg-language').onchange = async () => {
    const s = await App.GetSettings();
    s.language = $('#cfg-language').value;
    await App.SaveSettings(s);
    location.reload();
  };

  return { show: load };
}
