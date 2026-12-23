import './style.css';
import * as App from '../wailsjs/go/main/App';
import { OnFileDrop, EventsOn } from '../wailsjs/runtime/runtime';
import { initDesigner } from './designer.js';
import { criarGravacao } from './gravacao.js';
import { initStation } from './station.js';
import { initConfig } from './config.js';
import { initSizes, calibText, sizeLabel } from './sizes.js';
import { initFolders } from './libfolders.js';
import { initUpdate } from './update.js';
import { initNews } from './novidades.js';
import { importPDF } from './pdfimport.js';
import { t, initI18n } from './i18n.js';
import { icon } from './icons.js';

// Botões fixos com ícone: o desenho entra antes do texto.
document.querySelectorAll('[data-ico]').forEach((b) => b.insertAdjacentHTML('afterbegin', icon(b.dataset.ico)));

// ---------- utilidades ----------
const $ = (s) => document.querySelector(s);
const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const mm = (v) => (Math.round(v * 10) / 10).toString().replace('.', ',');

let toastTimer;
function toast(msg, kind = '') {
  if (!msg) return;
  msg = String(msg).replace(/^Error:\s*/, '');
  msg = msg.charAt(0).toUpperCase() + msg.slice(1);
  const t = $('#toast');
  t.setAttribute('aria-live', kind === 'error' ? 'assertive' : 'polite');
  t.textContent = msg;
  t.className = 'toast ' + kind;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => t.classList.add('hidden'), kind === 'error' ? 8000 : kind === 'warn' ? 6000 : 4500);
}
// partial: deu certo só em parte (alguns arquivos ou impressões não entraram). Aviso, nem verde nem erro.
function showResult(r) {
  if (r && r.message) toast(r.message, r.partial ? 'warn' : r.ok ? 'ok' : 'error');
}
// Número sem "(s)": "1 etiqueta", "3 etiquetas".
const plural = (n, one, many) => `${Number(n).toLocaleString('pt-BR')} ${n === 1 ? one : many}`;
// Acentos e maiúsculas não contam na busca.
const norm = (s) => String(s ?? '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();

// onDismiss roda quando o modal fecha sem resposta (Esc, clique fora, outro modal por cima),
// para quem está esperando o diálogo não ficar esperando para sempre.
let modalDismiss = null;
let modalReturn = null; // onde o foco estava antes da janela abrir
const focusables = (root) => [...root.querySelectorAll('button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])')]
  .filter((el) => !el.disabled && el.offsetParent !== null);
function openModal(html, cls = '', onDismiss = null) {
  const pending = modalDismiss;
  modalDismiss = null;
  if (pending) pending();
  const box = $('#modal-box');
  if ($('#modal').classList.contains('hidden')) modalReturn = document.activeElement;
  box.className = 'modal-box ' + cls;
  box.innerHTML = html;
  const title = box.querySelector('h2');
  if (title) { title.id = 'modal-title'; box.setAttribute('aria-labelledby', 'modal-title'); } else box.removeAttribute('aria-labelledby');
  $('#modal').classList.remove('hidden');
  modalDismiss = onDismiss;
  // o foco entra na janela: no primeiro campo, ou no botão principal
  requestAnimationFrame(() => {
    if (box.contains(document.activeElement)) return;
    const first = box.querySelector('.modal-body input, .modal-body textarea, .modal-body select') || box.querySelector('.modal-foot .primary, .modal-foot .danger-fill') || focusables(box)[0];
    first?.focus();
  });
  return box;
}
function closeModal() {
  $('#modal').classList.add('hidden');
  $('#modal-box').innerHTML = '';
  const pending = modalDismiss;
  modalDismiss = null;
  if (pending) pending();
  if (modalReturn && document.contains(modalReturn)) modalReturn.focus();
  modalReturn = null;
}
// Tab não sai da janela aberta
document.addEventListener('keydown', (e) => {
  if (e.key !== 'Tab' || $('#modal').classList.contains('hidden')) return;
  const list = focusables($('#modal-box'));
  if (!list.length) return;
  const first = list[0], last = list[list.length - 1];
  if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); }
  else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
  else if (!$('#modal-box').contains(document.activeElement)) { e.preventDefault(); first.focus(); }
});
$('#modal').addEventListener('click', (e) => { if (e.target.id === 'modal') closeModal(); });
document.addEventListener('keydown', (e) => { if (e.key === 'Escape') closeModal(); });

function confirmDialog(title, text, okLabel = 'Confirmar', danger = false, bodyHTML = '') {
  return new Promise((resolve) => {
    const box = openModal(`
      <div class="modal-head"><h2>${esc(title)}</h2></div>
      <div class="modal-body">${bodyHTML || `<p>${esc(text)}</p>`}</div>
      <div class="modal-foot">
        <button data-a="no">Cancelar</button>
        <button data-a="yes" class="${danger ? 'danger-fill' : 'primary'}">${esc(okLabel)}</button>
      </div>`, 'small', () => resolve(false));
    box.querySelector('[data-a=no]').onclick = () => { resolve(false); closeModal(); };
    box.querySelector('[data-a=yes]').onclick = () => { resolve(true); closeModal(); };
    // Em ações perigosas (excluir, descartar) o foco fica em Cancelar: Enter não apaga nada sem querer.
    box.querySelector(danger ? '[data-a=no]' : '[data-a=yes]').focus();
  });
}

// ---------- conferência antes de imprimir ----------
// Acima disso, ou com rolos misturados, ou repetindo a mesma impressão, o app pergunta antes.
const BIG_JOB = 50;
const unitWord = (plan, n = plan.count) => (plan.unit === 'linha' ? plural(n, 'linha', 'linhas') : plural(n, 'etiqueta', 'etiquetas'));
const hhmm = () => new Date().toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });
const printerName = () => $('#printer').value || '';

// Texto do botão: "Imprimir 301 etiquetas".
function printLabel(plan) {
  return plan && plan.count > 0 ? `Imprimir ${unitWord(plan)}` : 'Imprimir';
}
// Linha ao lado do botão: para onde vai e em que rolo.
function targetText(plan) {
  if (!plan || !plan.count) return '';
  const parts = [plan.printer || 'nenhuma impressora escolhida'];
  if (plan.roll) parts.push('rolo ' + plan.roll);
  return parts.join(' · ');
}
// Impressora salva que não existe mais: não imprime por ela por engano; a pessoa escolhe outra.
let missingPrinter = '';
function paintPrintButton(btn, target, plan) {
  if (missingPrinter) {
    btn.textContent = 'Imprimir';
    btn.disabled = true;
    target.textContent = t('Escolha outra impressora');
    target.title = target.textContent;
    return;
  }
  btn.textContent = printLabel(plan);
  btn.disabled = !plan || !plan.count;
  target.textContent = targetText(plan);
  target.title = target.textContent;
}

// Pergunta antes de imprimir quando vale a pena. again = hora em que este mesmo trabalho já saiu.
function confirmPrint(plan, again = '', title = '') {
  const warnings = plan.warnings || [];
  if (plan.count <= BIG_JOB && !warnings.length && !again) return Promise.resolve(true);
  const facts = [
    ['Impressora', plan.printer || 'nenhuma escolhida'],
    ['Rolo', plan.roll || 'o tamanho que cada etiqueta declara'],
    ['Quantidade', unitWord(plan) + (plan.separators ? ` (inclui ${plural(plan.separators, 'separador', 'separadores')})` : '')],
  ];
  const body = `<dl class="print-facts">${facts.map(([k, v]) => `<dt>${esc(k)}</dt><dd>${esc(v)}</dd>`).join('')}</dl>
    ${again ? `<p class="print-warn">Esta mesma impressão já foi enviada às ${esc(again)}.</p>` : ''}
    ${warnings.map((w) => `<p class="print-warn">${esc(w)}</p>`).join('')}`;
  return confirmDialog(title || `Imprimir ${unitWord(plan)}?`, '', again ? 'Imprimir de novo' : `Imprimir ${plan.count.toLocaleString('pt-BR')}`, false, body);
}

// ---------- estado ----------
let settings = null;
let files = [];               // FileView[]
const selected = new Map();   // fileId -> Set(index)
let lastClicked = null;       // {fileId, index}
let queue = [];               // [{id, name, quantity}]
let libItems = [];
let libTag = '';

