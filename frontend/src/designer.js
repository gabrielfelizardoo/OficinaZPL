// Criador de etiquetas: liga a tela (barras, painel e área de desenho) ao motor (Go).
// A área de desenho fica em editor/area.js, o painel em editor/painel.js, o desfazer em editor/historico.js.
import * as App from '../wailsjs/go/main/App';
import { criarArea } from './editor/area.js';
import { criarHistorico } from './editor/historico.js';
import * as G from './editor/geometria.js';
import * as P from './editor/painel.js';
import { icon } from './icons.js';

const blank = () => ({ widthMM: 50, heightMM: 30, columns: 1, pitchMM: 0, elements: [] });
// Número de campo: 0 é válido; vazio ou inválido usa o padrão.
const numero = (v, padrao) => { const n = parseInt(v); return Number.isFinite(n) ? n : padrao; };
const r1 = (v) => Math.round(v * 10) / 10;

export function initDesigner(h) {
  const { $, esc, t, toast, showResult, openModal, closeModal, busy, confirmPrint, paintPrintButton, printerName, settingsSaved } = h;

  P.usarTraducao(t);
  let design = blank();
  let editing = { id: '', name: '', tags: '', lastSeq: 0 };
  let test = { vars: {}, seqStart: 1, seqDigits: 3 };
  let problems = []; // problemas da última prévia: impedimentos e avisos
  let info = { custom: [], usesSeq: false, usesDate: false };
  let cfg = { sizes: [], preset: 'auto' }; // rolos cadastrados e o escolhido no painel de impressão
  let savedSnap = '';
  let nextId = 1;
  let clip = null; // o que foi copiado; cada colagem desloca 2 mm
  let listSig = '';
  const hist = criarHistorico();
  // mudanças que se repetem enquanto a pessoa digita, puxa ou segura a seta contam como um passo
  const GRUPO = { redim: 'puxar', fim: 'puxar', digitar: 'texto', texto: 'texto', setas: 'setas', campo: 'campo', medida: 'medida' };
  let passos = 0;
  const newId = () => 'e' + Date.now().toString(36) + (nextId++);
  const snap = () => JSON.stringify(design);
  const isDirty = () => design.elements.length > 0 && snap() !== savedSnap;
  const el = (id) => design.elements.find((e) => e.id === id);
  const selIds = () => area.selecao().filter((id) => el(id));
  const cur = () => { const ids = selIds(); return ids.length === 1 ? el(ids[0]) : null; };
  const boxDe = (id) => area.boxes().find((b) => b.id === id);
  const blockers = () => problems.filter((p) => !p.warning);
  const W = () => design.widthMM, H = () => design.heightMM;

  // ---------- área de desenho ----------
  const area = criarArea({
    $,
    getDesign: () => design,
    aoSelecionar: () => { renderProps(); renderList(); },
    aoMudar: (motivo, atraso) => mudar(motivo, atraso),
    aoZoom: (pct, modo) => {
      $('#dz-zoom-pct').textContent = pct + '%';
      $('#dz-zoom-fit').setAttribute('aria-pressed', modo === 'ajustar' ? 'true' : 'false');
    },
    aoDuplo: (e) => {
      if (e.type === 'codigo' || e.type === 'qr') P.focarConteudo($('#dz-props'));
      else if (e.type === 'imagem') pickImage(e);
    },
  });

  // ---------- desfazer / refazer ----------
  function resetHist() {
    hist.iniciar(snap());
    savedSnap = snap();
    paintUndo();
  }
  function paintUndo() {
    $('#dz-undo').disabled = !hist.podeDesfazer();
    $('#dz-redo').disabled = !hist.podeRefazer();
  }
  function restore(json) {
    design = JSON.parse(json);
    area.setSelecao(area.selecao().filter((id) => el(id)));
    renderProps();
    renderList();
    area.layout();
    agendarRender(0);
    agendarRascunho(); // o rascunho acompanha o desfazer e o refazer
    paintUndo();
  }
  function desfazer() { const s = hist.desfazer(); if (s !== null) restore(s); }
  function refazer() { const s = hist.refazer(); if (s !== null) restore(s); }

  // Toda mudança passa aqui: registra no desfazer, redesenha a prévia e (depois) grava o rascunho.
  function mudar(motivo = 'campo', atraso = 0) {
    area.pintar();
    hist.mudou(snap(), Date.now(), GRUPO[motivo] || 'passo' + (passos++));
    paintUndo();
    area.layout();
    renderList();
    // o painel mostra o que mudou: texto editado em cima, posição depois de arrastar, medidas depois de redimensionar
    if (motivo === 'texto' || motivo === 'mover' || motivo === 'fim') renderProps();
    else if (motivo === 'setas') syncXY();
    agendarRender(atraso, motivo !== 'redim');
    agendarRascunho();
  }

  // ---------- prévia (motor) ----------
  let renderTimer = null, renderSeq = 0;
  function agendarRender(atraso, descarta = true) {
    if (descarta) renderSeq++; // a resposta que está a caminho já é de um desenho velho
    clearTimeout(renderTimer);
    renderTimer = setTimeout(doRender, atraso);
  }
  // Impedimento: a etiqueta não sai. Aviso: sai mesmo assim (ex.: elemento cortado).
  function designPlan(qty = Math.max(1, parseInt($('#dz-qty').value) || 1)) {
    const cols = design.columns || 1;
    const roll = `${String(design.widthMM).replace('.', ',')} x ${String(design.heightMM).replace('.', ',')} mm` + (cols > 1 ? ` (${cols} colunas)` : '');
    const warnings = problems.filter((p) => p.warning).map((p) => p.message);
    return { count: design.elements.length && !blockers().length ? qty : 0, unit: 'etiqueta', printer: printerName(), roll, warnings, separators: 0 };
  }
  function refreshTarget() {
    paintPrintButton($('#dz-print'), $('#dz-target'), designPlan());
    $('#dz-print').title = blockers().map((p) => p.message).join(' · ');
  }
  $('#dz-qty').addEventListener('input', refreshTarget);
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
    box.querySelectorAll('[data-el]').forEach((b) => { b.onclick = () => area.setSelecao([b.dataset.el]); });
  }
  async function doRender() {
    const mySeq = ++renderSeq;
    refreshTarget();
    try {
      const res = await App.RenderDesign(design, test);
      if (mySeq !== renderSeq) return; // resposta de um desenho antigo
      area.aplicar(res);
      const mudouVars = JSON.stringify(info) !== JSON.stringify(res.vars);
      info = res.vars;
      if (mudouVars && !selIds().length) renderProps(); // os campos de teste seguem as variáveis
      problems = res.problems || [];
      paintProblems();
      refreshTarget();
      updateVarsSummary();
    } catch (err) {
      problems = [];
      $('#dz-problems').innerHTML = `<div class="dz-prob err">⛔ ${esc(String(err))}</div>`;
      refreshTarget();
    }
  }
  function updateVarsSummary() {
    const parts = [];
    if (info.custom.length) parts.push(info.custom.map((v) => `{{${v}}}`).join(', '));
    if (info.usesSeq) parts.push('numeração sequencial');
    if (info.usesDate) parts.push('data/hora');
    $('#dz-vars-summary').textContent = parts.map((x) => t(x)).join(' · ');
    $('#dz-vars-summary').title = parts.length ? `${t('Esta etiqueta usa:')} ${parts.map((x) => t(x)).join(' · ')}` : '';
    $('#dz-editing').textContent = editing.id ? `Editando “${editing.name}” da biblioteca` : '';
    $('#dz-editing-wrap').classList.toggle('hidden', !editing.id);
  }

  // ---------- lista de elementos (esquerda) ----------
  function renderList() {
    const box = $('#dz-list');
    const sel = area.selecao();
    const sig = P.assinaturaLista(design, sel);
    if (sig === listSig) return;
    listSig = sig;
    // quem estava com o foco na lista continua com ele depois de redesenhar
    const foco = document.activeElement;
    const chave = foco && foco.closest && foco.closest('#dz-list') ? (foco.dataset.pick ? 'p:' + foco.dataset.pick : foco.dataset.lock ? 'l:' + foco.dataset.lock : foco.dataset.ordem ? 'o:' + foco.dataset.ordem : '') : '';
    box.innerHTML = P.htmlLista(design, sel);
    box.querySelectorAll('[data-pick]').forEach((b) => {
      b.onclick = (ev) => {
        const id = b.dataset.pick;
        if (ev.shiftKey) area.setSelecao(sel.includes(id) ? sel.filter((x) => x !== id) : [...sel, id]);
        else area.setSelecao([id]);
      };
    });
    box.querySelectorAll('[data-lock]').forEach((b) => { b.onclick = () => travar(b.dataset.lock); });
    box.querySelectorAll('[data-ordem]').forEach((b) => { b.onclick = () => ordem(b.dataset.ordem); });
    if (chave) {
      const [tipo, id] = [chave.slice(0, 1), chave.slice(2)];
      const alvo = tipo === 'p' ? box.querySelector(`[data-pick="${CSS.escape(id)}"]`)
        : tipo === 'l' ? box.querySelector(`[data-lock="${CSS.escape(id)}"]`)
          : box.querySelector(`[data-ordem="${CSS.escape(id)}"]`);
      alvo?.focus({ preventScroll: true });
    }
  }
  // Trava ou destrava: se todos estão travados, destrava; senão, trava todos. Vale para a seleção.
  function travarIds(ids) {
    const els = ids.map(el).filter(Boolean);
    if (!els.length) return;
    const todos = els.every((e) => e.locked);
    for (const e of els) { if (todos) delete e.locked; else e.locked = true; }
    mudar('travar', 0);
    renderProps();
  }
  const travar = (id) => travarIds([id]);
  // Para frente / para trás: cada selecionado anda uma posição (o de cima é o último).
  function ordem(dir) {
    const ids = new Set(selIds());
    if (!ids.size) return;
    const els = design.elements;
    if (dir === 'frente') {
      for (let i = els.length - 2; i >= 0; i--) if (ids.has(els[i].id) && !ids.has(els[i + 1].id)) [els[i], els[i + 1]] = [els[i + 1], els[i]];
    } else {
      for (let i = 1; i < els.length; i++) if (ids.has(els[i].id) && !ids.has(els[i - 1].id)) [els[i], els[i - 1]] = [els[i - 1], els[i]];
    }
    mudar('ordem', 0);
  }

  // ---------- painel (direita) ----------
  function renderProps() {
    const p = $('#dz-props');
    const ids = selIds();
    if (!ids.length) {
      p.innerHTML = P.htmlEtiqueta(design, cfg.sizes || []) + P.htmlTeste(info, test);
      P.ligaEtiqueta(p, acoesEtiqueta);
      return;
    }
    if (ids.length === 1) {
      const e = el(ids[0]);
      p.innerHTML = P.htmlElemento(e, design.elements.indexOf(e) + 1);
      P.ligaElemento(p, e, acoesEl);
      return;
    }
    p.innerHTML = P.htmlVarios(ids, design);
    P.ligaVarios(p, acoesVarios);
  }
  // Campos de posição (X, Y) e medidas: atualizados depois de mover com o mouse ou com as setas.
  function syncXY() {
    const e = cur();
    if (!e) return;
    const x = $('#dz-props [data-num=x]'), y = $('#dz-props [data-num=y]');
    if (x && document.activeElement !== x) x.value = String(e.x).replace('.', ',');
    if (y && document.activeElement !== y) y.value = String(e.y).replace('.', ',');
  }

  const acoesEtiqueta = {
    rolo(id) {
      if (id === 'outro') { const w = $('#dz-props [data-num=widthMM]'); w?.focus(); w?.select(); return; }
      const r = (cfg.sizes || []).find((x) => x.id === id);
      if (!r) return;
      design.widthMM = r.widthMM;
      design.heightMM = r.heightMM;
      design.columns = r.columns || 1;
      design.pitchMM = design.columns > 1 ? r.widthMM + (r.colGapMM || 0) : 0;
      mudar('rolo', 0);
      renderProps();
    },
    medida(k, v) {
      if (k === 'seqStart' || k === 'seqDigits') { test[k] = Math.max(0, Math.round(v)); agendarRender(180); return; }
      if (k === 'widthMM') design.widthMM = Math.max(10, v);
      else if (k === 'heightMM') design.heightMM = Math.max(5, v);
      else if (k === 'columns') design.columns = Math.max(1, Math.min(3, Math.round(v)));
      else if (k === 'pitchMM') design.pitchMM = Math.max(5, v);
      if ((design.columns || 1) > 1 && !design.pitchMM) design.pitchMM = design.widthMM + 2;
      if ((design.columns || 1) < 2) design.pitchMM = 0;
      $('#dz-pitch-wrap')?.classList.toggle('hidden', (design.columns || 1) < 2);
      atualizaRoloUI();
      mudar('medida', 180);
    },
    valorTeste: (k) => test.vars[k] || '',
    valorTesteSet(k, v) { test.vars[k] = v; agendarRender(180); },
  };
  // A lista de rolos mostra o rolo que bate com as medidas (ou "Outro tamanho").
  function atualizaRoloUI() {
    const sel = $('#dz-roll');
    if (!sel) return;
    const rolo = P.casaRolo(design, cfg.sizes || []);
    sel.value = rolo ? rolo.id : 'outro';
  }

  // Ações de um elemento (painel de um só). Quem altera é sempre a seleção atual.
  const acoesEl = {
    mudar(fn, motivo = 'campo') {
      const e = cur();
      if (!e) return;
      const antes = e.symbology;
      fn(e);
      // ao virar EAN-13 ou UPC-A, o código sai da borda: o primeiro número fica à esquerda das barras
      if (e.type === 'codigo' && e.symbology !== antes && ['ean13', 'upca'].includes(e.symbology) && !e.rotation && !e.locked && e.x < 3) { e.x = 3; syncXY(); }
      mudar(motivo, motivo === 'campo' || motivo === 'digitar' ? 180 : 0);
    },
    campo(k, v) {
      const e = cur();
      if (!e) return;
      if ((k === 'x' || k === 'y') && e.locked) return; // travado não se move
      if (k === 'x' || k === 'y') e[k] = Math.max(0, r1(v));
      else e[k] = v;
      mudar('campo', 180);
    },
    letra(d) {
      const e = cur();
      if (!e) return;
      e.fontMM = Math.max(0.5, r1(e.fontMM + d));
      mudar('campo', 0);
      renderProps();
    },
    talign(m) {
      const e = cur();
      if (!e) return;
      if (e.blockMM > 0) e.align = m;
      else Object.assign(e, G.alinharTexto(e, boxDe(e.id), m, W()));
      mudar('campo', 0);
      renderProps();
    },
    largura(v) {
      const e = cur();
      if (!e) return;
      if (v === 'fixa') e.blockMM = Math.max(1, r1(boxDe(e.id)?.w || 20));
      else e.blockMM = 0;
      mudar('campo', 0);
      renderProps();
    },
    alinhar: (kind) => alinhar(kind),
    centralizar() {
      const e = cur();
      if (!e || e.locked) return;
      Object.assign(e, G.centralizar(e, boxDe(e.id), W()));
      mudar('alinhar', 0);
      renderProps();
    },
    repintar: () => renderProps(),
    imagem() { const e = cur(); if (e) pickImage(e); },
    duplicar: () => duplicar(),
    apagar: () => apagarSel(),
    travar: () => travarIds(selIds()),
  };
  const acoesVarios = {
    alinhar: (kind) => alinhar(kind),
    distribuir: (eixo) => distribuir(eixo),
    duplicar: () => duplicar(),
    apagar: () => apagarSel(),
    travar: () => travarIds(selIds()),
  };

  // ---------- alinhar, distribuir, duplicar, apagar, copiar ----------
  // Um elemento: alinha na etiqueta. Vários: alinha entre eles. Travados ficam parados.
  function alinhar(kind) {
    const um = cur();
    // um texto centralizado continua no centro com qualquer valor de {{nome}}
    if (um && kind === 'hcenter' && um.type === 'texto' && !(um.rotation % 180) && boxDe(um.id)) { acoesEl.centralizar(); return; }
    const itens = selIds().map((id) => ({ e: el(id), b: boxDe(id) })).filter((i) => i.e && i.b);
    if (!itens.length) return;
    let ref = { x: 0, y: 0, w: W(), h: H() };
    if (itens.length > 1) {
      const x0 = Math.min(...itens.map((i) => i.b.x)), y0 = Math.min(...itens.map((i) => i.b.y));
      const x1 = Math.max(...itens.map((i) => i.b.x + i.b.w)), y1 = Math.max(...itens.map((i) => i.b.y + i.b.h));
      ref = { x: x0, y: y0, w: x1 - x0, h: y1 - y0 };
    }
    for (const { e, b } of itens) {
      if (e.locked) continue;
      let dx = 0, dy = 0;
      if (kind === 'left') dx = ref.x - b.x;
      if (kind === 'right') dx = ref.x + ref.w - (b.x + b.w);
      if (kind === 'hcenter') dx = ref.x + ref.w / 2 - (b.x + b.w / 2);
      if (kind === 'top') dy = ref.y - b.y;
      if (kind === 'bottom') dy = ref.y + ref.h - (b.y + b.h);
      if (kind === 'vcenter') dy = ref.y + ref.h / 2 - (b.y + b.h / 2);
      const nx = Math.max(0, r1(e.x + dx)), ny = Math.max(0, r1(e.y + dy));
      b.x += nx - e.x; b.y += ny - e.y;
      e.x = nx; e.y = ny;
    }
    mudar('alinhar', 0);
    renderProps();
  }
  function distribuir(eixo) {
    const itens = selIds().map((id) => ({ e: el(id), b: boxDe(id) })).filter((i) => i.e && i.b);
    if (itens.length < 3) return;
    const res = G.distribuir(itens.map((i) => ({ id: i.e.id, x: i.b.x, y: i.b.y, w: i.b.w, h: i.b.h })), eixo);
    itens.forEach(({ e, b }, n) => {
      if (e.locked) return;
      const r = res[n];
      const nx = Math.max(0, r1(e.x + r.dx)), ny = Math.max(0, r1(e.y + r.dy));
      b.x += nx - e.x; b.y += ny - e.y;
      e.x = nx; e.y = ny;
    });
    mudar('alinhar', 0);
    renderProps();
  }
  // Cópia com id novo, 2 mm para o lado (sem o travado, que é de quem copiou)
  function copiasDe(ids, desl) {
    return ids.map((id) => {
      const e = el(id);
      const c = { ...JSON.parse(JSON.stringify(e)), id: newId(), x: r1(e.x + desl), y: r1(e.y + desl) };
      delete c.locked;
      return c;
    });
  }
  function duplicar() {
    const ids = selIds();
    if (!ids.length) return;
    const novos = copiasDe(ids, 2);
    design.elements.push(...novos);
    area.setSelecao(novos.map((c) => c.id));
    mudar('duplicar', 0);
  }
  function copiar() {
    const ids = selIds();
    if (!ids.length) return false;
    clip = { items: ids.map((id) => JSON.parse(JSON.stringify(el(id)))), vezes: 0 };
    return true;
  }
  function colar() {
    if (!clip) return;
    clip.vezes++;
    const novos = clip.items.map((e) => {
      const c = { ...JSON.parse(JSON.stringify(e)), id: newId(), x: r1(e.x + 2 * clip.vezes), y: r1(e.y + 2 * clip.vezes) };
      delete c.locked;
      return c;
    });
    design.elements.push(...novos);
    area.setSelecao(novos.map((c) => c.id));
    mudar('colar', 0);
  }
  // Apaga os selecionados que não estão travados
  function apagarSel() {
    const ids = selIds().filter((id) => !el(id).locked);
    if (!ids.length) return;
    design.elements = design.elements.filter((e) => !ids.includes(e.id));
    area.setSelecao(selIds());
    mudar('apagar', 0);
    renderProps();
  }

  // ---------- adicionar ----------
  function adicionar(type) {
    const H0 = H();
    // o elemento novo vai para o espaço livre abaixo dos que já existem; se não couber,
    // desce 3 mm em relação ao anterior. Assim não nasce escondido em cima de outro.
    const tall = { texto: 4, codigo: Math.min(10, H0 / 3) + 3, qr: 12, imagem: Math.min(20, H0 - 4) }[type] || 4;
    const bottom = area.boxes().filter((b) => design.elements.some((e) => e.id === b.id))
      .reduce((m, b) => Math.max(m, b.y + b.h), 0);
    const step = (design.elements.length % 6) * 3;
    const free = design.elements.length && bottom + 1 + tall <= H0;
    const base = {
      id: newId(), type, rotation: 0,
      x: free ? 2 : Math.min(2 + step, Math.max(0, W() - 6)),
      y: free ? r1(bottom + 1) : Math.min(2 + step, Math.max(0, H0 - 4)),
    };
    const defaults = {
      texto: { text: 'Texto', fontMM: 3, bold: false, blockMM: 0, lines: 0, align: 'L' },
      codigo: { symbology: 'code128', text: '123456', heightMM: Math.min(10, H0 / 3), module: 2, showText: true },
      qr: { text: 'https://', qrSize: 3 },
      linha: { w: Math.max(5, W() - 4), thickness: 0.3, y: H0 / 2 },
      caixa: { x: 1, y: 1, w: W() - 2, h: H0 - 2, thickness: 0.3 },
      imagem: { w: Math.min(20, W() - 4), h: Math.min(20, H0 - 4), image: '', dither: false },
    };
    const e = { ...base, ...defaults[type] };
    if (type === 'imagem') { e.x = r1(Math.max(0, Math.min(e.x, W() - e.w))); e.y = r1(Math.max(0, Math.min(e.y, H0 - e.h))); }
    if (type === 'codigo') e.x = 4; // código novo nasce com x = 4
    design.elements.push(e);
    area.setSelecao([e.id]);
    mudar('adicionar', 0);
    if (type === 'texto') area.editarTexto(e.id, true);
    else if (type === 'codigo' || type === 'qr') P.focarConteudo($('#dz-props'));
  }
  document.querySelectorAll('[data-add]').forEach((b) => { b.onclick = () => adicionar(b.dataset.add); });

  // ---------- imagem ----------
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
        mudar('imagem', 0);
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

  // ---------- nova etiqueta, fechar ----------
  // Etiqueta nova começa com o rolo escolhido no painel de impressão, se houver.
  async function startBlank() {
    await carregaCfg();
    const b = blank();
    const r = (cfg.sizes || []).find((x) => x.id === cfg.preset);
    if (r) {
      b.widthMM = r.widthMM;
      b.heightMM = r.heightMM;
      b.columns = r.columns || 1;
      b.pitchMM = b.columns > 1 ? r.widthMM + (r.colGapMM || 0) : 0;
    }
    design = b;
    editing = { id: '', name: '', tags: '', lastSeq: 0 };
    test = { vars: {}, seqStart: 1, seqDigits: 3 };
    area.limpar();
    renderProps();
    renderList();
    resetHist();
    area.layout();
    agendarRender(0);
    apagarRascunho();
  }
  $('#dz-new').onclick = async () => {
    if (isDirty() && !(await h.confirmDialog('Nova etiqueta', 'Descartar a etiqueta atual? O que não foi salvo na biblioteca será perdido.', 'Descartar', true))) return;
    await startBlank();
  };
  // Fechar a etiqueta aberta da biblioteca: volta para a Biblioteca (pergunta se há mudança não salva).
  $('#dz-close').onclick = async () => {
    if (isDirty() && !(await h.confirmDialog('Fechar etiqueta', `“${editing.name}” tem mudanças que não foram salvas na biblioteca. Fechar e perder essas mudanças?`, 'Fechar sem salvar', true))) return;
    await startBlank();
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
        if (!selIds().length) renderProps(); // os valores de teste mostram o que acabou de ser digitado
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
        apagarRascunho();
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
      editing = { id: item.id, name: item.name, tags: item.tags.join(', '), lastSeq: item.lastSeq || 0 };
      test = { vars: {}, seqStart: (item.lastSeq || 0) + 1, seqDigits: 3 };
      area.limpar();
      h.switchTab('criador');
      renderProps();
      renderList();
      resetHist();
      area.layout();
      agendarRender(0);
      agendarRascunho();
    } catch (err) {
      toast(String(err), 'error');
    }
  }

  // ---------- rascunho (a última etiqueta, para voltar ao abrir o app) ----------
  // Grava 400 ms depois da última mudança. As gravações saem em fila, na ordem: a última é sempre a que fica.
  // Nada é gravado antes de ler o rascunho do disco (senão a abertura apagaria o que estava guardado).
  let rascunhoTimer = null, rascunhoFila = Promise.resolve(), rascunhoPronto = false, avisoRascunho = false;
  const rascunho = () => ({ design, itemId: editing.id, name: editing.name, tags: editing.tags, lastSeq: editing.lastSeq, savedAt: new Date().toISOString(), has: true });
  function agendarRascunho() {
    if (!rascunhoPronto) return;
    clearTimeout(rascunhoTimer);
    rascunhoTimer = setTimeout(() => {
      // etiqueta vazia e sem vínculo não é rascunho: limpa o que havia
      rascunhoFila = rascunhoFila.then(() => (design.elements.length || editing.id ? App.SaveDraft(rascunho()) : App.ClearDraft())).catch(() => {});
    }, 400);
  }
  // Nova etiqueta, Fechar e Salvar na biblioteca: cancela a gravação pendente e apaga o rascunho
  function apagarRascunho() {
    clearTimeout(rascunhoTimer);
    if (!rascunhoPronto) return;
    rascunhoFila = rascunhoFila.then(() => App.ClearDraft()).catch(() => {});
  }
  // Ao abrir o app: se há rascunho, a etiqueta volta com o vínculo da biblioteca e o "não salvo" certo.
  async function restaurarRascunho() {
    let d = null;
    try { d = await App.LoadDraft(); } catch { d = null; }
    await carregaCfg(); // os rolos cadastrados, para a lista de tamanhos
    rascunhoPronto = true;
    if (design.elements.length || editing.id) return; // a pessoa já abriu ou começou outra etiqueta
    if (!d || !d.has || !d.design) { await startBlank(); return; }
    design = d.design;
    design.elements = design.elements || [];
    editing = { id: d.itemId || '', name: d.name || '', tags: d.tags || '', lastSeq: d.lastSeq || 0 };
    test = { vars: {}, seqStart: editing.lastSeq + 1, seqDigits: 3 };
    // com vínculo, "não salvo" compara com a versão da biblioteca; se ela sumiu, a etiqueta vira nova
    let salvo = '';
    if (editing.id) {
      try { salvo = JSON.stringify(normaliza(await App.LibraryDesign(editing.id))); }
      catch { editing = { ...editing, id: '' }; }
    }
    area.limpar();
    resetHist();
    savedSnap = salvo;
    paintUndo();
    renderProps();
    renderList();
    area.layout();
    agendarRender(0);
    avisoRascunho = design.elements.length > 0;
  }
  const normaliza = (d) => { const c = JSON.parse(JSON.stringify(d)); c.elements = c.elements || []; return c; };

  // ---------- configurações (rolos) ----------
  async function carregaCfg() {
    try {
      const s = await App.GetSettings();
      cfg = { sizes: s.sizes || [], preset: s.preset || 'auto' };
    } catch { /* sem preferências: a etiqueta começa do tamanho padrão */ }
  }
  window.addEventListener('oficina:rolos', async () => {
    await carregaCfg();
    if (!selIds().length) renderProps();
  });

  // ---------- teclado (sem campo em foco e sem janela aberta) ----------
  const passo = (ev) => (ev.shiftKey ? 5 : ev.altKey ? 0.1 : 0.5);
  document.addEventListener('keydown', (ev) => {
    if (!$('#tab-criador').classList.contains('active')) return;
    if (!$('#modal').classList.contains('hidden')) return;
    const mod = ev.metaKey || ev.ctrlKey;
    if (mod && ev.key.toLowerCase() === 's') { ev.preventDefault(); $('#dz-save').click(); return; } // vale também dentro de um campo
    if (['INPUT', 'TEXTAREA', 'SELECT'].includes(document.activeElement?.tagName)) return;
    const k = ev.key.length === 1 ? ev.key.toLowerCase() : ev.key;
    if (mod) {
      const feito = (fn) => { ev.preventDefault(); fn(); };
      if (k === 'z') return feito(() => (ev.shiftKey ? refazer() : desfazer()));
      if (k === 'y') return feito(refazer);
      if (k === 'd') return feito(duplicar);
      if (k === 'c' && copiar()) return feito(() => {});
      if (k === 'x' && selIds().length) return feito(() => { copiar(); apagarSel(); });
      if (k === 'v' && clip) return feito(colar);
      if (k === 'a') return feito(() => area.setSelecao(design.elements.map((e) => e.id)));
      if (k === '=' || k === '+') return feito(() => area.zoomPasso(1.25));
      if (k === '-') return feito(() => area.zoomPasso(0.8));
      if (k === '0') return feito(() => area.ajustar());
      return;
    }
    if (k === '?') { ev.preventDefault(); ajuda(); return; }
    if (k === 'Escape') { if (selIds().length) { ev.preventDefault(); area.setSelecao([]); } return; }
    const ids = selIds();
    // Enter num botão é do botão; só com a área em foco ele edita o elemento
    if (k === 'Enter' && ids.length === 1 && document.activeElement?.tagName !== 'BUTTON' && document.activeElement?.tagName !== 'SUMMARY') {
      ev.preventDefault();
      const e = el(ids[0]);
      if (e.type === 'texto') area.editarTexto(e.id, true);
      else if (e.type === 'codigo' || e.type === 'qr') P.focarConteudo($('#dz-props'));
      return;
    }
    if (!ids.length) return;
    if (k === '[' || k === ']') { ev.preventDefault(); ordem(k === ']' ? 'frente' : 'tras'); return; }
    if (k === 'Delete' || k === 'Backspace') { ev.preventDefault(); apagarSel(); return; }
    const s = passo(ev);
    const setas = { ArrowLeft: [-s, 0], ArrowRight: [s, 0], ArrowUp: [0, -s], ArrowDown: [0, s] };
    if (setas[k]) {
      ev.preventDefault();
      if (area.moverSelecao(...setas[k])) { syncXY(); mudar('setas', 120); }
    }
  });

  // Janela com os atalhos (o botão "?" da barra de cima)
  function ajuda() {
    const linhas = [
      ['Setas', 'Mover 0,5 mm (Shift: 5 mm; Alt: 0,1 mm)'],
      ['Clique', 'Escolher um elemento; Shift+clique soma ou tira'],
      ['Arrastar no vazio', 'Selecionar vários com um retângulo'],
      ['Duplo clique', 'Editar o texto ou o conteúdo do código'],
      ['Enter', 'Editar o texto selecionado (Ctrl/⌘+Enter confirma; Esc cancela)'],
      ['Delete', 'Apagar o selecionado (travados ficam)'],
      ['Ctrl/⌘ + Z, Shift+Z, Y', 'Desfazer e refazer'],
      ['Ctrl/⌘ + C, X, V, D', 'Copiar, recortar, colar e duplicar'],
      ['Ctrl/⌘ + A', 'Selecionar tudo'],
      ['[ e ]', 'Para trás e para frente'],
      ['Ctrl/⌘ + + , − , 0', 'Zoom; 0 ajusta à área'],
      ['Ctrl/⌘ + roda do mouse', 'Zoom no ponto do cursor'],
      ['Alt (ao arrastar)', 'Solta o ímã'],
      ['Ctrl/⌘ + S', 'Salvar na biblioteca'],
    ];
    openModal(`<div class="modal-head"><h2>Atalhos do Criador</h2></div>
      <div class="modal-body"><table class="keys">${linhas.map(([a, b]) => `<tr><th><kbd>${esc(a)}</kbd></th><td>${esc(b)}</td></tr>`).join('')}</table></div>
      <div class="modal-foot"><button data-a="c" class="primary">Fechar</button></div>`, 'small').querySelector('[data-a=c]').onclick = closeModal;
  }
  $('#dz-help').onclick = ajuda;

  // ---------- barra de cima: desfazer, refazer, zoom ----------
  $('#dz-undo').onclick = desfazer;
  $('#dz-redo').onclick = refazer;
  $('#dz-zoom-out').onclick = () => area.zoomPasso(0.8);
  $('#dz-zoom-in').onclick = () => area.zoomPasso(1.25);
  $('#dz-zoom-fit').onclick = () => area.ajustar();
  $('#dz-zoom-pct').onclick = () => area.zoomReal();
  window.addEventListener('resize', () => { if ($('#tab-criador').classList.contains('active')) area.layout(); });

  $('#dz-undo').insertAdjacentHTML('afterbegin', icon('desfazer'));
  $('#dz-redo').insertAdjacentHTML('afterbegin', icon('refazer'));

  // Início: volta a última etiqueta (rascunho), ou começa uma nova com o rolo escolhido
  restaurarRascunho();

  return {
    show() {
      area.layout();
      agendarRender(0);
      if (avisoRascunho) { avisoRascunho = false; toast(t('Sua última etiqueta continua aqui.')); }
    },
    load,
    // Nome/tags mudaram pela Biblioteca: a etiqueta aberta aqui acompanha.
    renamed(id, name, tags) {
      if (editing.id !== id) return;
      editing = { ...editing, name, tags };
      updateVarsSummary();
      agendarRascunho();
    },
    refreshTarget,
  };
}
