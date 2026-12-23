// Criador de etiquetas: elementos arrastáveis, propriedades e variáveis.
import * as App from '../wailsjs/go/main/App';

const SYMBOLOGIES = [
  ['ean13', 'EAN-13 (produto / GTIN)'],
  ['upca', 'UPC-A (produto importado)'],
  ['ean8', 'EAN-8 (código curto)'],
  ['code128', 'Code 128 (SKU, lote, logística)'],
  ['code39', 'Code 39 (indústria)'],
  ['itf', 'ITF / 2 de 5 (caixa, ITF-14)'],
  ['datamatrix', 'DataMatrix (peças pequenas)'],
  ['pdf417', 'PDF417 (documentos)'],
];
const TYPE_NAMES = { texto: 'Texto', codigo: 'Código de barras', qr: 'QR code', linha: 'Linha', caixa: 'Caixa', imagem: 'Imagem' };
// Número de campo: 0 é válido; vazio ou inválido usa o padrão.
const numero = (v, padrao) => { const n = parseInt(v); return Number.isFinite(n) ? n : padrao; };
const VAR_SNIPPETS = [['{{data}}', 'data'], ['{{data+30}}', 'validade'], ['{{hora}}', 'hora'], ['{{seq}}', 'nº seq.'], ['{{lote}}', 'lote']];

import { icon } from './icons.js';