// ---------- abas ----------
let designer = null;
function switchTab(name, arg) {
  document.body.dataset.tab = name;
  document.querySelectorAll('.tab').forEach((x) => {
    const on = x.dataset.tab === name;
    x.classList.toggle('active', on);
    x.setAttribute('aria-selected', on ? 'true' : 'false');
    x.tabIndex = on ? 0 : -1;
  });
  document.querySelectorAll('.pane').forEach((p) => p.classList.toggle('active', p.id === 'tab-' + name));
  $('#actionbar').classList.toggle('hidden', name !== 'arquivos' || files.length === 0);
  if (name === 'biblioteca') loadLibrary();
  if (name === 'historico') loadHistory();
  if (name === 'criador' && designer) designer.show();
  if (name === 'estacao' && station) station.show();
  if (name === 'config' && config) config.show();
  if (name === 'tamanhos' && sizes) sizes.show(arg);
}
let station = null, config = null, sizes = null;
document.querySelectorAll('.tab').forEach((b) => {
  b.id = 'tabbtn-' + b.dataset.tab;
  b.setAttribute('aria-controls', 'tab-' + b.dataset.tab);
  $('#tab-' + b.dataset.tab).setAttribute('aria-labelledby', b.id);
  b.onclick = () => switchTab(b.dataset.tab);
});
// setas, Home e End andam entre as abas (padrão de abas do teclado)
$('.tabs').addEventListener('keydown', (e) => {
  const tabs = [...document.querySelectorAll('.tab')];
  const i = tabs.indexOf(document.activeElement);
  if (i < 0) return;
  const next = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: tabs.length - 1 }[e.key];
  if (next === undefined) return;
  e.preventDefault();
  const t = tabs[(next + tabs.length) % tabs.length];
  t.focus();
  switchTab(t.dataset.tab);
});

// Painel de ajustes recolhível: dá espaço à biblioteca em janela pequena. Aberto por padrão.
const SIDE_KEY = 'oficina.ajustes.recolhido';
function setSideOpen(open) {
  document.body.classList.toggle('side-closed', !open);
  const b = $('#side-toggle');
  b.setAttribute('aria-expanded', String(open));
  b.textContent = open ? t('Recolher ajustes') : t('Ajustes');
  if (open) b.removeAttribute('title'); else b.title = t('Mostrar os ajustes de impressão');
  localStorage.setItem(SIDE_KEY, open ? '0' : '1');
}
$('#side-toggle').onclick = () => setSideOpen($('#side-toggle').getAttribute('aria-expanded') !== 'true');
setSideOpen(localStorage.getItem(SIDE_KEY) !== '1');

// ---------- impressoras e preferências ----------
async function loadPrinters() {
  const list = await App.Printers();
  settings = await App.GetSettings();
  const sel = $('#printer');
  const saved = settings.printer || '';
  missingPrinter = saved && !list.includes(saved) ? saved : '';
  // a salva aparece marcada, com aviso, até a pessoa escolher outra
  const missing = missingPrinter
    ? `<option value="${esc(missingPrinter)}" translate="no" data-missing="1">${esc(missingPrinter)} ${esc(t('(não encontrada)'))}</option>`
    : '';
  sel.innerHTML = list.length || missing
    ? missing + list.map((p) => `<option value="${esc(p)}" translate="no">${esc(p)}</option>`).join('')
    : '<option value="">Nenhuma impressora encontrada</option>';
  sel.value = saved;
}
$('#refresh-printers').onclick = loadPrinters;
$('#printer').onchange = () => {
  settings.printer = $('#printer').value;
  missingPrinter = '';
  $('#printer').querySelector('[data-missing]')?.remove();
  save(); refreshPlans();
};
// Tema: "" segue o sistema; "claro" ou "escuro" fixa.
function applyTheme(v) {
  if (v) document.documentElement.dataset.theme = v;
  else delete document.documentElement.dataset.theme;
}
function refreshPlans() {
  updateSummary();
  updateQueue();
  designer?.refreshTarget?.();
}

function fillSettings() {
  settings.pdf = settings.pdf || { mode: 'etiqueta', widthMM: 100, heightMM: 150 };
  fillPresets();
  $('#separator').value = settings.separator || 'nenhum';
  $('#speed').value = String(settings.speed || 0);
  $('#darkness').value = String(settings.darkness || 0);
  $('#pdf-mode').value = settings.pdf.mode || 'etiqueta';
  $('#pdf-w').value = settings.pdf.widthMM || 100;
  $('#pdf-h').value = settings.pdf.heightMM || 150;
  refreshSettingsUI();
}

// "Tamanho / rolo": automático + os rolos cadastrados em Tamanhos e calibração.
function fillPresets() {
  const sizes = settings.sizes || [];
  $('#preset').innerHTML = `<option value="auto">${esc(t('Usar o do arquivo (automático)'))}</option>` +
    sizes.map((l) => `<option value="${esc(l.id)}" translate="no">${esc(l.name)} – ${esc(sizeLabel(l))}</option>`).join('');
  if (!sizes.some((l) => l.id === settings.preset)) settings.preset = 'auto';
  $('#preset').value = settings.preset;
}

function refreshSettingsUI() {
  $('#pdf-custom').classList.toggle('hidden', settings.pdf.mode !== 'personalizado');
  // Ajuste de posição: o da impressora escolhida com o rolo escolhido.
  const roll = (settings.sizes || []).find((l) => l.id === settings.preset);
  const p = printerName();
  const c = calibText((settings.calibration || {})[`${p}|${roll ? roll.id : 'auto'}`], t);
  $('#cal-who').textContent = p ? `${p} + ${roll ? roll.name : t('tamanho do arquivo')}` : t('Escolha uma impressora');
  $('#cal-val').textContent = c.zero ? t('Sem ajuste') : [c.side !== t('sem ajuste') ? c.side : '', c.height !== t('sem ajuste') ? c.height : ''].filter(Boolean).join(' · ');
  $('#cal-open').textContent = roll ? t('Calibrar…') : t('Escolha um rolo para calibrar');
  $('#cal-open').disabled = !roll;
  $('#preset-hint').textContent = settings.preset === 'auto'
    ? 'Usa o tamanho que vem no arquivo. Se não houver, a prévia mostra só a área com conteúdo.'
    : 'O tamanho vai junto com cada etiqueta (o do arquivo, se existir, continua valendo).';
}

// As preferências são gravadas na hora, em ordem (gravacao.js). Quem imprime, exporta ou
// confere espera settingsSaved() antes, para não usar o ajuste antigo.
const gravacao = criarGravacao((copia) => App.SaveSettings(copia), (msg) => toast(msg, 'error'));
const settingsSaved = () => gravacao.esperar();
let saveTimer;
function save(redraw = false) {
  refreshSettingsUI();
  gravacao.salvar(settings);
  // só o redesenho espera os 200 ms
  clearTimeout(saveTimer);
  saveTimer = setTimeout(async () => {
    await settingsSaved();
    if (redraw) {
      await reloadFiles();
      updateQueue();
    } else {
      updateSummary();
      updateQueue();
    }
  }, 200);
}

$('#preset').onchange = () => { settings.preset = $('#preset').value; save(true); };
$('#cal-open').onclick = () => { switchTab('tamanhos', settings.preset); };
// Rolos ou calibração mudaram na aba própria: recarrega as preferências e redesenha.
window.addEventListener('oficina:rolos', async () => {
  const fresh = await App.GetSettings();
  settings.sizes = fresh.sizes;
  settings.calibration = fresh.calibration;
  settings.preset = fresh.preset;
  fillPresets();
  refreshSettingsUI();
  await reloadFiles();
  updateQueue();
});
$('#separator').onchange = () => { settings.separator = $('#separator').value; save(); updateQueue(); };
// densidade de 1 a 15, como no painel das térmicas; 8 é o normal
$('#darkness').insertAdjacentHTML('beforeend', Array.from({ length: 15 }, (_, i) => i + 1)
  .map((d) => `<option value="${d}">${d}${d === 8 ? ' (normal)' : d === 1 ? ' (mais clara)' : d === 15 ? ' (mais escura)' : ''}</option>`).join(''));
$('#speed').onchange = () => { settings.speed = parseInt($('#speed').value) || 0; save(); };
$('#darkness').onchange = () => { settings.darkness = parseInt($('#darkness').value) || 0; save(); };
$('#pdf-mode').onchange = () => { settings.pdf.mode = $('#pdf-mode').value; save(); };
['pdf-w', 'pdf-h'].forEach((id) => {
  $('#' + id).onchange = () => {
    settings.pdf.widthMM = parseFloat($('#pdf-w').value) || 100;
    settings.pdf.heightMM = parseFloat($('#pdf-h').value) || 150;
    save();
  };
});

$('#tool-test').onclick = async () => { await settingsSaved(); showResult(await App.PrintTest()); };
$('#tool-feed').onclick = async () => { await settingsSaved(); showResult(await App.FeedLabel()); };
$('#tool-cal').onclick = async () => { await settingsSaved(); showResult(await App.Calibrate()); };

