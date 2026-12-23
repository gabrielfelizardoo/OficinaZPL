// Painel do Criador: lista de elementos (esquerda) e propriedades (direita). Monta o HTML e liga os campos.
// Quem muda o desenho é quem chama (designer.js), pelas funções em "acoes".
import { icon } from '../icons.js';

export const SYMBOLOGIES = [
  ['ean13', 'EAN-13 (produto / GTIN)'],
  ['upca', 'UPC-A (produto importado)'],
  ['ean8', 'EAN-8 (código curto)'],
  ['code128', 'Code 128 (SKU, lote, logística)'],
  ['code39', 'Code 39 (indústria)'],
  ['itf', 'ITF / 2 de 5 (caixa, ITF-14)'],
  ['datamatrix', 'DataMatrix (peças pequenas)'],
  ['pdf417', 'PDF417 (documentos)'],
];
export const TYPE_NAMES = { texto: 'Texto', codigo: 'Código de barras', qr: 'QR code', linha: 'Linha', caixa: 'Caixa', imagem: 'Imagem' };
const VAR_SNIPPETS = [['{{data}}', 'data'], ['{{data+30}}', 'validade'], ['{{hora}}', 'hora'], ['{{seq}}', 'nº seq.'], ['{{lote}}', 'lote']];
const ALIGNS = [
  ['left', 'al-left', 'Alinhar à esquerda'], ['hcenter', 'al-hcenter', 'Centralizar na horizontal'], ['right', 'al-right', 'Alinhar à direita'],
  ['top', 'al-top', 'Alinhar em cima'], ['vcenter', 'al-vcenter', 'Centralizar na vertical'], ['bottom', 'al-bottom', 'Alinhar embaixo'],
];
const ROTACOES = [[0, '0°'], [90, '90°'], [180, '180°'], [270, '270°']];

const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
const fmtNum = (v) => String(Math.round((+v || 0) * 100) / 100).replace('.', ',');

// Lê um número digitado: aceita vírgula; vazio ou inválido devolve null (nunca vira 0).
export function lerNumero(s) {
  const txt = String(s ?? '').trim().replace(',', '.');
  if (!/^-?(\d+\.?\d*|\.\d+)$/.test(txt)) return null;
  return parseFloat(txt);
}

// Campo numérico: enquanto digita, só aplica valores válidos; ao sair, um inválido volta ao último bom.
export function ligaNumeros(root, aplica) {
  root.querySelectorAll('input[data-num]').forEach((inp) => {
    let bom = inp.value;
    const min = parseFloat(inp.dataset.min ?? '0');
    const inteiro = inp.dataset.int === '1';
    inp.addEventListener('input', () => {
      let v = lerNumero(inp.value);
      if (v === null || v < min) return;
      if (inteiro) v = Math.round(v);
      bom = inp.value;
      aplica(inp.dataset.num, v, inp);
    });
    inp.addEventListener('blur', () => {
      if (lerNumero(inp.value) === null || lerNumero(inp.value) < min) inp.value = bom;
    });
  });
}

const numCampo = (k, label, v, o = {}) =>
  `<label>${label}<input type="text" inputmode="decimal" data-num="${k}" data-min="${o.min ?? 0}" ${o.int ? 'data-int="1"' : ''} value="${fmtNum(v)}"></label>`;
const chk = (k, label, v) => `<label class="check-row"><input type="checkbox" data-k="${k}" ${v ? 'checked' : ''}> ${label}</label>`;
const selCampo = (k, label, v, opts) => `<label>${label}<select data-k="${k}">${opts.map(([val, txt]) => `<option value="${val}" ${String(v) === String(val) ? 'selected' : ''}>${esc(txt)}</option>`).join('')}</select></label>`;
const chips = () => `<div class="var-chips">${VAR_SNIPPETS.map(([s, n]) => `<button type="button" class="chip" data-ins="${esc(s)}" title="Inserir ${esc(s)}">+ ${esc(n)}</button>`).join('')}</div>`;