export function initDesigner(h) {
  const { $, esc, t, toast, showResult, openModal, closeModal, busy, confirmPrint, paintPrintButton, printerName, settingsSaved } = h;

  const blank = () => ({ widthMM: 50, heightMM: 30, columns: 1, pitchMM: 0, elements: [] });
  let design = blank();
  let selectedId = null;
  // outros elementos marcados com Shift+clique (para alinhar entre si)
  let extra = new Set();
  let editing = { id: '', name: '', tags: '', lastSeq: 0 };
  let test = { vars: {}, seqStart: 1, seqDigits: 3 };
  let boxes = [];
  let problems = []; // problemas da última prévia: impedimentos e avisos
  let info = { custom: [], usesSeq: false, usesDate: false };
  let scale = 8;
  let nextId = 1;

  // ---------- desfazer / refazer ----------
  // Guarda fotos da etiqueta depois de cada mudança (agrupando arrastos e digitação).
  const undo = { past: [], future: [], last: null, timer: null };
  const snap = () => JSON.stringify(design);
  let savedSnap = snap(); // como a etiqueta estava na última vez que foi salva, aberta ou criada
  const isDirty = () => design.elements.length > 0 && snap() !== savedSnap;
  function commitUndo() {
    clearTimeout(undo.timer);
    undo.timer = null;
    const now = snap();
    if (now === undo.last) { paintUndo(); return; }
    if (undo.last !== null) {
      undo.past.push(undo.last);
      if (undo.past.length > 100) undo.past.shift();
      undo.future = [];
    }
    undo.last = now;
    paintUndo();
  }
  function recordChange() {
    clearTimeout(undo.timer);
    undo.timer = setTimeout(commitUndo, 350);
  }
  function resetUndo() {
    clearTimeout(undo.timer);
    undo.timer = null;
    undo.past = [];
    undo.future = [];
    undo.last = snap();
    savedSnap = undo.last;
    paintUndo();
  }
  function restore(json) {
    design = JSON.parse(json);
    selectedId = null;
    extra.clear();
    fillSize();
    renderProps();
    scheduleRender(0);
    paintUndo();
  }
  function stepUndo(back) {
    if (undo.timer) commitUndo();
    const from = back ? undo.past : undo.future, to = back ? undo.future : undo.past;
    if (!from.length) return;
    to.push(undo.last);
    undo.last = from.pop();
    restore(undo.last);
  }
  function paintUndo() {
    const u = $('#dz-undo'), r = $('#dz-redo');
    if (u) u.disabled = !undo.past.length && !undo.timer;
    if (r) r.disabled = !undo.future.length;
  }

  const newId = () => 'e' + Date.now().toString(36) + (nextId++);
  const sel = () => design.elements.find((e) => e.id === selectedId);
  const r1 = (v) => Math.round(v * 10) / 10; // passos de 0,1 mm

  // ---------- desenho ----------
  let renderTimer, renderSeq = 0;
  function scheduleRender(delay = 180) {
    recordChange();
    paintUndo();
    clearTimeout(renderTimer);
    renderTimer = setTimeout(doRender, delay);
  }
  // Impedimento: a etiqueta não sai. Aviso: sai mesmo assim (ex.: elemento cortado).
  const blockers = () => problems.filter((p) => !p.warning);
  function designPlan(qty = Math.max(1, parseInt($('#dz-qty').value) || 1)) {
    const cols = design.columns || 1;
    const roll = `${String(design.widthMM).replace('.', ',')} x ${String(design.heightMM).replace('.', ',')} mm` + (cols > 1 ? ` (${cols} colunas)` : '');
    const warnings = problems.filter((p) => p.warning).map((p) => p.message);
    return { count: design.elements.length && !blockers().length ? qty : 0, unit: 'etiqueta', printer: printerName(), roll, warnings, separators: 0 };
  }
  function refreshTarget() {
    paintPrintButton($('#dz-print'), $('#dz-target'), designPlan());
    const bloq = blockers();
    $('#dz-print').title = bloq.map((p) => p.message).join(' · ');
  }
  // Avisos em tom de atenção; impedimentos em vermelho. Clicar num problema seleciona o elemento.
  function paintProblems() {
    const box = $('#dz-problems');
    box.innerHTML = problems.length ? `<div class="dz-problems-list">${problems.map((p) => {
      const tom = p.warning ? 'warn' : 'err';
      const rotulo = `${p.warning ? '⚠' : '⛔'} <b>${t(p.warning ? 'Aviso:' : 'Impedimento:')}</b>`;
      const alvo = p.elementId && design.elements.some((e) => e.id === p.elementId);
      return alvo
        ? `<button type="button" class="dz-prob ${tom}" data-el="${esc(p.elementId)}">${rotulo} ${esc(p.message)}</button>`
        : `<div class="dz-prob ${tom}">${rotulo} ${esc(p.message)}</div>`;
    }).join('')}</div>` : '';
    box.querySelectorAll('[data-el]').forEach((b) => {
      b.onclick = () => { selectedId = b.dataset.el; extra.clear(); drawOverlay(); renderProps(); };
    });
  }
  $('#dz-qty').addEventListener('input', refreshTarget);

  async function doRender() {
    const mySeq = ++renderSeq;
    const wrap = $('.dz-stage-wrap');
    // largura útil = a área menos o espaçamento interno real (antes sobrava uma barra de rolagem)
    const pad = parseFloat(getComputedStyle(wrap).paddingLeft) + parseFloat(getComputedStyle(wrap).paddingRight);
    scale = Math.max(3, Math.min((wrap.clientWidth - pad - 4) / design.widthMM, 460 / design.heightMM, 16));
    const stage = $('#dz-stage');
    refreshTarget();
    stage.style.width = design.widthMM * scale + 'px';
    stage.style.height = design.heightMM * scale + 'px';
    try {
      const res = await App.RenderDesign(design, test);
      if (mySeq !== renderSeq) return;
      $('#dz-img').src = res.image;
      boxes = res.boxes;
      info = res.vars;
      drawOverlay();
      problems = res.problems || [];
      paintProblems();
      refreshTarget();
      updateVarsSummary();
      if (!selectedId) renderProps();
    } catch (err) {
      problems = [];
      $('#dz-problems').innerHTML = `<div class="dz-prob err">⛔ ${esc(String(err))}</div>`;
      refreshTarget();
    }
  }

  function drawOverlay() {
    const ov = $('#dz-overlay');
    ov.innerHTML = boxes.map((b, i) => {
      const e = design.elements.find((x) => x.id === b.id);
      if (!e) return '';
      return `<div class="dz-box${b.id === selectedId ? ' selected' : ''}${extra.has(b.id) ? ' also' : ''}" data-id="${esc(b.id)}"
        style="left:${b.x * scale - 2}px;top:${b.y * scale - 2}px;width:${b.w * scale + 4}px;height:${b.h * scale + 4}px">
        <span class="dz-tag">${i + 1}</span></div>`;
    }).join('');
  }

  function updateVarsSummary() {
    const parts = [];
    if (info.custom.length) parts.push('variáveis: ' + info.custom.map((v) => `{{${v}}}`).join(', '));
    if (info.usesSeq) parts.push('numeração sequencial');
    if (info.usesDate) parts.push('data/hora');
    $('#dz-vars-summary').textContent = parts.length ? 'Esta etiqueta usa ' + parts.join(' · ') : '';
    $('#dz-editing').textContent = editing.id ? `Editando “${editing.name}” da biblioteca` : '';
    $('#dz-editing-wrap').classList.toggle('hidden', !editing.id);
  }

  // ---------- arrastar e selecionar ----------
  let drag = null;
  $('#dz-overlay').addEventListener('pointerdown', (ev) => {
    const box = ev.target.closest('.dz-box');
    if (!box) return;
    ev.preventDefault();
    if (ev.shiftKey && selectedId && box.dataset.id !== selectedId) {
      // Shift+clique: junta (ou tira) o elemento da seleção, para alinhar vários
      const id = box.dataset.id;
      if (extra.has(id)) extra.delete(id); else extra.add(id);
      drawOverlay();
      renderProps();
      return;
    }
    if (box.dataset.id !== selectedId && !extra.has(box.dataset.id)) extra.clear();
    extra.delete(box.dataset.id);
    selectedId = box.dataset.id;
    const e = sel();
    const b = boxes.find((x) => x.id === e.id) || { x: e.x, y: e.y, w: 0, h: 0 };
    drag = { id: e.id, sx: ev.clientX, sy: ev.clientY, ex: e.x, ey: e.y, el: box, bl: parseFloat(box.style.left), bt: parseFloat(box.style.top), moved: false,
      ox: b.x - e.x, oy: b.y - e.y, bw: b.w, bh: b.h };
    box.setPointerCapture(ev.pointerId);
    drawOverlay();
    drag.el = document.querySelector(`.dz-box[data-id="${CSS.escape(e.id)}"]`);
    drag.el.setPointerCapture(ev.pointerId);
    renderProps();
  });
  // Ímã: perto da borda ou do centro da etiqueta, o elemento encaixa e aparece uma guia.
  // Alt solta o ímã para posicionar livremente.
  function snapTo(pos, size, total) {
    const tol = 6 / scale; // 6 px na tela, em mm
    const spots = [[0, pos], [total / 2, pos + size / 2], [total, pos + size]];
    for (const [line, at] of spots) if (Math.abs(at - line) <= tol) return { pos: pos + (line - at), line };
    return { pos, line: null };
  }
  function drawGuides(gx, gy) {
    const ov = $('#dz-overlay');
    ov.querySelectorAll('.dz-guide').forEach((g) => g.remove());
    if (gx !== null) ov.insertAdjacentHTML('beforeend', `<div class="dz-guide v" style="left:${gx * scale}px"></div>`);
    if (gy !== null) ov.insertAdjacentHTML('beforeend', `<div class="dz-guide h" style="top:${gy * scale}px"></div>`);
  }
  $('#dz-overlay').addEventListener('pointermove', (ev) => {
    if (!drag) return;
    const dx = (ev.clientX - drag.sx) / scale, dy = (ev.clientY - drag.sy) / scale;
    const e = sel();
    let bx = drag.ex + dx + drag.ox, by = drag.ey + dy + drag.oy;
    let gx = null, gy = null;
    if (!ev.altKey && drag.bw > 0) {
      const sx = snapTo(bx, drag.bw, design.widthMM), sy = snapTo(by, drag.bh, design.heightMM);
      bx = sx.pos; gx = sx.line; by = sy.pos; gy = sy.line;
    }
    e.x = Math.max(0, r1(bx - drag.ox));
    e.y = Math.max(0, r1(by - drag.oy));
    drag.el.style.left = drag.bl + (e.x - drag.ex) * scale + 'px';
    drag.el.style.top = drag.bt + (e.y - drag.ey) * scale + 'px';
    drag.moved = true;
    drawGuides(gx, gy);
    syncXY();
  });
  // Fim do arrasto, inclusive quando o sistema cancela o gesto ou a janela perde o foco.
  function endDrag() {
    if (drag && drag.moved) scheduleRender(0);
    drag = null;
    drawGuides(null, null);
  }
  $('#dz-overlay').addEventListener('pointerup', endDrag);
  $('#dz-overlay').addEventListener('pointercancel', endDrag);
  $('#dz-overlay').addEventListener('lostpointercapture', () => { if (drag) endDrag(); });
  window.addEventListener('blur', () => { if (drag) endDrag(); });
  $('#dz-stage').addEventListener('pointerdown', (ev) => {
    if (ev.target.closest('.dz-box')) return;
    selectedId = null;
    extra.clear();
    drawOverlay();
    renderProps();
  });

  document.addEventListener('keydown', (ev) => {
    if (!$('#tab-criador').classList.contains('active')) return;
    if (['INPUT', 'TEXTAREA', 'SELECT'].includes(document.activeElement?.tagName)) return;
    if (!$('#modal').classList.contains('hidden')) return;
    const mod = ev.metaKey || ev.ctrlKey;
    if (mod && (ev.key === 'z' || ev.key === 'Z')) { ev.preventDefault(); stepUndo(!ev.shiftKey); return; }
    if (mod && (ev.key === 'y' || ev.key === 'Y')) { ev.preventDefault(); stepUndo(false); return; }
    if (!selectedId) return;
    if (ev.key === 'Escape') { selectedId = null; extra.clear(); drawOverlay(); renderProps(); return; }
    if (mod && (ev.key === 'd' || ev.key === 'D')) { ev.preventDefault(); duplicateSelected(); return; }
    const e = sel();
    const step = ev.shiftKey ? 5 : ev.altKey ? 0.1 : 0.5;
    const moves = { ArrowLeft: [-step, 0], ArrowRight: [step, 0], ArrowUp: [0, -step], ArrowDown: [0, step] };
    if (moves[ev.key]) {
      ev.preventDefault();
      e.x = Math.max(0, r1(e.x + moves[ev.key][0]));
      e.y = Math.max(0, r1(e.y + moves[ev.key][1]));
      syncXY();
      scheduleRender(120);
    } else if (ev.key === 'Delete' || ev.key === 'Backspace') {
      ev.preventDefault();
      removeSelected();
    }
  });

  function syncXY() {
    const e = sel();
    if (!e) return;
    const x = $('#dz-props [data-k=x]'), y = $('#dz-props [data-k=y]');
    if (x) x.value = e.x;
    if (y) y.value = e.y;
  }

  // ---------- adicionar / remover ----------
  function add(type) {
    const W = design.widthMM, H = design.heightMM;
    // O elemento novo vai para o espaço livre abaixo dos que já existem; se não couber,
    // desce 3 mm em relação ao anterior. Assim não nasce escondido em cima de outro.
    const tall = { texto: 4, codigo: Math.min(10, H / 3) + 3, qr: 12, imagem: Math.min(20, H - 4) }[type] || 4;
    const bottom = boxes.filter((b) => design.elements.some((e) => e.id === b.id))
      .reduce((m, b) => Math.max(m, b.y + b.h), 0);
    const step = (design.elements.length % 6) * 3;
    const free = design.elements.length && bottom + 1 + tall <= H;
    const base = {
      id: newId(), type, rotation: 0,
      x: free ? 2 : Math.min(2 + step, Math.max(0, W - 6)),
      y: free ? r1(bottom + 1) : Math.min(2 + step, Math.max(0, H - 4)),
    };
    const defaults = {
      texto: { text: 'Texto', fontMM: 3, bold: false, blockMM: 0, lines: 1, align: 'L' },
      codigo: { symbology: 'code128', text: '123456', heightMM: Math.min(10, H / 3), module: 2, showText: true },
      qr: { text: 'https://', qrSize: 3 },
      linha: { w: Math.max(5, W - 4), thickness: 0.3, y: H / 2 },
      caixa: { x: 1, y: 1, w: W - 2, h: H - 2, thickness: 0.3 },
      imagem: { w: Math.min(20, W - 4), h: Math.min(20, H - 4), image: '', dither: false },
    };
    const e = { ...base, ...defaults[type] };
    design.elements.push(e);
    selectedId = e.id;
    renderProps();
    scheduleRender(0);
  }
  document.querySelectorAll('[data-add]').forEach((b) => { b.onclick = () => add(b.dataset.add); });

  function removeSelected() {
    design.elements = design.elements.filter((e) => e.id !== selectedId);
    selectedId = null;
    extra.clear();
    renderProps();
    scheduleRender(0);
  }

  // ---------- alinhar ----------
  const ALIGNS = [
    ['left', icon('al-left'), 'Alinhar à esquerda'], ['hcenter', icon('al-hcenter'), 'Centralizar na horizontal'], ['right', icon('al-right'), 'Alinhar à direita'],
    ['top', icon('al-top'), 'Alinhar em cima'], ['vcenter', icon('al-vcenter'), 'Centralizar na vertical'], ['bottom', icon('al-bottom'), 'Alinhar embaixo'],
  ];
  // Usa a área desenhada de cada elemento (o que aparece na prévia), não só o ponto X/Y.
  // Um elemento: alinha na etiqueta. Vários: alinha entre eles.
  function align(kind) {
    const ids = [selectedId, ...extra];
    const items = ids.map((id) => ({ e: design.elements.find((x) => x.id === id), b: boxes.find((x) => x.id === id) })).filter((i) => i.e && i.b);
    if (!items.length) return;
    let ref = { x: 0, y: 0, w: design.widthMM, h: design.heightMM };
    if (items.length > 1) {
      const x0 = Math.min(...items.map((i) => i.b.x)), y0 = Math.min(...items.map((i) => i.b.y));
      const x1 = Math.max(...items.map((i) => i.b.x + i.b.w)), y1 = Math.max(...items.map((i) => i.b.y + i.b.h));
      ref = { x: x0, y: y0, w: x1 - x0, h: y1 - y0 };
    }
    for (const { e, b } of items) {
      let dx = 0, dy = 0;
      if (kind === 'left') dx = ref.x - b.x;
      if (kind === 'right') dx = ref.x + ref.w - (b.x + b.w);
      if (kind === 'hcenter') dx = ref.x + ref.w / 2 - (b.x + b.w / 2);
      if (kind === 'top') dy = ref.y - b.y;
      if (kind === 'bottom') dy = ref.y + ref.h - (b.y + b.h);
      if (kind === 'vcenter') dy = ref.y + ref.h / 2 - (b.y + b.h / 2);
      e.x = Math.max(0, r1(e.x + dx));
      e.y = Math.max(0, r1(e.y + dy));
      b.x += dx; b.y += dy;
    }
    syncXY();
    drawOverlay();
    scheduleRender(0);
  }

  // ---------- painel de propriedades ----------
  const num = (k, label, v, step = 0.1, min = 0) => `<label>${label}<input type="number" data-k="${k}" value="${v ?? 0}" step="${step}" min="${min}"></label>`;
  const chk = (k, label, v) => `<label class="check-row"><input type="checkbox" data-k="${k}" ${v ? 'checked' : ''}> ${label}</label>`;
  const selOpt = (k, label, v, opts) => `<label>${label}<select data-k="${k}">${opts.map(([val, txt]) => `<option value="${val}" ${String(v) === String(val) ? 'selected' : ''}>${esc(txt)}</option>`).join('')}</select></label>`;
  const textIn = (label, multi = false) => `<label>${label}${multi
    ? '<textarea data-k="text" rows="3" placeholder="Enter quebra a linha"></textarea>'
    : '<input type="text" data-k="text">'}</label>
    <div class="var-chips">${VAR_SNIPPETS.map(([s, t]) => `<button class="chip" data-ins="${esc(s)}" title="Inserir ${esc(s)}">+ ${esc(t)}</button>`).join('')}</div>`;

  function renderProps() {
    const p = $('#dz-props');
    const e = sel();
    if (!e) {
      p.innerHTML = `<h4>Elementos</h4>${elementList()}
        <h4>Valores de teste</h4>
        <p class="hint">A prévia usa estes valores. Na hora de imprimir você confirma ou troca.</p>
        ${info.custom.length ? info.custom.map((v) => `<label translate="no">{{${esc(v)}}}<input type="text" data-var="${esc(v)}"></label>`).join('') : '<p class="muted small">Nenhuma variável livre (como {{lote}}) nesta etiqueta.</p>'}
        ${info.usesSeq ? `<div class="row2">${num('seqStart', 'Seq. começa em', test.seqStart, 1, 0)}${num('seqDigits', 'Dígitos', test.seqDigits, 1, 0)}</div>` : ''}
        `;
      p.querySelectorAll('[data-pick]').forEach((b) => {
        b.onclick = () => { selectedId = b.dataset.pick; extra.clear(); drawOverlay(); renderProps(); };
      });
      p.querySelectorAll('[data-var]').forEach((i) => {
        i.value = test.vars[i.dataset.var] || '';
        i.oninput = () => { test.vars[i.dataset.var] = i.value; scheduleRender(); };
      });
      p.querySelectorAll('[data-k=seqStart],[data-k=seqDigits]').forEach((i) => {
        i.oninput = () => { test[i.dataset.k] = parseInt(i.value) || 0; scheduleRender(); };
      });
      return;
    }
    const idx = design.elements.indexOf(e) + 1;
    const rot = selOpt('rotation', 'Rotação', e.rotation, [[0, '0°'], [90, '90°'], [180, '180°'], [270, '270°']]);
    let body = '';
    if (e.type === 'texto') {
      body = textIn('Texto', true) + num('fontMM', 'Altura da letra (mm)', e.fontMM, 0.1, 0.5) + chk('bold', 'Negrito', e.bold) +
        `<div class="row2">${num('blockMM', 'Largura do bloco (mm, 0 = livre)', e.blockMM)}${num('lines', 'Linhas', e.lines || 1, 1, 1)}</div>` +
        selOpt('align', 'Alinhamento (com bloco)', e.align || 'L', [['L', 'Esquerda'], ['C', 'Centro'], ['R', 'Direita']]) + rot;
    } else if (e.type === 'codigo') {
      body = selOpt('symbology', 'Tipo', e.symbology, SYMBOLOGIES) + textIn('Conteúdo') +
        `<div class="row2">${num('heightMM', 'Altura (mm)', e.heightMM, 0.1, 2)}${num('module', 'Largura da barra', e.module, 1, 1)}</div>` +
        chk('showText', 'Mostrar número embaixo', e.showText) + rot;
    } else if (e.type === 'qr') {
      body = textIn('Conteúdo (link, texto…)') + num('qrSize', 'Tamanho (1 a 10)', e.qrSize, 1, 1);
    } else if (e.type === 'linha') {
      body = num('w', 'Comprimento (mm)', e.w) + num('thickness', 'Espessura (mm)', e.thickness, 0.1, 0.1) +
        selOpt('rotation', 'Direção', e.rotation, [[0, 'Horizontal'], [90, 'Vertical']]);
    } else if (e.type === 'imagem') {
      body = `<button data-act="img" class="primary">${e.image ? 'Trocar imagem…' : 'Escolher imagem…'}</button>
        <p class="hint">PNG ou JPG. A imagem é ajustada à área abaixo, mantendo a proporção.</p>
        <div class="row2">${num('w', 'Largura (mm)', e.w)}${num('h', 'Altura (mm)', e.h)}</div>` +
        chk('dither', 'Pontilhar (para fotos e degradês)', e.dither);
    } else if (e.type === 'caixa') {
      body = `<div class="row2">${num('w', 'Largura (mm)', e.w)}${num('h', 'Altura (mm)', e.h)}</div>` + num('thickness', 'Espessura (mm)', e.thickness, 0.1, 0.1);
    }
    const n = 1 + extra.size;
    p.innerHTML = `<h4>${idx}. ${TYPE_NAMES[e.type]}</h4>
      <div class="align-bar" role="group" aria-label="Alinhar">
        <span class="muted small">${n > 1 ? 'Alinhar os selecionados:' : 'Alinhar na etiqueta:'}</span>
        <div class="align-btns">
          ${ALIGNS.map(([k, icon, title]) => `<button type="button" class="ghost icon-btn" data-align="${k}" title="${title}" aria-label="${title}">${icon}</button>`).join('')}
        </div>
        ${n > 1 ? '' : '<span class="muted small">Shift+clique em outro elemento para alinhar entre eles.</span>'}
      </div>
      <div class="row2">${num('x', 'X (mm)', e.x)}${num('y', 'Y (mm)', e.y)}</div>
      ${body}
      <div class="row2 actions">
        <button data-act="dup">Duplicar</button>
        <button data-act="del" class="danger">Apagar</button>
      </div>`;
    const txt = p.querySelector('[data-k=text]');
    if (txt) txt.value = e.text || '';
    p.querySelectorAll('[data-k]').forEach((input) => {
      const k = input.dataset.k;
      const ev = input.tagName === 'SELECT' || input.type === 'checkbox' ? 'change' : 'input';
      input.addEventListener(ev, () => {
        if (input.type === 'checkbox') e[k] = input.checked;
        else if (input.type === 'number') e[k] = parseFloat(input.value) || 0;
        else if (k === 'rotation') e[k] = parseInt(input.value) || 0;
        else e[k] = input.value;
        scheduleRender();
      });
    });
    p.querySelectorAll('[data-ins]').forEach((b) => {
      b.onclick = () => {
        const i = p.querySelector('[data-k=text]');
        const s = i.selectionStart ?? i.value.length;
        i.value = i.value.slice(0, s) + b.dataset.ins + i.value.slice(i.selectionEnd ?? s);
        e.text = i.value;
        i.focus();
        scheduleRender();
      };
    });
    p.querySelectorAll('[data-align]').forEach((b) => { b.onclick = () => align(b.dataset.align); });
    const imgBtn = p.querySelector('[data-act=img]');
    if (imgBtn) imgBtn.onclick = () => pickImage(e);
    p.querySelector('[data-act=del]').onclick = removeSelected;
    p.querySelector('[data-act=dup]').onclick = duplicateSelected;
  }
  function duplicateSelected() {
    const e = sel();
    if (!e) return;
    const c = { ...e, id: newId(), x: r1(e.x + 2), y: r1(e.y + 2) };
    design.elements.push(c);
    selectedId = c.id;
    extra.clear();
    renderProps();
    scheduleRender(0);
  }

  // Lista dos elementos: escolher pelo nome, inclusive os que estão por baixo de outros,
  // e pelo teclado (Tab até a lista, Enter escolhe, setas movem).
  function elementList() {
    if (!design.elements.length) return '<p class="muted small">A etiqueta está vazia. Use “Adicionar”, ao lado.</p>';
    const label = (e) => {
      const t = (e.text || '').replace(/\s+/g, ' ').trim();
      return t && ['texto', 'codigo', 'qr'].includes(e.type) ? `${TYPE_NAMES[e.type]}: ${t.length > 22 ? t.slice(0, 21) + '…' : t}` : TYPE_NAMES[e.type];
    };
    return `<ol class="dz-layers">${design.elements.map((e, i) =>
      `<li><button type="button" translate="no" data-pick="${esc(e.id)}"><span class="dz-num">${i + 1}</span>${esc(label(e))}</button></li>`).join('')}</ol>`;
  }

  // Lê a imagem escolhida e reduz para no máximo 1000 px (o desenho fica leve).
  function pickImage(e) {
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = 'image/png,image/jpeg';
    input.onchange = () => {
      const f = input.files[0];
      if (!f) return;
      const img = new Image();
      img.onload = () => {
        const k = Math.min(1, 1000 / Math.max(img.width, img.height));
        const c = document.createElement('canvas');
        c.width = Math.round(img.width * k);
        c.height = Math.round(img.height * k);
        const ctx = c.getContext('2d');
        ctx.fillStyle = '#fff';
        ctx.fillRect(0, 0, c.width, c.height);
        ctx.drawImage(img, 0, 0, c.width, c.height);
        e.image = c.toDataURL('image/png');
        // mantém a proporção da imagem na altura
        e.h = Math.round((e.w * c.height / c.width) * 2) / 2;
        URL.revokeObjectURL(img.src);
        renderProps();
        scheduleRender(0);
      };
      img.onerror = () => toast('Não consegui abrir essa imagem.', 'error');
      img.src = URL.createObjectURL(f);
    };
    input.click();
  }

  // ---------- planilha → etiquetas em lote ----------
  $('#dz-sheet').onclick = async () => {
    if (!design.elements.length) { toast('Monte a etiqueta primeiro (use variáveis como {{sku}} e {{nome}}).', 'error'); return; }
    let info;
    try { info = await App.OpenSheet(); } catch (err) { if (String(err)) toast(String(err), 'error'); return; }
    const vars = info.custom || (await App.RenderDesign(design, test)).vars.custom;
    const norm = (x) => x.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_|_$/g, '');
    const guess = (v) => info.headers.find((hd) => norm(hd) === norm(v)) || '';
    const qtyGuess = info.headers.find((hd) => /^(qtd|qtde|quant|quantidade|qty)/i.test(norm(hd))) || '';
    const opts = (sel) => `<option value="">—</option>` + info.headers.map((hd) => `<option translate="no" ${hd === sel ? 'selected' : ''}>${esc(hd)}</option>`).join('');
    // a planilha começa do último número usado (etiqueta da biblioteca); zero é válido
    const inicioSeq = editing.lastSeq > 0 ? editing.lastSeq + 1 : test.seqStart;
    const box = openModal(`
      <div class="modal-head"><h2>Imprimir de planilha</h2>
        <p>${esc(info.name)} · ${info.rows} ${info.rows === 1 ? 'linha' : 'linhas'}. Ligue cada variável da etiqueta a uma coluna.</p></div>
      <div class="modal-body form">
        ${vars.length ? vars.map((v) => `<label translate="no">{{${esc(v)}}}<select data-var="${esc(v)}">${opts(guess(v))}</select></label>`).join('')
          : '<p class="dup small">⚠ A etiqueta não tem variáveis. Use, por exemplo, {{sku}}, {{nome}} e {{ean}} nos textos e no código de barras.</p>'}
        <label>Quantidade de cada linha (coluna)<select id="sh-qty">${opts(qtyGuess)}</select></label>
        <p class="hint">Sem coluna de quantidade, sai 1 etiqueta por linha.</p>
        ${info.custom === undefined && design.elements.some((x) => (x.text || '').includes('{{seq')) ? '' : ''}
        <div class="row2"><label>Nº sequencial começa em<input id="sh-seq" type="number" value="${inicioSeq}"></label>
          <label>Dígitos<input id="sh-dig" type="number" value="${test.seqDigits}"></label></div>
        <div class="sheet-preview"><table><tr><th>${t('Linha na planilha')}</th>${info.headers.map((hd) => `<th translate="no">${esc(hd)}</th>`).join('')}</tr>
          ${info.preview.map((r, i) => `<tr><td>${esc(String(info.lines?.[i] ?? ''))}</td>${r.map((c) => `<td translate="no">${esc(c)}</td>`).join('')}</tr>`).join('')}</table></div>
        <p id="sh-count" class="hint"></p>
      </div>
      <div class="modal-foot">
        <button data-a="c">Cancelar</button>
        <button data-a="zpl">Salvar ZPL</button>
        <button data-a="pdf">PDF</button>
        <button data-a="imprimir" class="primary">Imprimir</button>
      </div>`);
    const job = (action) => {
      const mapping = {};
      box.querySelectorAll('[data-var]').forEach((sel) => { if (sel.value) mapping[sel.dataset.var] = sel.value; });
      return { design, mapping, qtyColumn: box.querySelector('#sh-qty').value, seqStart: numero(box.querySelector('#sh-seq').value, 1), seqDigits: numero(box.querySelector('#sh-dig').value, 0), action, itemId: editing.id };
    };
    // resposta da última contagem: quantidade, avisos e a planilha (linhas escondidas)
    let ultimo = null;
    const go = box.querySelector('[data-a=imprimir]');
    const goText = go.textContent;
    let ciente = false; // a pessoa já viu os avisos e clicou de novo
    const count = async () => {
      await settingsSaved();
      const r = await App.RunSheet(job('contar'));
      ultimo = r;
      ciente = false;
      go.textContent = goText;
      const linhas = [(r.ok ? '✓ ' : '⚠ ') + t(r.message), ...(r.warnings || []).map((w) => '⚠ ' + t(w))];
      if (info.hidden) linhas.push(`${t('Linhas escondidas, fora da impressão:')} ${info.hidden}`);
      box.querySelector('#sh-count').innerHTML = linhas.map((l) => `<div>${esc(l)}</div>`).join('');
    };
    box.querySelectorAll('select, input').forEach((el) => el.addEventListener('change', count));
    count();
    box.querySelector('[data-a=c]').onclick = closeModal;
    ['zpl', 'pdf', 'imprimir'].forEach((a) => {
      box.querySelector(`[data-a=${a}]`).onclick = async (ev) => {
        // com avisos, o primeiro clique só chama a atenção para eles; o segundo imprime
        // (outra janela por cima apagaria os campos desta)
        if (a === 'imprimir' && !ciente && (ultimo?.warnings || []).length) {
          ciente = true;
          go.textContent = t('Imprimir mesmo assim');
          box.querySelector('#sh-count').scrollIntoView({ block: 'nearest' });
          return;
        }
        ev.target.disabled = true;
        await settingsSaved();
        const r = await App.RunSheet(job(a));
        ev.target.disabled = false;
        showResult(r);
        if (r.ok && a === 'imprimir') {
          if (editing.id && r.nextSeq > 0) editing.lastSeq = Math.max(editing.lastSeq, r.nextSeq - 1);
          closeModal();
        }
      };
    });
  };

  // ---------- tamanho da etiqueta ----------
  function fillSize() {
    $('#dz-w').value = design.widthMM;
    $('#dz-h').value = design.heightMM;
    $('#dz-cols').value = String(design.columns || 1);
    $('#dz-pitch').value = design.pitchMM || r1(design.widthMM + 2);
    $('#dz-pitch-wrap').classList.toggle('hidden', (design.columns || 1) < 2);
  }
  ['dz-w', 'dz-h', 'dz-cols', 'dz-pitch'].forEach((id) => {
    $('#' + id).addEventListener('change', () => {
      design.widthMM = Math.max(10, parseFloat($('#dz-w').value) || 50);
      design.heightMM = Math.max(5, parseFloat($('#dz-h').value) || 30);
      design.columns = parseInt($('#dz-cols').value) || 1;
      design.pitchMM = design.columns > 1 ? (parseFloat($('#dz-pitch').value) || design.widthMM + 2) : 0;
      fillSize();
      scheduleRender(0);
    });
  });

  function startBlank() {
    design = blank();
    selectedId = null;
    editing = { id: '', name: '', tags: '', lastSeq: 0 };
    test = { vars: {}, seqStart: 1, seqDigits: 3 };
    fillSize();
    renderProps();
    resetUndo();
    scheduleRender(0);
  }
  $('#dz-new').onclick = async () => {
    if (isDirty() && !(await h.confirmDialog('Nova etiqueta', 'Descartar a etiqueta atual? O que não foi salvo na biblioteca será perdido.', 'Descartar', true))) return;
    startBlank();
  };
  // Fechar a etiqueta aberta da biblioteca: volta para a Biblioteca (pergunta se há mudança não salva).
  $('#dz-close').onclick = async () => {
    if (isDirty() && !(await h.confirmDialog('Fechar etiqueta', `“${editing.name}” tem mudanças que não foram salvas na biblioteca. Fechar e perder essas mudanças?`, 'Fechar sem salvar', true))) return;
    startBlank();
    h.switchTab('biblioteca');
  };

  // ---------- imprimir / PDF / ZPL com variáveis ----------
  function askValues(title, okLabel) {
    return new Promise((resolve) => {
      const needs = info.custom.length || info.usesSeq;
      const qty = Math.max(1, parseInt($('#dz-qty').value) || 1);
      if (!needs) { resolve({ qty, vals: { vars: {}, seqStart: 1, seqDigits: 0 } }); return; }
      const box = openModal(`
        <div class="modal-head"><h2>${esc(title)}</h2><p>Preencha os valores desta impressão.</p></div>
        <div class="modal-body form">
          <label>Quantidade de etiquetas<input id="pv-qty" type="number" min="1" value="${qty}"></label>
          ${info.custom.map((v) => `<label translate="no">{{${esc(v)}}}<input data-var="${esc(v)}"></label>`).join('')}
          ${info.usesSeq ? `<div class="row2"><label>Número inicial<input id="pv-seq" type="number" min="0"></label><label>Dígitos (ex.: 3 = 001)<input id="pv-dig" type="number" min="0" max="12"></label></div>
          <p class="hint" id="pv-seq-hint"></p>
          <div class="pv-last" id="pv-last"></div>` : ''}
        </div>
        <div class="modal-foot"><button data-a="c">Cancelar</button><button data-a="ok" class="primary">${esc(okLabel)}</button></div>`, 'small', () => resolve(null));
      box.querySelectorAll('[data-var]').forEach((i) => { i.value = test.vars[i.dataset.var] || ''; });
      if (info.usesSeq) {
        // etiqueta da biblioteca continua de onde parou; zero é um número válido
        const start = editing.lastSeq > 0 ? editing.lastSeq + 1 : test.seqStart;
        box.querySelector('#pv-seq').value = start;
        box.querySelector('#pv-dig').value = test.seqDigits;
        const hint = () => {
          const q = parseInt(box.querySelector('#pv-qty').value) || 1;
          const s = parseInt(box.querySelector('#pv-seq').value) || 0;
          const d = parseInt(box.querySelector('#pv-dig').value) || 0;
          const f = (n) => String(n).padStart(d, '0');
          box.querySelector('#pv-seq-hint').textContent = `Vai de ${f(s)} até ${f(s + q - 1)}.`;
        };
        const paintLast = () => {
          const linha = box.querySelector('#pv-last');
          if (!linha) return;
          linha.innerHTML = editing.id && editing.lastSeq > 0
            ? `<span>${t('Última impressa:')} ${editing.lastSeq}</span> <button type="button" class="ghost small" id="pv-reset">${t('Recomeçar do 1')}</button>` : '';
          const b = linha.querySelector('#pv-reset');
          if (b) b.onclick = async () => {
            const r = await App.ResetSeq(editing.id);
            showResult(r);
            if (!r.ok) return;
            editing.lastSeq = 0;
            test.seqStart = 1;
            box.querySelector('#pv-seq').value = 1;
            paintLast();
            hint();
          };
        };
        box.querySelectorAll('input').forEach((i) => i.addEventListener('input', hint));
        hint();
        paintLast();
      }
      box.querySelector('[data-a=c]').onclick = () => { resolve(null); closeModal(); };
      box.querySelector('[data-a=ok]').onclick = () => {
        const vars = {};
        box.querySelectorAll('[data-var]').forEach((i) => { vars[i.dataset.var] = i.value; test.vars[i.dataset.var] = i.value; });
        const missing = Object.entries(vars).filter(([, v]) => !v.trim()).map(([k]) => `{{${k}}}`);
        if (missing.length) { toast('Preencha ' + missing.join(', '), 'error'); return; }
        const out = {
          qty: Math.max(1, parseInt(box.querySelector('#pv-qty').value) || 1),
          vals: { vars, seqStart: info.usesSeq ? parseInt(box.querySelector('#pv-seq').value) || 0 : 1, seqDigits: info.usesSeq ? parseInt(box.querySelector('#pv-dig').value) || 0 : 0, itemId: editing.id },
        };
        $('#dz-qty').value = out.qty;
        refreshTarget();
        resolve(out);
        closeModal();
      };
    });
  }

  async function runOutput(btn, title, okLabel, fn, printing = false) {
    if (!design.elements.length) { toast('A etiqueta está vazia.', 'error'); return; }
    if (printing && blockers().length) { toast(blockers().map((p) => p.message).join('\n'), 'error'); return; }
    const v = await askValues(title, okLabel);
    if (!v) return;
    if (printing && !(await confirmPrint(designPlan(v.qty)))) return;
    let res = null;
    await busy(btn, async () => { await settingsSaved(); res = await fn(design, v.qty, v.vals); return res; });
    // a biblioteca já guardou o número no Go; aqui só atualiza o que a tela mostra
    if (printing && res && res.ok && editing.id && info.usesSeq) editing.lastSeq = Math.max(editing.lastSeq, v.vals.seqStart + v.qty - 1);
    refreshTarget();
  }
  $('#dz-print').onclick = (e) => runOutput(e.currentTarget, 'Imprimir', 'Imprimir', App.PrintDesign, true);
  $('#dz-pdf').onclick = (e) => runOutput(e.target, 'Exportar PDF', 'Gerar PDF', App.DesignPDF);
  $('#dz-zpl').onclick = (e) => runOutput(e.target, 'Salvar ZPL', 'Salvar', App.DesignZPL);

  // ---------- salvar na biblioteca ----------
  $('#dz-save').onclick = () => {
    if (!design.elements.length) { toast('A etiqueta está vazia.', 'error'); return; }
    const box = openModal(`
      <div class="modal-head"><h2>Salvar na biblioteca</h2>
        <p>${editing.id ? 'Atualize a etiqueta que você abriu ou salve uma nova.' : 'Dê um nome e tags para achar depois.'}</p></div>
      <div class="modal-body form">
        <label>Nome<input id="sv-name"></label>
        <label>Tags (separe por vírgula)<input id="sv-tags"></label>
      </div>
      <div class="modal-foot">
        <button data-a="c">Cancelar</button>
        <button data-a="new" class="${editing.id ? '' : 'primary'}">Salvar como nova</button>
        ${editing.id ? '<button data-a="upd" class="primary">Atualizar etiqueta</button>' : ''}
      </div>`, 'small');
    box.querySelector('#sv-name').value = editing.name;
    box.querySelector('#sv-tags').value = editing.tags;
    const save = async (id) => {
      const name = box.querySelector('#sv-name').value, tags = box.querySelector('#sv-tags').value;
      const r = await App.SaveDesign(design, name, tags, id);
      showResult(r);
      if (r.ok) {
        editing = { ...editing, id: r.id, name: name.trim(), tags };
        savedSnap = snap();
        closeModal();
        updateVarsSummary();
      }
    };
    box.querySelector('[data-a=c]').onclick = closeModal;
    box.querySelector('[data-a=new]').onclick = () => save('');
    const upd = box.querySelector('[data-a=upd]');
    if (upd) upd.onclick = () => save(editing.id);
  };

  // ---------- abrir da biblioteca ----------
  async function load(item) {
    // A mesma etiqueta já está aberta com mudanças: só volta para ela, sem perder nada.
    if (isDirty() && editing.id === item.id) { h.switchTab('criador'); return; }
    if (isDirty()) {
      const what = editing.name ? `“${editing.name}”` : 'A etiqueta que está no Criador';
      const yes = await h.confirmDialog('Abrir outra etiqueta',
        `${what} tem mudanças que não foram salvas na biblioteca. Abrir “${item.name}” no lugar e perder essas mudanças?`, 'Abrir e descartar', true);
      if (!yes) { h.switchTab('criador'); return; }
    }
    try {
      const d = await App.LibraryDesign(item.id);
      design = JSON.parse(JSON.stringify(d));
      design.elements = design.elements || [];
      selectedId = null;
      editing = { id: item.id, name: item.name, tags: item.tags.join(', '), lastSeq: item.lastSeq || 0 };
      test = { vars: {}, seqStart: (item.lastSeq || 0) + 1, seqDigits: 3 };
      fillSize();
      h.switchTab('criador');
      renderProps();
      resetUndo();
      scheduleRender(0);
    } catch (err) {
      toast(String(err), 'error');
    }
  }

  window.addEventListener('resize', () => { if ($('#tab-criador').classList.contains('active')) scheduleRender(); });
  $('#dz-undo').onclick = () => stepUndo(true);
  $('#dz-redo').onclick = () => stepUndo(false);
  fillSize();
  renderProps();
  resetUndo();

  return {
    show() { scheduleRender(0); },
    load,
    // Nome/tags mudaram pela Biblioteca: a etiqueta aberta aqui acompanha.
    renamed(id, name, tags) {
      if (editing.id !== id) return;
      editing = { ...editing, name, tags };
      updateVarsSummary();
    },
    refreshTarget,
  };
}