// ---------- abrir arquivos ----------
async function afterAdd(res) {
  showResult(res);
  await reloadFiles(true);
}
// Abre caminhos: PDFs passam pela conversão; o resto é lido direto.
async function openPaths(paths) {
  if (!paths || !paths.length) return;
  const pdfs = paths.filter((p) => /\.pdf$/i.test(p));
  const others = paths.filter((p) => !/\.pdf$/i.test(p));
  if (others.length) showResult(await App.AddPaths(others));
  for (const p of pdfs) await importPDF(p, helpers);
  await reloadFiles(true);
}
// Atalho só para testes no modo de desenvolvimento (não existe no app compilado).
if (import.meta.env.DEV) window.__ozpl = { openPaths };
$('#choose-files').onclick = async () => openPaths(await App.ChoosePaths());
$('#choose-more').onclick = async () => openPaths(await App.ChoosePaths());
$('#clear-files').onclick = async () => { await App.ClearFiles(); selected.clear(); await reloadFiles(); };

OnFileDrop((x, y, paths) => {
  document.body.classList.remove('dragging');
  openPaths(paths);
}, false);
// Arrastar algo de dentro da própria tela (imagem de etiqueta, texto) não é soltar arquivo:
// o sistema trataria como arquivo e o app fecharia. Só arquivos vindos de fora entram por aqui.
document.addEventListener('dragstart', (e) => e.preventDefault());
window.addEventListener('dragover', (e) => { e.preventDefault(); document.body.classList.add('dragging'); });
window.addEventListener('dragleave', (e) => { if (!e.relatedTarget) document.body.classList.remove('dragging'); });
window.addEventListener('drop', () => document.body.classList.remove('dragging'));
EventsOn('arquivos', (res) => afterAdd(res));
EventsOn('pdfs', (paths) => openPaths(paths));
// Um site pediu para imprimir: quem está no computador decide.
// O app manda um pedido por vez (os outros esperam na fila dele); origin vazio = nenhum aberto.
// "Permitir" só funciona 1 s depois de a pergunta aparecer (ou de o app voltar para a frente):
// um clique que era para outra coisa não autoriza o site.
const BRIDGE_ARM_MS = 1000;
let bridgeHead = ''; // pedido que o app quer mostrar
let bridgeShown = ''; // pedido que está na tela
let bridgeArm = null;
function armBridgeAllow() {
  const yes = $('#modal-box [data-a=yes]');
  if (!bridgeShown || !yes) return;
  yes.disabled = true;
  clearTimeout(bridgeArm);
  bridgeArm = setTimeout(() => { yes.disabled = false; }, BRIDGE_ARM_MS);
}
function showBridgeRequest(origin) {
  // O endereço inteiro, com http/https, dentro de <code>: a tradução da tela não mexe nele.
  const insecure = /^http:\/\//i.test(origin);
  const box = openModal(`
    <div class="modal-head"><h2>Um site quer imprimir</h2></div>
    <div class="modal-body">
      <p class="bridge-site"><code>${esc(origin)}</code></p>
      ${insecure ? '<p><span class="badge warn">Não seguro (http)</span> Este site não usa https: alguém na mesma rede pode se passar por ele.</p>' : ''}
      <p>quer mandar etiquetas para a impressora deste computador pelo OficinaZPL.</p>
      <p class="hint">Só permita sites que você usa e conhece. Dá para tirar a permissão depois em Configurações → Integração com sites.</p>
    </div>
    <div class="modal-foot"><button data-a="no">Recusar</button><button data-a="yes" class="primary" disabled>Permitir</button></div>`, 'small',
  () => {
    // Esc ou clique fora: recusa. Outra janela abriu por cima: a pergunta volta quando ela fechar.
    bridgeShown = '';
    clearTimeout(bridgeArm);
    if ($('#modal').classList.contains('hidden')) { bridgeHead = ''; App.BridgeDecide(origin, false); }
  });
  bridgeShown = origin;
  armBridgeAllow();
  const answer = (allow) => {
    if (allow && box.querySelector('[data-a=yes]').disabled) return;
    bridgeShown = bridgeHead = '';
    clearTimeout(bridgeArm);
    App.BridgeDecide(origin, allow);
    modalDismiss = null;
    closeModal();
    config?.renderBridge?.();
    if (allow) toast(`${origin} pode imprimir por aqui.`, 'ok');
  };
  box.querySelector('[data-a=no]').onclick = () => answer(false);
  box.querySelector('[data-a=yes]').onclick = () => answer(true);
  requestAnimationFrame(() => box.querySelector('[data-a=no]').focus());
}
EventsOn('ponte-pedido', (origin) => {
  config?.renderBridge?.(); // a lista de recusados pode ter mudado
  bridgeHead = String(origin || '');
  if (bridgeShown === bridgeHead) return; // a mesma pergunta já está na tela (ou nenhuma)
  if (bridgeShown) { // a pergunta da tela acabou (respondida ou sem resposta a tempo)
    modalDismiss = null;
    bridgeShown = '';
    clearTimeout(bridgeArm);
    if (bridgeHead) showBridgeRequest(bridgeHead); else closeModal();
    return;
  }
  // Com outra janela aberta, a pergunta espera ela fechar (sem atropelar o que a pessoa faz).
  if (bridgeHead && $('#modal').classList.contains('hidden')) showBridgeRequest(bridgeHead);
});
new MutationObserver(() => {
  if (bridgeHead && !bridgeShown && $('#modal').classList.contains('hidden')) showBridgeRequest(bridgeHead);
}).observe($('#modal'), { attributes: true, attributeFilter: ['class'] });
window.addEventListener('focus', armBridgeAllow);
document.addEventListener('visibilitychange', () => { if (!document.hidden) armBridgeAllow(); });
EventsOn('progresso', (done, total) => toast(`${t('Gerando PDF…')} ${done.toLocaleString()} / ${total.toLocaleString()}`));

// ---------- lista de arquivos e grade ----------
const groupColor = (g) => (g < 0 ? 'transparent' : `hsl(${(g * 67) % 360} 70% 55%)`);

let observer = null;
function onVisible(entries) {
  for (const e of entries) {
    if (!e.isIntersecting) continue;
    const el = e.target;
    observer.unobserve(el);
    App.Thumb(el.dataset.file, parseInt(el.dataset.index), 340)
      .then((src) => { el.innerHTML = `<img src="${src}" alt="">`; })
      .catch(() => { el.innerHTML = '<span class="loading">não deu para desenhar</span>'; });
  }
}

async function reloadFiles(selectNew = false) {
  const prev = new Set(files.map((f) => f.id));
  files = await App.Files();
  for (const f of files) {
    if (!selected.has(f.id)) {
      selected.set(f.id, new Set(selectNew || !prev.has(f.id) ? f.labels.map((l) => l.index) : []));
    }
  }
  for (const id of [...selected.keys()]) if (!files.find((f) => f.id === id)) selected.delete(id);
  renderFiles();
}

function renderFiles() {
  const has = files.length > 0;
  $('#dropzone').classList.toggle('hidden', has);
  $('#files-toolbar').classList.toggle('hidden', !has);
  $('#actionbar').classList.toggle('hidden', !has || !$('#tab-arquivos').classList.contains('active'));
  if (observer) observer.disconnect();
  observer = new IntersectionObserver(onVisible, { root: $('.content'), rootMargin: '400px' });

  let n = 0;
  $('#files').innerHTML = files.map((f) => {
    const stats = f.columns > 1
      ? `${plural(f.units, 'etiqueta', 'etiquetas')} em ${plural(f.rows, 'linha', 'linhas')} · ${plural(f.unique, 'diferente', 'diferentes')} · ${plural(f.columns, 'coluna', 'colunas')}`
      : `${plural(f.rows, 'etiqueta', 'etiquetas')} · ${plural(f.unique, 'diferente', 'diferentes')}`;
    const seps = f.labels.filter((l) => l.isSeparator).length;
    const cards = f.labels.map((l) => {
      n++;
      const sel = selected.get(f.id)?.has(l.index);
      const title = l.isSeparator ? 'Separador' : (l.sku ? 'SKU ' + l.sku : l.title);
      return `<div class="card${sel ? ' selected' : ''}" translate="no" data-file="${esc(f.id)}" data-index="${esc(l.index)}" data-n="${esc(n)}" title="${esc(l.title)}"
        role="checkbox" tabindex="0" aria-checked="${sel ? 'true' : 'false'}" aria-label="Etiqueta ${n}: ${esc(title)}">
        <div class="check" aria-hidden="true">${sel ? '✓' : ''}</div>
        <div class="thumb" data-file="${esc(f.id)}" data-index="${esc(l.index)}"><span class="loading" translate="yes">carregando…</span></div>
        <div class="meta"><span class="num">${n}</span><span class="title" translate="no">${esc(title)}</span></div>
        <div class="stripe" style="background:${groupColor(l.group)}"></div>
      </div>`;
    }).join('');
    return `<section class="file" data-file="${esc(f.id)}">
      <div class="file-head">
        <span class="file-name" translate="no" title="${esc(f.name)}">${esc(f.name)}</span>
        <span class="file-stats">${stats}</span>
        ${seps ? `<span class="badge">${plural(seps, 'separador', 'separadores')}</span>` : ''}
        ${!f.hasSize && settings.preset === 'auto' ? '<span class="badge warn" title="Escolha o tamanho do rolo no painel ao lado">sem tamanho no arquivo</span>' : ''}
        <span class="grow"></span>
        <button data-act="save" data-file="${esc(f.id)}">Salvar na biblioteca…</button>
        <button data-act="remove" data-file="${esc(f.id)}" class="ghost" title="Fechar este arquivo" aria-label="Fechar ${esc(f.name)}">${icon('fechar')}</button>
      </div>
      <div class="grid">${cards || `<div class="empty">Sem etiquetas</div>`}</div>
    </section>`;
  }).join('');
  document.querySelectorAll('.card .thumb').forEach((el) => observer.observe(el));
  updateSummary();
}