// ---------- lista de elementos ----------
// A lista tem textos da pessoa (não se traduzem), então o nome do tipo é traduzido aqui.
let t = (s) => s;
export function usarTraducao(fn) { t = fn; }
export function rotuloElemento(e) {
  const txt = (e.text || '').replace(/\s+/g, ' ').trim(), tipo = t(TYPE_NAMES[e.type]);
  // no texto, o próprio conteúdo já diz qual é; nos códigos, o tipo ajuda
  if (!txt || !['texto', 'codigo', 'qr'].includes(e.type)) return tipo;
  return e.type === 'texto' ? txt : `${e.type === 'qr' ? 'QR' : t('Código')}: ${txt}`;
}
export function htmlLista(design, sel) {
  if (!design.elements.length) return '<p class="muted small">A etiqueta está vazia. Use “Adicionar”, ao lado.</p>';
  // de cima para baixo: o último desenhado (o de cima) fica primeiro
  const linhas = design.elements.map((e, i) => ({ e, n: i + 1 })).reverse();
  return `<ol class="dz-layers" aria-label="Elementos, do de cima para o de baixo">${linhas.map(({ e, n }) => {
    const on = sel.includes(e.id);
    return `<li class="dz-row${on ? ' on' : ''}">
      <button type="button" translate="no" data-pick="${esc(e.id)}" aria-pressed="${on}" title="${esc(rotuloElemento(e))}"><span class="dz-num">${n}</span><span class="dz-nome">${esc(rotuloElemento(e))}</span></button>
      <button type="button" class="ghost icon-btn${e.locked ? ' on' : ''}" data-lock="${esc(e.id)}" aria-pressed="${!!e.locked}" translate="no" aria-label="${esc(t(e.locked ? 'Destravar' : 'Travar'))} ${esc(rotuloElemento(e))}" title="${esc(t(e.locked ? 'Destravar' : 'Travar: não move nem apaga'))}">${icon('travado')}</button>
    </li>`;
  }).join('')}</ol>
  ${sel.length ? `<div class="row2 dz-order"><button type="button" class="ghost" data-ordem="frente" title="Para frente (])">${icon('frente')}Para frente</button><button type="button" class="ghost" data-ordem="tras" title="Para trás ([)">${icon('tras')}Para trás</button></div>` : ''}`;
}
// Assinatura da lista: só redesenha quando muda o que aparece nela
export const assinaturaLista = (design, sel) => JSON.stringify([design.elements.map((e) => [e.id, e.type, !!e.locked, rotuloElemento(e)]), sel]);

// ---------- etiqueta (rolo e medidas) ----------
// O rolo cadastrado que bate com as medidas da etiqueta (ou undefined).
export function casaRolo(design, rolos) {
  const cols = design.columns || 1;
  const pitch = design.pitchMM || design.widthMM;
  return rolos.find((r) => +r.widthMM === +design.widthMM && +r.heightMM === +design.heightMM && (r.columns || 1) === cols &&
    (cols === 1 || Math.abs((r.widthMM + (r.colGapMM || 0)) - pitch) < 0.01));
}

export function htmlEtiqueta(design, rolos) {
  const cols = design.columns || 1;
  const pitch = design.pitchMM || design.widthMM;
  const rolo = casaRolo(design, rolos);
  const escolhido = rolo ? rolo.id : 'outro';
  return `<h4>Etiqueta</h4>
    <label>Rolo ou tamanho<select id="dz-roll"><option value="outro" ${escolhido === 'outro' ? 'selected' : ''}>Outro tamanho</option>
      ${rolos.map((r) => `<option value="${esc(r.id)}" translate="no" ${escolhido === r.id ? 'selected' : ''}>${esc(r.name)} – ${fmtNum(r.widthMM)} x ${fmtNum(r.heightMM)} mm</option>`).join('')}</select></label>
    <div class="row2">${numCampo('widthMM', 'Largura (mm)', design.widthMM, { min: 10 })}${numCampo('heightMM', 'Altura (mm)', design.heightMM, { min: 5 })}</div>
    <div class="row2">${numCampo('columns', 'Colunas', cols, { min: 1, int: true })}<span id="dz-pitch-wrap" class="${cols > 1 ? '' : 'hidden'}">${numCampo('pitchMM', 'Distância entre colunas (mm)', pitch, { min: 5 })}</span></div>`;
}

