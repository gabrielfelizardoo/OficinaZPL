// Configurações: impressoras de rede, linguagem, pasta monitorada, servidor e idioma.
import * as App from '../wailsjs/go/main/App';
import { EventsOn, BrowserOpenURL } from '../wailsjs/runtime/runtime';
import { initBackups } from './backups.js';

export function initConfig(h) {
  const { $, esc, showResult, toast, t, reloadPrinters, confirmDialog, openModal, closeModal } = h;

  async function load() {
    const s = await App.GetSettings();
    // impressoras de rede
    $('#cfg-net-list').innerHTML = (s.netPrinters || []).map((p) => `<div class="net-row"><b translate="no" title="${esc(p.name)}">${esc(p.name)}</b><span class="muted" translate="no" title="${esc(p.host)}:${p.port}">${esc(p.host)}:${p.port}</span>
      <button class="ghost danger" data-rm="${esc(p.name)}" title="${t('Remover')}">✕</button></div>`).join('') || `<p class="muted small">${t('Nenhuma cadastrada.')}</p>`;
    // linguagem
    const printers = await App.Printers();
    $('#cfg-lang-printer').innerHTML = printers.map((p) => `<option value="${esc(p)}" translate="no">${esc(p)}</option>`).join('');
    $('#cfg-lang-printer').value = printers.includes(s.printer) ? s.printer : printers[0] || '';
    fillLang(s);
    // pasta
    const w = await App.GetWatchStatus();
    $('#cfg-watch-dir').value = w.dir || '';
    $('#cfg-watch-on').checked = w.enabled;
    showWatchWait(w);
    // impressoras do computador (as de rede por IP não imprimem PDF)
    const local = printers.filter((p) => !p.startsWith('rede:'));
    $('#cfg-watch-pdf').innerHTML = `<option value="">${esc(t('Ignorar os PDFs'))}</option>` +
      local.map((p) => `<option value="${esc(p)}">${esc(t('Imprimir em'))} <span translate="no">${esc(p)}</span></option>`).join('');
    $('#cfg-watch-pdf').value = local.includes(w.pdfPrinter) ? w.pdfPrinter : '';
    renderWatchLog(w.log || []);
    // servidor (o PIN vem de GetServerStatus e começa escondido)
    $('#cfg-srv-port').value = s.serverPort || 8787;
    $('#cfg-srv-on').checked = s.serverEnabled;
    srvPinShown = false;
    renderServer(await App.GetServerStatus());
    renderBridge(await App.GetBridgeStatus());
    renderBrowserPrint(await App.GetBrowserPrintStatus());
    $('#cfg-language').value = s.language || 'pt-BR';
    $('#cfg-theme').value = s.theme || '';
    await backups.refresh();
  }

  const backups = initBackups(h);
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
  // Erro no próprio campo: sem IP não há o que testar.
  const needHost = () => {
    const ok = !!net().host.trim();
    $('#cfg-net-host').classList.toggle('invalid', !ok);
    $('#cfg-net-err').textContent = ok ? '' : 'Digite o IP da impressora (ex.: 192.168.0.50).';
    if (!ok) $('#cfg-net-host').focus();
    return ok;
  };
  $('#cfg-net-host').addEventListener('input', () => { $('#cfg-net-host').classList.remove('invalid'); $('#cfg-net-err').textContent = ''; });
  $('#cfg-net-test').onclick = async (e) => {
    if (!needHost()) return;
    e.target.disabled = true; showResult(await App.TestNetPrinter(net().host, net().port)); e.target.disabled = false;
  };
  $('#cfg-net-add').onclick = async () => {
    if (!needHost()) return;
    const n = net();
    const r = await App.AddNetPrinter(n.name, n.host, n.port);
    showResult(r);
    if (r.ok) { $('#cfg-net-name').value = ''; $('#cfg-net-host').value = ''; await reloadPrinters(); load(); }
  };
  $('#cfg-net-list').addEventListener('click', async (e) => {
    const name = e.target.closest('[data-rm]')?.dataset.rm;
    if (!name) return;
    if (!(await confirmDialog(t('Remover impressora'), `${t('Remover a impressora de rede')} “${name}”?`, t('Remover'), true))) return;
    showResult(await App.RemoveNetPrinter(name));
    await reloadPrinters();
    load();
  });

  // pasta monitorada
  function renderWatchLog(log) {
    $('#cfg-watch-log').innerHTML = log.slice(0, 12).map((ev) => `<div class="${ev.ok ? 'ok' : 'err'}">${esc(ev.time)} · <b translate="no">${esc(ev.file)}</b> · ${esc(ev.message)}</div>`).join('');
  }
  // Antes de ligar: se a pasta já tem arquivos, pergunta se imprime ou deixa de lado.
  function askExisting(n) {
    return new Promise((resolve) => {
      const box = openModal(`
        <div class="modal-head"><h2>${t('A pasta já tem arquivos')}</h2></div>
        <div class="modal-body"><p>${n === 1 ? t('1 arquivo de etiqueta já está nesta pasta. O que fazer com ele?') : `${n} ${t('arquivos de etiqueta já estão nesta pasta. O que fazer com eles?')}`}</p>
          <p class="hint">${t('"Deixar de lado" move para a subpasta "ignorados", sem imprimir e sem apagar. Só os arquivos que chegarem depois serão impressos.')}</p></div>
        <div class="modal-foot">
          <button data-a="no">${t('Cancelar')}</button>
          <button data-a="ignorar">${t('Deixar de lado')}</button>
          <button data-a="imprimir" class="primary">${t('Imprimir agora')}</button>
        </div>`, 'small', () => resolve(null));
      box.querySelectorAll('[data-a]').forEach((b) => {
        // a resposta vai antes de fechar: o fechamento também chama onDismiss (que responde null)
        b.onclick = () => { resolve(b.dataset.a === 'no' ? null : b.dataset.a); closeModal(); };
      });
    });
  }
  async function turnOn(dir) {
    const n = dir ? await App.WatchPending(dir) : 0;
    let existing = 'imprimir';
    if (n > 0) {
      existing = await askExisting(n);
      if (!existing) return { ok: false, message: '' };
    }
    return App.SetWatch(true, dir, existing);
  }
  $('#cfg-watch-choose').onclick = async () => {
    const dir = await App.ChooseWatchDir();
    if (dir) {
      $('#cfg-watch-dir').value = dir;
      if ($('#cfg-watch-on').checked) {
        const r = await turnOn(dir);
        showResult(r);
        if (!r.ok) await paintWatch(); // a pasta de antes continua valendo
      }
    }
  };
  $('#cfg-watch-on').onchange = async () => {
    const on = $('#cfg-watch-on').checked;
    const dir = $('#cfg-watch-dir').value;
    const r = on ? await turnOn(dir) : await App.SetWatch(false, dir, '');
    showResult(r);
    if (!r.ok) await paintWatch();
  };
  // mostra o que está valendo de verdade no app (depois de uma troca que não deu certo)
  async function paintWatch() {
    const w = await App.GetWatchStatus();
    $('#cfg-watch-dir').value = w.dir || '';
    $('#cfg-watch-on').checked = w.enabled;
    showWatchWait(w);
  }
  $('#cfg-watch-pdf').onchange = async () => showResult(await App.SetWatchPDFPrinter($('#cfg-watch-pdf').value));
  // a pasta some e volta: o aviso acompanha o estado (waiting), sem reabrir a aba
  function showWatchWait(w) { $('#cfg-watch-wait').classList.toggle('hidden', !w.waiting); }
  EventsOn('pasta', async () => {
    const w = await App.GetWatchStatus();
    renderWatchLog(w.log || []);
    showWatchWait(w);
  });

  // servidor: o PIN é criado pelo app (não dá para ligar sem ele) e fica escondido até pedir
  let srvPinShown = false;
  let srvStatus = null; // último status recebido: trocar de endereço não precisa de nova consulta
  let srvPick = 0;      // índice do endereço cujo QR aparece (com mais de um endereço)
  function renderServer(st) {
    srvStatus = st;
    const pin = $('#cfg-srv-pin');
    pin.value = st.pin || '';
    pin.type = srvPinShown ? 'text' : 'password';
    pin.placeholder = st.pin ? '' : t('Criado quando o servidor ligar');
    $('#cfg-srv-pin-show').textContent = srvPinShown ? t('Esconder') : t('Mostrar');
    $('#cfg-srv-pin-show').disabled = !st.pin;
    // Não deveria acontecer: o servidor só liga com PIN. Se acontecer, avisa em vermelho.
    // ligado na preferência mas sem rodar: diz o motivo em vermelho, ao lado da caixa marcada
    $('#cfg-srv-err').textContent = st.error || '';
    $('#cfg-srv-warn').textContent = st.running && !st.hasPin
      ? t('Atenção: o servidor está ligado sem PIN e qualquer aparelho da rede pode imprimir. Desligue e ligue de novo.') : '';
    // Com mais de um endereço (VPN, máquina virtual), cada um é um botão e mostra o QR dele.
    const urls = st.urls || [];
    if (srvPick >= urls.length) srvPick = 0;
    const qrs = st.qrs || [];
    const qr = qrs[srvPick] || '';
    const addrs = urls.length > 1
      ? urls.map((u, i) => `<button type="button" class="ghost srv-addr" data-addr="${i}" aria-pressed="${i === srvPick}"><code>${esc(u)}</code></button>`).join('')
        + `<p class="hint">${t('Se o celular não abrir, tente outro endereço.')}</p>`
      : urls.map((u) => `<code>${esc(u)}</code>`).join('<br>');
    $('#cfg-srv-info').innerHTML = st.running
      ? `<div class="srv-info${urls.length > 1 ? ' multi' : ''}">${qr ? `<img src="${qr}" alt="QR">` : ''}<div><p>${t('Abra no celular ou em outro computador:')}</p>
         ${addrs}${st.hasPin ? `<p class="hint">${t('Será pedido o PIN.')}</p>` : ''}</div></div>`
      : '';
  }
  const applyServer = async () => {
    const r = await App.SetServer($('#cfg-srv-on').checked, parseInt($('#cfg-srv-port').value) || 8787);
    showResult(r);
    if (!r.ok) $('#cfg-srv-on').checked = false;
    renderServer(await App.GetServerStatus());
  };
  $('#cfg-srv-on').onchange = applyServer;
  $('#cfg-srv-info').addEventListener('click', (e) => {
    const b = e.target.closest('[data-addr]');
    if (!b || !srvStatus) return;
    srvPick = Number(b.dataset.addr);
    renderServer(srvStatus);
  });
  $('#cfg-srv-port').onchange = () => { if ($('#cfg-srv-on').checked) applyServer(); };
  $('#cfg-srv-pin-show').onclick = async () => {
    srvPinShown = !srvPinShown;
    renderServer(await App.GetServerStatus());
  };
  $('#cfg-srv-pin-new').onclick = async () => {
    if (!(await confirmDialog(t('Criar outro PIN'), t('Os celulares e computadores que já entraram vão pedir o PIN novo.'), t('Criar PIN novo')))) return;
    showResult(await App.NewServerPIN());
    srvPinShown = true; // mostra o novo para a pessoa anotar
    renderServer(await App.GetServerStatus());
  };

  // integração com sites
  function renderBridge(st) {
    $('#cfg-bridge-on').checked = st.enabled;
    $('#cfg-bridge-info').textContent = st.error ? st.error
      : st.running ? `Ligada em ${st.url}. Só este computador alcança esse endereço.` : 'Desligada.';
    $('#cfg-bridge-info').classList.toggle('field-err', !!st.error);
    const sites = st.origins.length
      ? `<p class="small muted">${t('Sites que podem imprimir:')}</p>` + st.origins.map((o) => `<div class="net-row"><b translate="no" title="${esc(o)}">${esc(o.replace(/^https?:\/\//, ''))}</b>
          <span class="muted small" translate="no" title="${esc(o)}">${esc(o)}</span><button class="ghost danger" data-site="${esc(o)}" aria-label="Remover ${esc(o)}">Remover</button></div>`).join('')
      : (st.enabled ? `<p class="small muted">${t('Nenhum site liberado ainda. Quando um site pedir, o app pergunta.')}</p>` : '');
    // recusados há pouco: dá para perguntar de novo sem esperar os 2 minutos
    const denied = (st.denied || []).length
      ? `<p class="small muted">${t('Recusados há pouco:')}</p>` + st.denied.map((o) => `<div class="net-row"><span translate="no" title="${esc(o)}">${esc(o)}</span>
          <button class="ghost" data-forgive="${esc(o)}">${t('Perguntar de novo')}</button></div>`).join('')
      : '';
    $('#cfg-bridge-sites').innerHTML = sites + denied;
  }
  h.renderBridge = async () => renderBridge(await App.GetBridgeStatus());
  $('#cfg-bridge-on').onchange = async () => {
    showResult(await App.SetBridge($('#cfg-bridge-on').checked));
    renderBridge(await App.GetBridgeStatus());
  };
  $('#cfg-bridge-sites').addEventListener('click', async (e) => {
    const f = e.target.closest('[data-forgive]')?.dataset.forgive;
    if (f) {
      showResult(await App.ForgiveBridgeOrigin(f));
      renderBridge(await App.GetBridgeStatus());
      return;
    }
    const o = e.target.closest('[data-site]')?.dataset.site;
    if (!o) return;
    if (!(await confirmDialog(t('Remover site'), `${o} ${t('não vai mais poder imprimir por aqui. Se pedir de novo, o app pergunta outra vez.')}`, t('Remover'), true))) return;
    showResult(await App.RemoveBridgeOrigin(o));
    renderBridge(await App.GetBridgeStatus());
  });
  $('#cfg-bridge-doc').onclick = () => BrowserOpenURL('https://gabrielfelizardoo.github.io/OficinaZPL/integracao.html');

  // modo Browser Print
  function renderBrowserPrint(st) {
    $('#cfg-bp-on').checked = st.enabled;
    $('#cfg-bp-info').textContent = st.error ? st.error
      : st.running ? t('Ligado nas portas 9100 e 9101. Só este computador alcança esses endereços.') : t('Desligado.');
    $('#cfg-bp-info').classList.toggle('field-err', !!st.error);
    $('#cfg-bp-setup').disabled = !st.running;
    const log = st.log || [];
    $('#cfg-bp-log').innerHTML = log.length
      ? `<p class="small muted">${t('O que os sites pediram:')}</p>` + log.map((ev) => `<div class="${ev.ok ? 'ok' : 'err'}">${esc(ev.time)} · <b translate="no">${esc(ev.site)}</b> · ${esc(ev.what)}</div>`).join('')
      : (st.running ? `<p class="small muted">${t('Nenhum pedido ainda. Abra o site e mande imprimir: cada pedido aparece aqui.')}</p>` : '');
  }
  $('#cfg-bp-on').onchange = async () => {
    showResult(await App.SetBrowserPrint($('#cfg-bp-on').checked));
    renderBrowserPrint(await App.GetBrowserPrintStatus());
  };
  $('#cfg-bp-setup').onclick = () => App.OpenBrowserPrintSetup();
  EventsOn('browserprint', async () => renderBrowserPrint(await App.GetBrowserPrintStatus()));

  // tema: muda na hora, sem reabrir
  $('#cfg-theme').onchange = () => h.setTheme($('#cfg-theme').value);

  // idioma
  $('#cfg-language').onchange = async () => {
    const s = await App.GetSettings();
    s.language = $('#cfg-language').value;
    await App.SaveSettings(s);
    location.reload();
  };

  return { show: load };
}