// Espaço ou Enter marca/desmarca o cartão com foco, como um clique
$('#files').addEventListener('keydown', (e) => {
  const card = e.target.closest('.card[data-file]');
  if (!card || e.target !== card || (e.key !== ' ' && e.key !== 'Enter')) return;
  e.preventDefault();
  card.dispatchEvent(new MouseEvent('click', { bubbles: true, shiftKey: e.shiftKey }));
});
$('#files').addEventListener('click', async (e) => {
  const btn = e.target.closest('button[data-act]');
  if (btn) {
    if (btn.dataset.act === 'remove') { await App.RemoveFile(btn.dataset.file); await reloadFiles(); }
    if (btn.dataset.act === 'save') openSaveDialog(btn.dataset.file);
    return;
  }
  const card = e.target.closest('.card');
  if (!card) return;
  const fileId = card.dataset.file, index = parseInt(card.dataset.index);
  const set = selected.get(fileId);
  if (e.shiftKey && lastClicked && lastClicked.fileId === fileId) {
    const [a, b] = [lastClicked.index, index].sort((x, y) => x - y);
    const on = !set.has(index);
    for (let i = a; i <= b; i++) on ? set.add(i) : set.delete(i);
  } else {
    set.has(index) ? set.delete(index) : set.add(index);
  }
  lastClicked = { fileId, index };
  syncCards();
});

$('#files').addEventListener('dblclick', async (e) => {
  const card = e.target.closest('.card');
  if (!card) return;
  const f = files.find((x) => x.id === card.dataset.file);
  const l = f.labels[parseInt(card.dataset.index)];
  const box = openModal(`<div class="modal-head"><h2>Etiqueta ${card.dataset.n}</h2><p translate="no">${esc(f.name)}${l.sku ? ' · SKU ' + esc(l.sku) : ''}</p></div>
    <div class="modal-body"><div class="muted">desenhando…</div></div>
    <div class="modal-foot"><button data-a="close">Fechar</button></div>`, 'preview');
  box.querySelector('[data-a=close]').onclick = closeModal;
  try {
    const src = await App.Thumb(f.id, l.index, 900);
    box.querySelector('.modal-body').innerHTML = `<img src="${src}" alt="">`;
  } catch {
    box.querySelector('.modal-body').textContent = 'Não consegui desenhar esta etiqueta.';
  }
});

function syncCards() {
  document.querySelectorAll('.card[data-file]').forEach((c) => {
    const on = selected.get(c.dataset.file)?.has(parseInt(c.dataset.index));
    c.classList.toggle('selected', !!on);
    c.setAttribute('aria-checked', on ? 'true' : 'false');
    c.querySelector('.check').textContent = on ? '✓' : '';
  });
  updateSummary();
}

function selection() {
  return files.map((f) => ({ fileId: f.id, indices: [...(selected.get(f.id) || [])].sort((a, b) => a - b) }))
    .filter((s) => s.indices.length);
}

let summaryTimer;
let lastFilePrint = null; // { sig, at }: o último trabalho de Arquivos que saiu
const filePrintSig = (sel, n) => JSON.stringify([sel, n, printerName()]);
function updateSummary() {
  clearTimeout(summaryTimer);
  summaryTimer = setTimeout(async () => {
    const sel = selection();
    const count = sel.reduce((n, s) => n + s.indices.length, 0);
    if (!count) {
      $('#sel-summary').textContent = 'Nenhuma etiqueta selecionada';
      paintPrintButton($('#act-print'), $('#act-target'), null);
      return;
    }
    await settingsSaved();
    const [s, plan] = await Promise.all([App.Summary(sel), App.PlanPrint(sel, copies())]);
    $('#sel-summary').textContent = `${count} ${count === 1 ? 'selecionada' : 'selecionadas'}` +
      (s.separators ? ` · ${plural(s.separators, 'separador', 'separadores')} entre produtos` : '');
    paintPrintButton($('#act-print'), $('#act-target'), plan.error ? null : plan);
  }, 120);
}
$('#copies').addEventListener('input', updateSummary);

$('#sel-all').onclick = () => { files.forEach((f) => selected.set(f.id, new Set(f.labels.map((l) => l.index)))); syncCards(); };
$('#sel-none').onclick = () => { files.forEach((f) => selected.set(f.id, new Set())); syncCards(); };
$('#sel-range-apply').onclick = applyRange;
$('#sel-range').addEventListener('keydown', (e) => { if (e.key === 'Enter') applyRange(); });
// Números e intervalos: "1-5", "1 a 5", "3-1", "8", com vírgula, ponto e vírgula ou espaço.
// O limite é o total de etiquetas: um intervalo enorme não trava a tela.
function parseRange(txt, total) {
  const want = new Set(), bad = [];
  let passou = false;
  const joined = txt.trim().replace(/\s+a\s+/gi, '-').replace(/\s*[–—-]\s*/g, '-');
  for (const part of joined.split(/[,;\s]+/).filter(Boolean)) {
    const m = part.match(/^(\d+)(?:-(\d+))?$/);
    if (!m) { bad.push(part); continue; }
    const a = parseInt(m[1]), b = m[2] !== undefined ? parseInt(m[2]) : a;
    if (Math.max(a, b) > total) passou = true;
    const hi = Math.min(Math.max(a, b), total);
    for (let i = Math.max(1, Math.min(a, b)); i <= hi; i++) want.add(i);
  }
  return { want, bad, passou };
}
function applyRange() {
  const txt = $('#sel-range').value.trim();
  if (!txt) return;
  const total = files.reduce((k, f) => k + f.labels.length, 0);
  const { want, bad, passou } = parseRange(txt, total);
  if (bad.length) { toast(`Não entendi "${bad[0]}". Use algo como 1-5, 8`, 'error'); return; }
  if (passou) toast('Passou do total de etiquetas; o que sobrou foi ignorado.', 'warn');
  let n = 0;
  files.forEach((f) => {
    const set = new Set();
    f.labels.forEach((l) => { n++; if (want.has(n)) set.add(l.index); });
    selected.set(f.id, set);
  });
  syncCards();
}

const copies = () => Math.max(1, parseInt($('#copies').value) || 1);
async function busy(btn, fn) {
  btn.disabled = true;
  try { showResult(await fn()); } finally { btn.disabled = false; }
}
$('#act-print').onclick = async (e) => {
  const btn = e.currentTarget;
  const sel = selection(), n = copies();
  await settingsSaved();
  const plan = await App.PlanPrint(sel, n);
  if (plan.error) { toast(plan.error, 'error'); return; }
  const sig = filePrintSig(sel, n);
  const again = lastFilePrint && lastFilePrint.sig === sig ? lastFilePrint.at : '';
  if (!(await confirmPrint(plan, again))) return;
  btn.disabled = true;
  try {
    await settingsSaved();
    const r = await App.Print(sel, n);
    showResult(r);
    // saiu só uma parte: conta como feita, para o app perguntar antes de imprimir tudo de novo
    if (r.ok || r.partial) lastFilePrint = { sig, at: hhmm() };
  } finally { updateSummary(); }
};
$('#act-pdf').onclick = (e) => busy(e.target, async () => { await settingsSaved(); return App.ExportPDF(selection()); });
$('#act-zpl').onclick = (e) => busy(e.target, async () => { await settingsSaved(); return App.ExportZPL(selection(), copies()); });