// ---------- valores de teste ----------
export function htmlTeste(info, test) {
  return `<h4>Valores de teste</h4>
    <p class="hint">A prévia usa estes valores. Na hora de imprimir você confirma ou troca.</p>
    ${info.custom.length ? info.custom.map((v) => `<label translate="no">{{${esc(v)}}}<input type="text" data-var="${esc(v)}"></label>`).join('') : '<p class="muted small">Nenhuma variável livre (como {{lote}}) nesta etiqueta.</p>'}
    ${info.usesSeq ? `<div class="row2">${numCampo('seqStart', 'Seq. começa em', test.seqStart, { int: true })}${numCampo('seqDigits', 'Dígitos', test.seqDigits, { int: true })}</div>` : ''}`;
}

// ---------- um elemento ----------
export function htmlElemento(e, idx) {
  let corpo = '', medidas = '';
  if (e.type === 'texto') {
    const fixa = e.blockMM > 0;
    corpo = `
      <label>Texto<textarea data-k="text" rows="3" placeholder="Enter quebra a linha"></textarea></label>
      ${chips()}
      <label>Tamanho da letra (mm)</label>
      <div class="stepper-num"><button type="button" class="ghost" data-step="-0.5" aria-label="Diminuir a letra">−</button>
        <input type="text" inputmode="decimal" data-num="fontMM" data-min="0.5" value="${fmtNum(e.fontMM)}" aria-label="Tamanho da letra (mm)">
        <button type="button" class="ghost" data-step="0.5" aria-label="Aumentar a letra">+</button></div>
      <div class="text-style">${chk('bold', 'Negrito', e.bold)}<div class="align3" role="group" aria-label="Alinhamento do texto">
        ${[['L', 'tx-esq', 'Alinhar texto à esquerda'], ['C', 'tx-cen', 'Centralizar texto'], ['R', 'tx-dir', 'Alinhar texto à direita']].map(([m, ic, tt]) =>
          `<button type="button" class="ghost icon-btn" data-talign="${m}" aria-pressed="${(e.align || 'L') === m}" aria-label="${tt}" title="${tt}">${icon(ic)}</button>`).join('')}
      </div></div>`;
    corpo += `${chk('fit', 'Diminuir a letra até caber', !!e.fit)}
      ${e.fit ? '<p class="hint">Cada linha fica inteira: a letra diminui quando o texto é comprido.</p>' : ''}`;
    medidas = `<label>Largura do texto<select data-k="largura">
        <option value="auto" ${fixa ? '' : 'selected'}>Automática</option><option value="fixa" ${fixa ? 'selected' : ''}>Fixa</option></select></label>
      ${fixa ? `${numCampo('blockMM', 'Largura (mm)', e.blockMM)}${e.fit ? '' : '<p class="hint">Na largura fixa, o texto quebra de linha sozinho.</p>'}` : ''}
      ${fixa && e.lines >= 1 ? `<div class="row2">${numCampo('lines', 'Máximo de linhas', e.lines, { int: true, min: 1 })}<button type="button" class="ghost small" data-semlimite>Sem limite</button></div>` : ''}
      ${selCampo('rotation', 'Rotação', e.rotation, ROTACOES)}`;
  } else if (e.type === 'codigo') {
    corpo = `${selCampo('symbology', 'Tipo', e.symbology, SYMBOLOGIES)}
      <label>Conteúdo<input type="text" data-k="text"></label>${chips()}
      ${chk('showText', 'Mostrar número embaixo', e.showText)}`;
    medidas = `<div class="row2">${numCampo('heightMM', 'Altura (mm)', e.heightMM, { min: 2 })}${numCampo('module', 'Largura da barra', e.module, { min: 1, int: true })}</div>
      <p class="hint">2 é o comum; aumente se o leitor não lê.</p>
      ${selCampo('rotation', 'Rotação', e.rotation, ROTACOES)}`;
  } else if (e.type === 'qr') {
    corpo = `<label>Conteúdo (link, texto…)<textarea data-k="text" rows="3"></textarea></label>${chips()}
      ${numCampo('qrSize', 'Tamanho (1 a 10)', e.qrSize, { min: 1, int: true })}`;
  } else if (e.type === 'linha') {
    corpo = `${numCampo('w', 'Comprimento (mm)', e.w, { min: 0.5 })}${numCampo('thickness', 'Espessura (mm)', e.thickness, { min: 0.1 })}
      ${selCampo('rotation', 'Direção', e.rotation, [[0, 'Horizontal'], [90, 'Vertical']])}`;
  } else if (e.type === 'imagem') {
    corpo = `<button type="button" data-act="img" class="primary">${e.image ? 'Trocar imagem…' : 'Escolher imagem…'}</button>
      <p class="hint">PNG ou JPG. A imagem é ajustada à área abaixo, mantendo a proporção.</p>
      <div class="row2">${numCampo('w', 'Largura (mm)', e.w, { min: 1 })}${numCampo('h', 'Altura (mm)', e.h, { min: 1 })}</div>
      ${chk('dither', 'Pontilhar (para fotos e degradês)', e.dither)}`;
  } else if (e.type === 'caixa') {
    corpo = `<div class="row2">${numCampo('w', 'Largura (mm)', e.w, { min: 1 })}${numCampo('h', 'Altura (mm)', e.h, { min: 1 })}</div>
      ${numCampo('thickness', 'Espessura (mm)', e.thickness, { min: 0.1 })}`;
  }
  const trava = e.locked ? 'Destravar' : 'Travar';
  return `<div class="dz-head"><h4><span class="dz-num">${idx}</span> ${TYPE_NAMES[e.type]}</h4>
      <button type="button" class="ghost icon-btn" data-act="dup" title="Duplicar (Ctrl/⌘ D)" aria-label="Duplicar">${icon('duplicar')}</button>
      <button type="button" class="ghost icon-btn${e.locked ? ' on' : ''}" data-act="travar" aria-pressed="${!!e.locked}" title="${trava}" aria-label="${trava}">${icon('travado')}</button>
      <button type="button" class="ghost icon-btn danger" data-act="del" title="Apagar (Delete)" aria-label="Apagar">${icon('excluir')}</button></div>
    ${e.locked ? '<p class="hint">Travado: não move nem apaga. Destrave na lista para mudar a posição.</p>' : ''}
    ${corpo}
    <h4>Posição e tamanho</h4>
    <div class="row2">${numCampo('x', 'X (mm)', e.x)}${numCampo('y', 'Y (mm)', e.y)}</div>
    ${medidas}
    <p class="hint">Alinhar na etiqueta</p>
    <div class="align-btns" role="group" aria-label="Alinhar na etiqueta">
      ${ALIGNS.map(([k, ic, tt]) => `<button type="button" class="ghost icon-btn" data-align="${k}" title="${tt}" aria-label="${tt}">${icon(ic)}</button>`).join('')}
    </div>`;
}