// ---------- salvar na biblioteca ----------
async function openSaveDialog(fileId) {
  const f = files.find((x) => x.id === fileId);
  const chosen = [...(selected.get(fileId) || [])];
  const useSel = chosen.length > 0 && chosen.length < f.labels.length;
  let cands;
  try {
    cands = await App.Candidates(fileId, useSel ? chosen : []);
  } catch (err) { toast(String(err), 'error'); return; }
  if (!cands.length) { toast('Não há etiquetas para salvar (só separadores?).', 'error'); return; }
  const fresh = cands.filter((c) => !c.existingName).length;
  const box = openModal(`
    <div class="modal-head"><h2>Salvar na biblioteca</h2>
      <p>${plural(cands.length, 'etiqueta diferente', 'etiquetas diferentes')} ${useSel ? 'nas linhas selecionadas' : 'neste arquivo'}${f.columns > 1 ? ' (colunas já separadas)' : ''}. Marque as que quer salvar.</p></div>
    <div class="modal-body">
      <div class="field-row"><span class="muted small">Tags para todas:</span><input id="all-tags" placeholder="ex.: produto, moto"/></div>
      ${cands.map((c) => `
        <div class="cand${c.existingName ? ' disabled' : ''}" data-key="${esc(c.key)}">
          <input type="checkbox" ${c.existingName ? 'disabled' : 'checked'}>
          <div class="thumb" data-key="${esc(c.key)}"><span class="muted small">carregando…</span></div>
          <div class="fields">
            ${c.existingName ? `<div class="dup">⚠ Já está salva como “${esc(c.existingName)}”</div>` : ''}
            <input class="name" value="${esc(c.name)}" placeholder="Nome da etiqueta" ${c.existingName ? 'disabled' : ''}>
            <input class="tags" placeholder="Tags (separe por vírgula)" ${c.existingName ? 'disabled' : ''}>
            <div class="info">Aparece ${c.count}x${c.splittable ? '' : ' · não deu para separar as colunas; a linha inteira será salva'}</div>
            ${c.warning ? `<div class="dup">⚠ ${esc(c.warning)}</div>` : ''}
            <div class="result small"></div>
          </div>
        </div>`).join('')}
    </div>
    <div class="modal-foot">
      <span class="muted small grow">${plural(fresh, 'nova', 'novas')} · ${plural(cands.length - fresh, 'já salva', 'já salvas')}</span>
      <button data-a="cancel">Cancelar</button>
      <button data-a="save" class="primary" ${fresh ? '' : 'disabled'}>Salvar marcadas</button>
    </div>`);
  box.querySelectorAll('.thumb[data-key]').forEach((el) => {
    App.CandidateThumb(el.dataset.key, 300).then((src) => { el.innerHTML = `<img src="${src}" alt="">`; }).catch(() => { el.textContent = '—'; });
  });
  box.querySelector('[data-a=cancel]').onclick = closeModal;
  box.querySelector('[data-a=save]').onclick = async (e) => {
    const all = box.querySelector('#all-tags').value;
    const reqs = [...box.querySelectorAll('.cand')]
      .filter((c) => c.querySelector('input[type=checkbox]').checked)
      .map((c) => ({
        key: c.dataset.key,
        name: c.querySelector('.name').value,
        tags: [c.querySelector('.tags').value, all].filter(Boolean).join(','),
      }));
    if (!reqs.length) { toast('Marque pelo menos uma etiqueta.', 'error'); return; }
    e.target.disabled = true;
    const results = await App.SaveCandidates(reqs);
    let okN = 0;
    results.forEach((r) => {
      const row = box.querySelector(`.cand[data-key="${CSS.escape(r.key)}"]`);
      if (!row) return;
      const res = row.querySelector('.result');
      res.textContent = (r.ok ? '✓ ' : '⚠ ') + r.message;
      res.style.color = r.ok ? 'var(--ok)' : 'var(--danger)';
      if (r.ok) {
        okN++;
        row.classList.add('disabled');
        row.querySelectorAll('input').forEach((i) => { i.disabled = true; if (i.type === 'checkbox') i.checked = false; });
      }
    });
    e.target.disabled = false;
    toast(`${plural(okN, 'etiqueta salva', 'etiquetas salvas')} na biblioteca.`, okN ? 'ok' : 'error');
    if (okN === reqs.length) setTimeout(closeModal, 900);
  };
}

// ---------- biblioteca ----------
const folders = initFolders({ $, esc, t, toast, showResult, confirmDialog, openModal, closeModal,
  onChange: () => loadLibrary(), onSelect: () => renderLibrary() });

async function loadLibrary() {
  libItems = await App.LibraryItems();
  await folders.load(libItems);
  const tags = await App.LibraryTags();
  if (libTag && !tags.includes(libTag)) libTag = '';
  $('#lib-tags').innerHTML = tags.length
    ? [`<button class="chip${libTag ? '' : ' active'}" data-tag="">Todas</button>`,
       ...tags.map((t) => `<button class="chip${t === libTag ? ' active' : ''}" translate="no" data-tag="${esc(t)}">${esc(t)}</button>`)].join('')
    : '';
  queue = queue.filter((q) => libItems.find((i) => i.id === q.id));
  renderLibrary(true);
  updateQueue();
}

// A grade mostra as etiquetas aos poucos (LIB_PAGE por vez) e só desenha as miniaturas que
// aparecem na tela: com milhares de etiquetas a biblioteca continua leve.
const LIB_PAGE = 120;
let libList = [];
let libShown = 0;
let libThumbs = null;
let libMore = null;

const libCard = (it) => `
    <div class="card lib-card" data-id="${esc(it.id)}">
      <div class="thumb" data-lib="${esc(it.id)}"><span class="loading" translate="yes">carregando…</span></div>
      <div class="name-row">
        <div class="name" translate="no">${esc(it.name)}</div>
        <div class="card-tools">
          <button data-a="edit" class="ghost" title="Editar nome, tags e textos" aria-label="Editar ${esc(it.name)}">${icon('editar')}</button>
          <button data-a="del" class="ghost danger" title="Excluir da biblioteca" aria-label="Excluir ${esc(it.name)}">${icon('excluir')}</button>
        </div>
      </div>
      <div class="tags">${it.folder && it.folder !== folders.current() ? `<span class="badge folder" translate="no" title="${esc(it.folder.replaceAll('/', ' › '))}">${icon('pasta')}${esc(it.folder.slice(it.folder.lastIndexOf('/') + 1))}</span>` : ''}${hasVars(it) ? '<span class="badge var" title="Tem variáveis: valores pedidos ao imprimir">variáveis</span>' : ''}${it.hasDesign ? '<span class="badge">criador</span>' : ''}${it.tags.map((t) => `<span class="badge">${esc(t)}</span>`).join('')}
        ${it.widthMM && it.heightMM ? `<span class="badge">${mm(it.widthMM)} x ${mm(it.heightMM)} mm</span>` : ''}</div>
      <div class="actions">
        <input type="number" min="1" value="1" class="qty" title="Quantidade" aria-label="Quantidade de ${esc(it.name)}">
        <button data-a="add" class="soft">Adicionar</button>
      </div>
    </div>`;

// keep = manter quantas já estavam à mostra (depois de editar ou excluir, a grade não encolhe).
function renderLibrary(keep = false) {
  const q = norm($('#lib-search').value.trim());
  const before = libShown;
  libThumbs?.disconnect();
  libMore?.disconnect();
  libShown = 0;
  if (!libItems.length) {
    $('#lib-grid').innerHTML = '<div class="empty">A biblioteca está vazia.<br>Abra um arquivo na aba <b>Arquivos</b> e use “Salvar na biblioteca…”.</div>';
    return;
  }
  libList = libItems.filter((it) =>
    folders.matches(it) &&
    (!libTag || it.tags.includes(libTag)) &&
    (!q || norm(it.name).includes(q) || it.tags.some((t) => norm(t).includes(q)) || norm(it.folder || '').includes(q)));
  if (!libList.length) {
    $('#lib-grid').innerHTML = folders.current() !== '*' && !q && !libTag
      ? '<div class="empty">Esta pasta está vazia.<br>Arraste etiquetas até ela, ou escolha a pasta na janela de editar (lápis).</div>'
      : '<div class="empty">Nada encontrado.</div>';
    return;
  }
  $('#lib-grid').innerHTML = '';
  libThumbs = new IntersectionObserver((entries) => {
    for (const e of entries) {
      if (!e.isIntersecting) continue;
      const el = e.target;
      libThumbs.unobserve(el);
      App.LibraryThumb(el.dataset.lib, 320).then((src) => { el.innerHTML = `<img src="${src}" alt="">`; }).catch(() => { el.textContent = '—'; });
    }
  }, { root: $('.content'), rootMargin: '400px' });
  libMore = new IntersectionObserver((entries) => { if (entries.some((e) => e.isIntersecting)) showMoreLibrary(); }, { root: $('.content'), rootMargin: '600px' });
  showMoreLibrary(keep ? Math.max(LIB_PAGE, before) : LIB_PAGE);
}