// ---------- vários elementos ----------
export function htmlVarios(ids, design) {
  const n = ids.length;
  const todos = design.elements.filter((e) => ids.includes(e.id)).every((e) => e.locked);
  return `<h4>${n} elementos selecionados</h4>
    <p class="hint">Mova com o mouse ou com as setas. Travados não se movem. Alt solta o ímã.</p>
    <p class="hint">Alinhar entre eles</p>
    <div class="align-btns" role="group" aria-label="Alinhar entre os selecionados">
      ${ALIGNS.map(([k, ic, tt]) => `<button type="button" class="ghost icon-btn" data-align="${k}" title="${tt}" aria-label="${tt}">${icon(ic)}</button>`).join('')}
    </div>
    ${n >= 3 ? `<p class="hint">Distribuir</p><div class="align-btns" role="group" aria-label="Distribuir">
      <button type="button" class="ghost icon-btn" data-dist="x" title="Espaços iguais na horizontal" aria-label="Espaços iguais na horizontal">${icon('dist-x')}</button>
      <button type="button" class="ghost icon-btn" data-dist="y" title="Espaços iguais na vertical" aria-label="Espaços iguais na vertical">${icon('dist-y')}</button></div>` : ''}
    <div class="row2 actions">
      <button type="button" data-act="dup">${icon('duplicar')}Duplicar</button>
      <button type="button" class="danger" data-act="del">Apagar</button>
    </div>
    <button type="button" class="ghost" data-act="travar">${icon('travado')}${todos ? 'Destravar todos' : 'Travar todos'}</button>`;
}