// Acrescenta mais cartões no fim da grade, sem redesenhar os que já estão lá.
function showMoreLibrary(n = LIB_PAGE) {
  const grid = $('#lib-grid');
  grid.querySelector('.lib-more')?.remove();
  const next = libList.slice(libShown, libShown + n);
  if (!next.length) return;
  grid.insertAdjacentHTML('beforeend', next.map(libCard).join(''));
  libShown += next.length;
  grid.querySelectorAll('.thumb[data-lib]:not([data-seen])').forEach((el) => { el.dataset.seen = '1'; libThumbs.observe(el); });
  const rest = libList.length - libShown;
  if (rest > 0) {
    grid.insertAdjacentHTML('beforeend', `<div class="lib-more"><span class="muted small">${libShown} de ${libList.length}</span>
      <button class="soft" data-more>Mostrar mais ${Math.min(LIB_PAGE, rest)}</button></div>`);
    libMore.observe(grid.querySelector('.lib-more'));
  }
}

$('#lib-search').addEventListener('input', () => renderLibrary());
$('#lib-tags').addEventListener('click', (e) => {
  const c = e.target.closest('.chip');
  if (!c) return;
  libTag = c.dataset.tag;
  document.querySelectorAll('#lib-tags .chip').forEach((x) => x.classList.toggle('active', x === c));
  renderLibrary();
});

$('#lib-grid').addEventListener('click', async (e) => {
  if (e.target.closest('[data-more]')) { showMoreLibrary(); return; }
  const btn = e.target.closest('button[data-a]');
  if (!btn) return;
  const card = btn.closest('.lib-card');
  const it = libItems.find((i) => i.id === card.dataset.id);
  if (btn.dataset.a === 'add') {
    const qty = Math.max(1, parseInt(card.querySelector('.qty').value) || 1);
    const ex = queue.find((q) => q.id === it.id);
    if (ex) ex.quantity += qty; else queue.push({ id: it.id, name: it.name, quantity: qty });
    toast(ex ? `Mais ${qty} de “${it.name}” na fila: agora são ${ex.quantity}.` : `“${it.name}” na fila: ${qty}.`, 'ok');
    card.querySelector('.qty').value = 1;
    updateQueue();
  }
  if (btn.dataset.a === 'del') {
    const yes = await confirmDialog('Excluir etiqueta', `Excluir “${it.name}” da biblioteca? Isso não pode ser desfeito.`, 'Excluir', true);
    if (!yes) return;
    showResult(await App.DeleteItem(it.id));
    await loadLibrary();
  }
  if (btn.dataset.a === 'edit') {
    if (it.hasDesign) openInfoEditor(it);
    else openEditor(it);
  }
});

// Etiqueta do Criador: nome e tags aqui; o desenho se muda no Criador.
function openInfoEditor(it) {
  const box = openModal(`
    <div class="modal-head"><h2>Editar etiqueta</h2>
      <p>Troque o nome e as tags. Para mudar textos, códigos ou posições, abra no Criador.</p></div>
    <div class="modal-body form">
      <label>Nome<input id="inf-name"></label>
      <label>Tags (separe por vírgula)<input id="inf-tags" placeholder="ex.: produto, moto"></label>
      <label>Pasta<select id="inf-folder">${folders.options(it.folder || '')}</select></label>
    </div>
    <div class="modal-foot">
      <button data-a="c">Cancelar</button>
      <button data-a="open">Abrir no Criador</button>
      <button data-a="s" class="primary">Salvar</button>
    </div>`, 'small');
  box.querySelector('#inf-name').value = it.name;
  box.querySelector('#inf-tags').value = it.tags.join(', ');
  box.querySelector('[data-a=c]').onclick = closeModal;
  box.querySelector('[data-a=open]').onclick = () => { closeModal(); designer.load(it); };
  box.querySelector('[data-a=s]').onclick = async () => {
    const name = box.querySelector('#inf-name').value.trim(), tags = box.querySelector('#inf-tags').value;
    const r = await App.UpdateItem(it.id, name, tags);
    showResult(r);
    if (!r.ok) return;
    const dest = box.querySelector('#inf-folder').value;
    if (dest !== (it.folder || '')) await App.MoveItems([it.id], dest);
    closeModal();
    designer.renamed?.(it.id, name, tags);
    loadLibrary();
  };
}

// Editor: textos editáveis, códigos de barras e QR travados, prévia ao vivo.
async function openEditor(it) {
  let fields;
  try { fields = await App.ItemFields(it.id); } catch (err) { toast(String(err), 'error'); return; }
  const lockLabel = { codigo: 'Código de barras', qr: 'QR code', 'codigo-texto': 'Número do código' };
  // Rolo de 2+ colunas: a mesma etiqueta aparece lado a lado. Os campos da 2ª coluna que
  // repetem a 1ª (twin) mudam junto, a menos que a pessoa desmarque "mudar as colunas juntas".
  const cols = Math.max(1, ...fields.map((f) => f.column + 1));
  const hasTwins = fields.some((f) => f.twin >= 0);
  const fieldRow = (f, n) => {
    const twin = f.twin >= 0 ? ' ed-twin' : '';
    if (f.editable) {
      const lines = Math.max(1, Math.min(6, (f.text || '').split('\n').length));
      return `<label class="ed-row${twin}">Texto ${n}<textarea class="ed-field" data-i="${esc(f.index)}" rows="${esc(lines)}" placeholder="(vazio)"></textarea></label>`;
    }
    return `<div class="locked ed-row${twin}" title="${esc(f.note)}"><span class="lock">${icon('travado')} ${esc(lockLabel[f.kind] || 'Travado')}</span><code>${esc(f.text)}</code></div>`;
  };
  const column = (c) => {
    let n = 0;
    const list = fields.filter((f) => f.column === c).map((f) => fieldRow(f, f.editable ? ++n : n)).join('');
    if (cols < 2) return list;
    const onlyTwins = fields.filter((f) => f.column === c).every((f) => f.twin >= 0);
    return `<section class="ed-col${c > 0 && onlyTwins ? ' ed-col-twins' : ''}" data-col="${c}"><h3>Coluna ${c + 1}</h3>${list}</section>`;
  };
  const rows = Array.from({ length: cols }, (_, c) => column(c)).join('');
  const syncBox = hasTwins ? `<label class="check-row ed-sync"><input type="checkbox" id="ed-sync" checked> Mudar as ${cols} colunas juntas</label>
    <p class="hint">A etiqueta sai em ${cols} colunas com os mesmos textos. Desmarque para escrever um texto diferente em cada coluna.</p>` : '';
  const box = openModal(`
    <div class="modal-head"><h2>Editar etiqueta</h2>
      <p>Só os textos podem mudar. Códigos de barras, QR codes, posições e imagens continuam iguais.</p></div>
    <div class="modal-body edit-layout">
      <div class="edit-preview"><div id="ed-img" class="muted">desenhando…</div><div id="ed-err" class="dup small"></div></div>
      <div class="form">
        <label>Nome<input id="ed-name"></label>
        <label>Tags (separe por vírgula)<input id="ed-tags"></label>
        <label>Pasta<select id="ed-folder">${folders.options(it.folder || '')}</select></label>
        <h3>Campos da etiqueta</h3>
        <p class="hint">Enter quebra a linha.</p>
        ${syncBox}
        <div id="ed-fields" class="ed-fields">${rows || '<p class="muted small">Esta etiqueta não tem textos editáveis.</p>'}</div>
      </div>
    </div>
    <div class="modal-foot">
      <button data-a="c">Cancelar</button>
      <button data-a="new" title="Mantém a original e cria outra com estes textos">Salvar como nova</button>
      <button data-a="s" class="primary">Salvar alterações</button>
    </div>`);
  box.querySelector('#ed-name').value = it.name;
  box.querySelector('#ed-tags').value = it.tags.join(', ');
  box.querySelectorAll('.ed-field').forEach((input) => {
    const f = fields.find((x) => x.index === parseInt(input.dataset.i));
    input.value = f.text;
  });
  const sync = () => !!box.querySelector('#ed-sync')?.checked;
  const fieldInput = (index) => box.querySelector(`.ed-field[data-i="${CSS.escape(String(index))}"]`);
  const values = () => {
    const out = Object.fromEntries([...box.querySelectorAll('.ed-field')].map((i) => [i.dataset.i, i.value]));
    if (sync()) fields.filter((f) => f.twin >= 0 && f.editable).forEach((f) => { out[f.index] = fieldInput(f.twin)?.value ?? out[f.index]; });
    return out;
  };
  const paintSync = () => box.querySelector('#ed-fields').classList.toggle('synced', sync());
  box.querySelector('#ed-sync')?.addEventListener('change', () => {
    // Ao separar as colunas, cada cópia começa com o texto atual da primeira coluna.
    if (!sync()) fields.filter((f) => f.twin >= 0 && f.editable).forEach((f) => { fieldInput(f.index).value = fieldInput(f.twin).value; });
    paintSync();
    refresh();
  });
  let timer;
  const refresh = () => {
    clearTimeout(timer);
    timer = setTimeout(async () => {
      try {
        const src = await App.PreviewEdit(it.id, values());
        box.querySelector('#ed-img').innerHTML = `<img src="${src}" alt="">`;
        box.querySelector('#ed-err').textContent = '';
      } catch (err) {
        box.querySelector('#ed-err').textContent = '⚠ ' + String(err);
      }
    }, 250);
  };
  box.querySelectorAll('.ed-field').forEach((i) => i.addEventListener('input', refresh));
  paintSync();
  refresh();
  const save = async (asNew) => {
    let name = box.querySelector('#ed-name').value.trim();
    if (asNew && name === it.name) name += ' (variação)';
    const r = await App.SaveEdit(it.id, values(), name, box.querySelector('#ed-tags').value, asNew);
    showResult(r);
    const dest = box.querySelector('#ed-folder').value;
    if (r.ok && dest && asNew && r.id) await App.MoveItems([r.id], dest);
    else if (r.ok && !asNew && dest !== (it.folder || '')) await App.MoveItems([it.id], dest);
    if (r.ok) { closeModal(); loadLibrary(); }
  };
  box.querySelector('[data-a=c]').onclick = closeModal;
  box.querySelector('[data-a=s]').onclick = () => save(false);
  box.querySelector('[data-a=new]').onclick = () => save(true);
}

let queueTimer;
let queueDone = null; // { sig, at }: a fila exatamente como estava quando saiu
const queueSig = () => JSON.stringify([queueArg(), printerName()]);
function updateQueue() {
  $('#queue-list').innerHTML = queue.length
    ? queue.map((q, i) => `<div class="queue-item" data-i="${i}">
        <span class="name" translate="no" title="${esc(q.name)}">${esc(q.name)}</span>
        <input type="number" min="1" value="${q.quantity}">
        <button class="ghost" data-a="rm" title="Tirar da fila" aria-label="Tirar ${esc(q.name)} da fila">${icon('fechar')}</button></div>`).join('')
    : '<div class="muted small">Escolha etiquetas ao lado, a quantidade e clique em “Adicionar”.</div>';
  const empty = !queue.length;
  ['#queue-pdf', '#queue-zpl', '#queue-clear'].forEach((id) => { $(id).disabled = empty; });
  const done = queueDone && queueDone.sig === queueSig();
  $('#queue-done').classList.toggle('hidden', !done);
  $('#queue-done').textContent = done ? `Esta fila foi impressa às ${queueDone.at}. Limpe a fila para começar outra.` : '';
  clearTimeout(queueTimer);
  queueTimer = setTimeout(async () => {
    if (empty) {
      $('#queue-preview').classList.add('hidden');
      $('#queue-summary').textContent = '';
      paintPrintButton($('#queue-print'), $('#queue-target'), null);
      return;
    }
    // a fila vai como está: o Go inventa exemplos só para contar e desenhar; os valores são pedidos ao imprimir
    const fila = queueArg();
    await settingsSaved();
    App.QueuePreview(fila, 520)
      .then((src) => {
        $('#queue-preview .queue-preview-img').innerHTML = `<img src="${src}" alt="Prévia da primeira linha do rolo, com o ajuste de posição">`;
        $('#queue-preview').classList.remove('hidden');
      })
      .catch(() => $('#queue-preview').classList.add('hidden'));
    const s = await App.QueueSummary(fila);
    let line = '';
    if (s.error) line = '⚠ ' + s.error;
    else if (s.rows < s.units) line = `${plural(s.units, 'etiqueta', 'etiquetas')} em ${plural(s.rows, 'linha', 'linhas')} do rolo`;
    else if (s.rows > s.units) line = `Inclui ${plural(s.rows - s.units, 'separador', 'separadores')} entre produtos`;
    $('#queue-summary').textContent = line;
    paintPrintButton($('#queue-print'), $('#queue-target'), s.error ? null : s.plan);
    if ((s.plan?.warnings || []).length) $('#queue-summary').textContent = ['⚠ ' + s.plan.warnings[0], line].filter(Boolean).join(' · ');
  }, 120);
}
$('#queue-list').addEventListener('change', (e) => {
  const row = e.target.closest('.queue-item');
  if (!row) return;
  queue[parseInt(row.dataset.i)].quantity = Math.max(1, parseInt(e.target.value) || 1);
  updateQueue();
});
$('#queue-list').addEventListener('click', (e) => {
  // O clique pode cair no desenho do ícone dentro do botão: procura o botão por cima.
  const rm = e.target.closest('[data-a=rm]');
  if (!rm) return;
  queue.splice(parseInt(rm.closest('.queue-item').dataset.i), 1);
  updateQueue();
});
const queueArg = () => queue.map(({ id, quantity, vars, seqStart, seqDigits }) => ({ id, quantity, vars: vars || {}, seqStart: seqStart || 0, seqDigits: seqDigits || 0 }));
const hasVars = (it) => it.hasDesign && (it.vars.custom.length || it.vars.usesSeq);

// Pede os valores das variáveis das etiquetas da fila antes de imprimir.
function askQueueValues(okLabel) {
  return new Promise((resolve) => {
    const need = queue.map((q) => ({ q, it: libItems.find((i) => i.id === q.id) })).filter(({ it }) => it && hasVars(it));
    if (!need.length) { resolve(true); return; }
    const box = openModal(`
      <div class="modal-head"><h2>Valores das variáveis</h2><p>Algumas etiquetas da fila mudam a cada impressão.</p></div>
      <div class="modal-body form">
        ${need.map(({ q, it }) => `<fieldset class="qv" data-id="${esc(it.id)}"><legend translate="no">${esc(it.name)} · ${q.quantity} un.</legend>
          ${it.vars.custom.map((v) => `<label translate="no">{{${esc(v)}}}<input data-var="${esc(v)}"></label>`).join('')}
          ${it.vars.usesSeq ? `<div class="row2"><label>Número inicial<input type="number" min="0" data-k="seqStart" value="${(it.lastSeq || 0) + 1}"></label>
            <label>Dígitos<input type="number" min="0" max="12" data-k="seqDigits" value="3"></label></div>
            ${it.lastSeq ? `<p class="hint">Última impressa: ${it.lastSeq} <button type="button" class="linkish" data-reset="${esc(it.id)}">Recomeçar do 1</button></p>` : ''}` : ''}
        </fieldset>`).join('')}
      </div>
      <div class="modal-foot"><button data-a="c">Cancelar</button><button data-a="ok" class="primary">${esc(okLabel)}</button></div>`, 'small', () => resolve(false));
    need.forEach(({ q }) => {
      const fs = box.querySelector(`fieldset[data-id="${CSS.escape(q.id)}"]`);
      fs.querySelectorAll('[data-var]').forEach((i) => { i.value = (q.vars || {})[i.dataset.var] || ''; });
    });
    box.querySelector('[data-a=c]').onclick = () => { resolve(false); closeModal(); };
    box.querySelectorAll('[data-reset]').forEach((b) => {
      b.onclick = async () => {
        const id = b.dataset.reset;
        const r = await App.ResetSeq(id);
        showResult(r);
        if (!r.ok) return;
        const it = libItems.find((i) => i.id === id);
        if (it) it.lastSeq = 0;
        const fs = b.closest('fieldset');
        fs.querySelector('[data-k=seqStart]').value = 1;
        b.parentElement.remove();
      };
    });
    box.querySelector('[data-a=ok]').onclick = () => {
      let missing = [];
      need.forEach(({ q, it }) => {
        const fs = box.querySelector(`fieldset[data-id="${CSS.escape(q.id)}"]`);
        q.vars = {};
        fs.querySelectorAll('[data-var]').forEach((i) => {
          q.vars[i.dataset.var] = i.value;
          if (!i.value.trim()) missing.push(`${it.name}: {{${i.dataset.var}}}`);
        });
        const s = fs.querySelector('[data-k=seqStart]'), d = fs.querySelector('[data-k=seqDigits]');
        if (s) { q.seqStart = parseInt(s.value) || 0; q.seqDigits = parseInt(d.value) || 0; }
      });
      if (missing.length) { toast('Preencha ' + missing.join(', '), 'error'); return; }
      resolve(true);
      closeModal();
    };
  });
}
$('#queue-clear').onclick = () => { queue = []; queueDone = null; updateQueue(); };
$('#queue-print').onclick = async (e) => {
  const btn = e.currentTarget;
  if (!(await askQueueValues('Imprimir'))) return;
  await settingsSaved();
  const { plan } = await App.QueueSummary(queueArg());
  if (plan.error) { toast(plan.error, 'error'); return; }
  const sig = queueSig();
  const again = queueDone && queueDone.sig === sig ? queueDone.at : '';
  if (!(await confirmPrint(plan, again))) return;
  btn.disabled = true;
  try {
    await settingsSaved();
    const r = await App.PrintQueue(queueArg());
    showResult(r);
    if (r.ok || r.partial) queueDone = { sig, at: hhmm() };
  } finally { updateQueue(); }
  loadLibrary();
};
$('#queue-pdf').onclick = async (e) => { const btn = e.target; if (await askQueueValues('Gerar PDF')) busy(btn, async () => { await settingsSaved(); return App.QueuePDF(queueArg()); }); };
$('#queue-zpl').onclick = async (e) => { const btn = e.target; if (await askQueueValues('Salvar ZPL')) busy(btn, async () => { await settingsSaved(); return App.QueueZPL(queueArg()); }); };
$('#lib-export').onclick = async () => showResult(await App.ExportLibrary());
$('#lib-import').onclick = async () => { showResult(await App.ImportLibrary()); loadLibrary(); };