// Liga os campos e botões de um elemento. "a" traz as ações; "e" é o elemento atual (lido na hora).
export function ligaElemento(root, e, a) {
  const txt = root.querySelector('[data-k=text]');
  if (txt) txt.value = e.text || '';
  root.querySelectorAll('[data-k]').forEach((inp) => {
    const k = inp.dataset.k;
    if (k === 'text' || k === 'largura') return;
    const ev = inp.tagName === 'SELECT' || inp.type === 'checkbox' ? 'change' : 'input';
    inp.addEventListener(ev, () => {
      if (inp.type === 'checkbox') { a.mudar((x) => { x[k] = inp.checked; }, 'campo'); if (k === 'fit') a.repintar(); }
      else if (k === 'rotation' || k === 'symbology') a.mudar((x) => { x[k] = k === 'rotation' ? parseInt(inp.value) || 0 : inp.value; }, 'campo');
      else a.mudar((x) => { x[k] = inp.value; }, 'campo');
    });
  });
  if (txt) txt.addEventListener('input', () => a.mudar((x) => { x.text = txt.value; }, 'digitar'));
  const larg = root.querySelector('[data-k=largura]');
  if (larg) larg.addEventListener('change', () => a.largura(larg.value));
  ligaNumeros(root, (k, v) => a.campo(k, v));
  root.querySelectorAll('[data-step]').forEach((b) => { b.onclick = () => a.letra(parseFloat(b.dataset.step)); });
  root.querySelectorAll('[data-talign]').forEach((b) => { b.onclick = () => a.talign(b.dataset.talign); });
  root.querySelectorAll('[data-ins]').forEach((b) => {
    b.onclick = () => {
      const i = root.querySelector('[data-k=text]');
      if (!i) return;
      const s = i.selectionStart ?? i.value.length;
      i.value = i.value.slice(0, s) + b.dataset.ins + i.value.slice(i.selectionEnd ?? s);
      a.mudar((x) => { x.text = i.value; }, 'digitar');
      i.focus();
    };
  });
  root.querySelectorAll('[data-align]').forEach((b) => { b.onclick = () => a.alinhar(b.dataset.align); });
  const semL = root.querySelector('[data-semlimite]');
  if (semL) semL.onclick = () => a.mudar((x) => { x.lines = 0; }, 'campo');
  const img = root.querySelector('[data-act=img]');
  if (img) img.onclick = () => a.imagem();
  root.querySelector('[data-act=dup]').onclick = () => a.duplicar();
  root.querySelector('[data-act=del]').onclick = () => a.apagar();
  root.querySelector('[data-act=travar]').onclick = () => a.travar();
}

// Liga os botões de vários elementos
export function ligaVarios(root, a) {
  root.querySelectorAll('[data-align]').forEach((b) => { b.onclick = () => a.alinhar(b.dataset.align); });
  root.querySelectorAll('[data-dist]').forEach((b) => { b.onclick = () => a.distribuir(b.dataset.dist); });
  root.querySelector('[data-act=dup]').onclick = () => a.duplicar();
  root.querySelector('[data-act=del]').onclick = () => a.apagar();
  root.querySelector('[data-act=travar]').onclick = () => a.travar();
}

// Liga a seção "Etiqueta" e os valores de teste (quando nada está selecionado).
export function ligaEtiqueta(root, a) {
  const roll = root.querySelector('#dz-roll');
  if (roll) roll.onchange = () => a.rolo(roll.value);
  // medidas da etiqueta e a sequência de teste (seqStart, seqDigits) passam por "medida"
  ligaNumeros(root, (k, v) => a.medida(k, v));
  root.querySelectorAll('[data-var]').forEach((i) => { i.value = a.valorTeste(i.dataset.var); i.oninput = () => a.valorTesteSet(i.dataset.var, i.value); });
}

// Pede o foco no campo de conteúdo (código ou QR), com tudo selecionado.
export function focarConteudo(root) {
  const c = root.querySelector('[data-k=text]');
  if (c) { c.focus(); c.select(); }
}