// ---------- histórico ----------
let historyList = [];
async function loadHistory() {
  const list = (historyList = await App.History());
  $('#hist-clear').disabled = !list.length;
  if (!list.length) { $('#history').innerHTML = '<div class="empty">Nada impresso ainda. Cada impressão aparece aqui, com o botão Reimprimir.</div>'; return; }
  let day = '';
  $('#history').innerHTML = list.map((h) => {
    const head = h.day !== day ? `<div class="hist-day">${esc((day = h.day))}</div>` : '';
    const how = [h.speed ? `${h.speed} pol/s` : '', h.darkness ? `densidade ${h.darkness}` : ''].filter(Boolean).join(' · ');
    return `${head}<div class="hist-row" data-row="${esc(h.id)}" title="Clique para reimprimir, com ou sem mudanças">
      <span class="time">${esc(h.time)}</span>
      <span class="name" translate="no">${esc(h.name)}</span>
      <span class="muted small">${plural(h.labels, 'etiqueta', 'etiquetas')}${h.copies > 1 ? ` × ${h.copies} cópias` : ''} · <span translate="no">${esc(h.printer)}</span>${how ? ' · ' + esc(how) : ''}</span>
      <button data-id="${esc(h.id)}">Reimprimir…</button></div>`;
  }).join('');
}
// Reimprimir: mostra como saiu e deixa trocar velocidade, densidade e separador.
const SEP_NAMES = { nenhum: 'Nenhum', branco: 'Etiqueta em branco', texto: 'Etiqueta com o nome do próximo' };
function reprintDialog(h) {
  return new Promise((resolve) => {
    const now = printerName();
    const count = h.labels * Math.max(1, h.copies);
    const facts = [['Impressora', now || 'nenhuma escolhida'], ['Quantidade', plural(count, 'etiqueta', 'etiquetas')], ['Primeira vez', `${h.day} às ${h.time}`]];
    const was = (v, txt) => `<option value="-1">Igual à primeira vez (${esc(v ? txt : 'da impressora')})</option>`;
    const speeds = [2, 3, 4, 5, 6].map((v) => `<option value="${v}">${v} pol/s</option>`).join('');
    const darks = Array.from({ length: 15 }, (_, i) => i + 1).map((v) => `<option value="${v}">${v}${v === 8 ? ' (normal)' : ''}</option>`).join('');
    const box = openModal(`
      <div class="modal-head"><h2>Reimprimir “${esc(h.name)}”</h2><p>Sai do jeito que saiu da primeira vez, a menos que você troque algo abaixo.</p></div>
      <div class="modal-body form">
        <dl class="print-facts">${facts.map(([k, v]) => `<dt>${esc(k)}</dt><dd>${esc(v)}</dd>`).join('')}</dl>
        ${h.printer && h.printer !== now ? `<p class="print-warn">Da primeira vez foi para ${esc(h.printer)}. Agora vai para ${esc(now || 'nenhuma impressora')}.</p>` : ''}
        <div class="reprint-opts">
          <label>Velocidade<select id="rp-speed">${was(h.speed, `${h.speed} pol/s`)}<option value="0">Da impressora</option>${speeds}</select></label>
          <label>Densidade<select id="rp-dark">${was(h.darkness, String(h.darkness))}<option value="0">Da impressora</option>${darks}</select></label>
          <label>Separador entre produtos<select id="rp-sep">
            <option value="">Igual à primeira vez${h.separator ? ` (${esc(SEP_NAMES[h.separator] || h.separator)})` : ''}</option>
            ${Object.entries(SEP_NAMES).map(([v, n]) => `<option value="${v}">${esc(n)}</option>`).join('')}</select></label>
        </div>
        <p class="hint">Etiquetas de envio (10 x 15) nunca recebem separador.</p>
      </div>
      <div class="modal-foot"><button data-a="c">Cancelar</button><button data-a="ok" class="primary">Reimprimir ${count.toLocaleString('pt-BR')}</button></div>`, 'small', () => resolve(null));
    box.querySelector('[data-a=c]').onclick = () => { resolve(null); closeModal(); };
    box.querySelector('[data-a=ok]').onclick = () => {
      resolve({ speed: parseInt(box.querySelector('#rp-speed').value), darkness: parseInt(box.querySelector('#rp-dark').value), separator: box.querySelector('#rp-sep').value });
      closeModal();
    };
    box.querySelector('[data-a=ok]').focus();
  });
}
$('#history').addEventListener('click', async (e) => {
  const row = e.target.closest('.hist-row');
  if (!row) return;
  const h = historyList.find((x) => x.id === row.dataset.row);
  if (!h) return;
  if (missingPrinter) { toast('Escolha outra impressora', 'error'); return; }
  const opts = await reprintDialog(h);
  if (!opts) return;
  const btn = row.querySelector('button');
  btn.disabled = true;
  await settingsSaved();
  showResult(await App.ReprintWith(h.id, opts));
  btn.disabled = false;
  loadHistory();
});
$('#hist-clear').onclick = async () => {
  if (await confirmDialog('Limpar histórico', 'Apagar todo o histórico? As etiquetas já impressas não são afetadas, mas não dá mais para reimprimir por aqui.', 'Apagar', true)) {
    await App.ClearHistory();
    loadHistory();
  }
};

// ---------- criador ----------
const helpers = { $, esc, toast, showResult, openModal, closeModal, busy, confirmDialog, confirmPrint, paintPrintButton, printerName, switchTab,
  setTheme: (v) => { settings.theme = v; applyTheme(v); save(); }, t, reloadPrinters: loadPrinters, loadLibrary: () => loadLibrary(), settingsSaved };
designer = initDesigner(helpers);
station = initStation(helpers);
config = initConfig(helpers);
sizes = initSizes(helpers);
config.renderBridge = helpers.renderBridge;
initUpdate(helpers);
const news = initNews(helpers);

// ---------- início ----------
// Avisos guardados de antes (arquivos que não entraram, servidor que não ligou, pasta indisponível):
// um por vez, em sequência. O de erro fica mais tempo na tela.
async function showStartupNotices() {
  let list = [];
  try { list = (await App.StartupNotices()) || []; } catch { return; }
  for (const n of list) {
    if (!n.message) continue;
    toast(n.message, n.ok ? 'ok' : 'error');
    await new Promise((done) => setTimeout(done, n.ok ? 4800 : 8800));
  }
}
(async () => {
  const st0 = await App.GetSettings();
  applyTheme(st0.theme);
  initI18n(st0.language || 'pt-BR');
  await loadPrinters();
  fillSettings();
  const ver = await App.AppVersion();
  $('#version').textContent = 'OficinaZPL ' + ver;
  $('#app-version').textContent = ver === 'dev' ? 'versão de teste' : 'versão ' + ver;
  await reloadFiles(true);
  showStartupNotices();
  const pend = await App.PendingPDFs();
  // quem abriu o app por um PDF vai direto para ele; as novidades ficam para a próxima vez
  if (pend.length) openPaths(pend);
  else news.showIfNew();
})();
