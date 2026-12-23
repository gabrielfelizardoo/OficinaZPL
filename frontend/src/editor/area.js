// Área de desenho do Criador: uma camada de imagem por elemento, contornos, alças, zoom e edição
// de texto em cima da etiqueta. As contas estão em geometria.js; aqui é DOM e ponteiro.
import { icon } from '../icons.js';
import { alvo, noRetangulo, encaixar, linhasDeEncaixe, redimensionar, alcas, caixaNova, caixaPrevista, quadro } from './geometria.js';

const MM_PX = 96 / 25.4; // 100% = tamanho real na tela (96 px por polegada)
const ZOOM_MIN = 2, ZOOM_MAX = 40; // pixels por mm
const TOL_PX = 6; // distância do ímã, em pixels na tela
const CURSOR = { n: 'ns-resize', s: 'ns-resize', l: 'ew-resize', o: 'ew-resize', nl: 'nesw-resize', so: 'nesw-resize', no: 'nwse-resize', sl: 'nwse-resize' };
const r1 = (v) => Math.round(v * 10) / 10;
const clamp = (v, a, b) => Math.min(b, Math.max(a, v));
const fmt = (v) => r1(v).toFixed(1).replace('.', ',');

export function criarArea({ $, getDesign, aoSelecionar, aoMudar, aoZoom, aoDuplo }) {
  let scale = 8;
  let modo = 'ajustar'; // 'ajustar' (padrão, usa a área livre) ou 'num' (zoom escolhido)
  let boxes = [];
  let sel = [];
  let hover = null;
  let gesto = null;
  let rubber = null;
  let tip = null; // {texto, left, top} em pixels da área
  let guias = { x: null, y: null };
  let congelados = new Set();
  let soltou = false;
  let fecharTexto = null; // fecha a edição aberta (confirmando)
  let editando = null; // texto sendo editado em cima da etiqueta: some a camada e as alças dele
  const camadas = new Map(); // id -> <img>
  // Texto e códigos têm o contorno um pouco para fora, para as alças não cobrirem as letras.
  const folgaPx = (e) => (['texto', 'codigo', 'qr'].includes(e.type) ? 5 : 0);

  const stage = () => $('#dz-stage');
  const el = (id) => getDesign().elements.find((e) => e.id === id);
  const boxDe = (id) => boxes.find((b) => b.id === id);
  const bloqueado = (id) => !!el(id)?.locked;
  const pontoMM = (ev) => {
    const r = stage().getBoundingClientRect();
    return { x: (ev.clientX - r.left) / scale, y: (ev.clientY - r.top) / scale };
  };
  const pontoPx = (ev) => {
    const r = stage().getBoundingClientRect();
    return { left: ev.clientX - r.left + 14, top: ev.clientY - r.top + 14 };
  };

  // ---------- tamanho e zoom ----------
  function layout() {
    const d = getDesign();
    if (modo === 'ajustar') {
      const wrap = $('#dz-wrap');
      const cs = getComputedStyle(wrap);
      const aw = wrap.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight) - 4;
      const ah = wrap.clientHeight - parseFloat(cs.paddingTop) - parseFloat(cs.paddingBottom) - 4;
      scale = clamp(Math.min(aw / d.widthMM, ah / d.heightMM), ZOOM_MIN, ZOOM_MAX);
    }
    tamanhoPalco();
    pintar();
    aoZoom(Math.round((scale / MM_PX) * 100), modo);
  }
  function tamanhoPalco() {
    const d = getDesign();
    const st = stage();
    st.style.width = d.widthMM * scale + 'px';
    st.style.height = d.heightMM * scale + 'px';
  }
  // Muda o zoom; com ancora (ponto na tela), o que está sob ele fica parado.
  function aplicarEscala(novo, ancora) {
    const wrap = $('#dz-wrap'), st = stage();
    let mx = 0, my = 0, cx = 0, cy = 0;
    if (ancora) {
      const r = st.getBoundingClientRect(), wr = wrap.getBoundingClientRect();
      mx = (ancora.x - r.left) / scale; my = (ancora.y - r.top) / scale;
      cx = ancora.x - wr.left; cy = ancora.y - wr.top;
    }
    scale = clamp(novo, ZOOM_MIN, ZOOM_MAX);
    tamanhoPalco();
    if (ancora) {
      wrap.scrollLeft = st.offsetLeft + mx * scale - cx;
      wrap.scrollTop = st.offsetTop + my * scale - cy;
    }
    pintar();
    aoZoom(Math.round((scale / MM_PX) * 100), modo);
  }

  // ---------- desenho ----------
  // Uma camada por elemento: a imagem já vem do motor; aqui só se posiciona.
  function sincronizarCamadas() {
    const paper = $('#dz-paper');
    const vivos = new Set();
    boxes.forEach((b, i) => {
      if (!b.img) return;
      vivos.add(b.id);
      let img = camadas.get(b.id);
      if (!img) {
        img = document.createElement('img');
        img.className = 'dz-layer';
        img.alt = '';
        img.draggable = false;
        camadas.set(b.id, img);
        paper.appendChild(img);
      }
      if (img.dataset.src !== b.img) { img.dataset.src = b.img; img.src = b.img; }
      img.style.left = b.x * scale + 'px';
      img.style.top = b.y * scale + 'px';
      img.style.width = b.w * scale + 'px';
      img.style.height = b.h * scale + 'px';
      img.style.zIndex = i + 1;
      img.style.visibility = b.id === editando ? 'hidden' : '';
    });
    for (const [id, img] of camadas) if (!vivos.has(id)) { img.remove(); camadas.delete(id); }
  }

  // Contornos (só do que está selecionado ou sob o mouse), alças, guias, retângulo e dica.
  function pintarSobreposicao() {
    const d = getDesign();
    const ov = $('#dz-overlay');
    stage().classList.toggle('com-sel', sel.length > 0);
    let h = '';
    for (const b of boxes) {
      const e = d.elements.find((x) => x.id === b.id);
      if (!e) continue;
      const selecionado = sel.includes(b.id);
      if ((!selecionado && b.id !== hover) || b.id === editando) continue;
      const cls = selecionado ? 'dz-box sel' : 'dz-box hov';
      const q = quadro(e, b);
      const f = folgaPx(e);
      // o que passa muito da etiqueta tem o contorno cortado perto da borda (senão a área ganharia rolagem)
      const m = 12, x0 = Math.max(q.x * scale - f, -m), y0 = Math.max(q.y * scale - f, -m);
      const x1 = Math.min((q.x + q.w) * scale + f, d.widthMM * scale + m), y1 = Math.min((q.y + q.h) * scale + f, d.heightMM * scale + m);
      if (x1 <= x0 || y1 <= y0) continue;
      h += `<div class="${cls}" style="left:${x0}px;top:${y0}px;width:${x1 - x0}px;height:${y1 - y0}px"></div>`;
    }
    // imagem ainda não escolhida: um lugar marcado, para não sumir da etiqueta
    for (const b of boxes) {
      const e = d.elements.find((x) => x.id === b.id);
      if (!e || e.type !== 'imagem' || e.image) continue;
      const vw = Math.min(b.w, d.widthMM - b.x), vh = Math.min(b.h, d.heightMM - b.y);
      if (vw > 0 && vh > 0) h += `<div class="dz-vazio" style="left:${b.x * scale}px;top:${b.y * scale}px;width:${vw * scale}px;height:${vh * scale}px">${icon('imagem')}</div>`;
    }
    if (sel.length === 1 && !bloqueado(sel[0]) && sel[0] !== editando) {
      const e = el(sel[0]), bx = boxDe(sel[0]);
      if (e && bx) {
        const b = quadro(e, bx);
        const pos = { n: [b.x + b.w / 2, b.y], s: [b.x + b.w / 2, b.y + b.h], l: [b.x + b.w, b.y + b.h / 2], o: [b.x, b.y + b.h / 2],
          nl: [b.x + b.w, b.y], no: [b.x, b.y], sl: [b.x + b.w, b.y + b.h], so: [b.x, b.y + b.h] };
        for (const a of alcas(e)) {
          const [px, py] = pos[a];
          const f = folgaPx(e);
          const ox = a.includes('l') ? f : a.includes('o') ? -f : 0, oy = a.includes('s') && a !== 'l' ? f : a.includes('n') ? -f : 0;
          h += `<div class="dz-handle" data-alca="${a}" style="left:${px * scale + ox}px;top:${py * scale + oy}px;cursor:${CURSOR[a]}" aria-hidden="true"></div>`;
        }
      }
    }
    if (guias.x !== null) h += `<div class="dz-guide v" style="left:${guias.x * scale}px"></div>`;
    if (guias.y !== null) h += `<div class="dz-guide h" style="top:${guias.y * scale}px"></div>`;
    if (rubber) h += `<div class="dz-rubber" style="left:${rubber.x * scale}px;top:${rubber.y * scale}px;width:${rubber.w * scale}px;height:${rubber.h * scale}px"></div>`;
    if (tip) h += `<div class="dz-tip" style="left:${tip.left}px;top:${tip.top}px">${tip.texto}</div>`;
    ov.innerHTML = h;
  }
  function pintar() {
    if (!getDesign()) return;
    sincronizarCamadas();
    pintarSobreposicao();
  }

  // Recebe o resultado do motor (RenderDesign). Desenhos antigos não chegam aqui (a tela descarta).
  // O que está sendo arrastado mantém a posição local: a resposta atrasada não o puxa de volta.
  function aplicar(res) {
    const novos = res.boxes.map((b) => {
      if (!congelados.has(b.id)) return b;
      // redimensionando, o desenho certo entra assim que chega; movendo, vale a posição do ponteiro
      if (gesto && gesto.tipo === 'redim') return b;
      const local = boxDe(b.id);
      return local ? { ...b, x: local.x, y: local.y } : b;
    });
    boxes = novos;
    if (soltou) { congelados = new Set(); soltou = false; }
    pintar();
  }

  // ---------- seleção ----------
  function setSelecao(ids) {
    if (editando && !ids.includes(editando) && fecharTexto) fecharTexto(true); // foi para outro elemento
    const igual = ids.length === sel.length && ids.every((x, i) => x === sel[i]);
    sel = ids;
    if (!igual) aoSelecionar(sel.slice());
    pintar();
  }

  // ---------- ponteiro ----------
  const stageEl = () => stage();
  stageEl().addEventListener('pointerdown', (ev) => {
    if (ev.button !== 0) return;
    if (ev.target.closest('#dz-edit')) return; // o texto em edição cuida do próprio clique
    const d = getDesign();
    stageEl().focus({ preventScroll: true });
    stageEl().setPointerCapture(ev.pointerId);
    const hd = ev.target.closest('.dz-handle');
    if (hd && sel.length === 1) {
      const id = sel[0], e = el(id), b = boxDe(id);
      gesto = { tipo: 'redim', alca: hd.dataset.alca, id, sx: ev.clientX, sy: ev.clientY, eIni: JSON.parse(JSON.stringify(e)), bIni: quadro(e, b), moved: false, t: 0 };
      congelados = new Set([id]);
      ev.preventDefault();
      return;
    }
    const p = pontoMM(ev);
    const id = alvo(boxes, d.elements, p.x, p.y, 4 / scale);
    if (id) {
      if (ev.shiftKey) {
        // Shift+clique: junta ou tira da seleção
        setSelecao(sel.includes(id) ? sel.filter((x) => x !== id) : [...sel, id]);
        return;
      }
      if (!sel.includes(id)) setSelecao([id]);
      const ids = sel.filter((x) => !bloqueado(x));
      if (ids.length) {
        const ini = ids.map((i) => ({ id: i, x: el(i).x, y: el(i).y, box: { ...boxDe(i) } }));
        const xs = ini.map((i) => i.box.x), ys = ini.map((i) => i.box.y);
        const x1 = ini.map((i) => i.box.x + i.box.w), y1 = ini.map((i) => i.box.y + i.box.h);
        const gb = { x: Math.min(...xs), y: Math.min(...ys), w: Math.max(...x1) - Math.min(...xs), h: Math.max(...y1) - Math.min(...ys) };
        gesto = { tipo: 'mover', sx: ev.clientX, sy: ev.clientY, ini, gb, ids, moved: false, clique: id };
        congelados = new Set(ids);
      }
      ev.preventDefault();
      return;
    }
    // vazio: retângulo de seleção (Shift soma)
    gesto = { tipo: 'ret', x0: p.x, y0: p.y, sx: ev.clientX, sy: ev.clientY, base: ev.shiftKey ? sel.slice() : [], moved: false, shift: ev.shiftKey };
    ev.preventDefault();
  });

  stageEl().addEventListener('pointermove', (ev) => {
    if (!gesto) { atualizarHover(ev); return; }
    const g = gesto;
    if (!g.moved && Math.hypot(ev.clientX - g.sx, ev.clientY - g.sy) < 3) return;
    g.moved = true;
    if (g.tipo === 'mover') moverArrasto(ev, g);
    else if (g.tipo === 'redim') redimArrasto(ev, g);
    else retanguloArrasto(ev, g);
  });

  function atualizarHover(ev) {
    const t = ev.target.closest && ev.target.closest('.dz-handle');
    if (t) { stageEl().style.cursor = CURSOR[t.dataset.alca] || 'pointer'; return; }
    const p = pontoMM(ev);
    const id = alvo(boxes, getDesign().elements, p.x, p.y, 4 / scale);
    stageEl().style.cursor = id ? 'move' : 'default';
    if (id !== hover) { hover = id; pintarSobreposicao(); }
  }

  function moverArrasto(ev, g) {
    const d = getDesign();
    let dx = (ev.clientX - g.sx) / scale, dy = (ev.clientY - g.sy) / scale;
    const W = d.widthMM, H = d.heightMM;
    const limita = () => {
      // x e y não ficam negativos; o conjunto fica com pelo menos 1 mm dentro da etiqueta
      dx = Math.max(dx, -Math.min(...g.ini.map((i) => i.x)), 1 - (g.gb.x + g.gb.w));
      dx = Math.min(dx, W - 1 - g.gb.x);
      dy = Math.max(dy, -Math.min(...g.ini.map((i) => i.y)), 1 - (g.gb.y + g.gb.h));
      dy = Math.min(dy, H - 1 - g.gb.y);
    };
    limita();
    guias = { x: null, y: null };
    if (!ev.altKey) {
      const s = encaixar({ x: g.gb.x + dx, y: g.gb.y + dy, w: g.gb.w, h: g.gb.h }, linhasDeEncaixe(boxes, g.ids, W, H), TOL_PX / scale);
      dx += s.dx; dy += s.dy;
      guias = { x: s.guiaX, y: s.guiaY };
      limita();
    }
    for (const i of g.ini) {
      const e = el(i.id), b = boxDe(i.id);
      e.x = Math.max(0, r1(i.x + dx));
      e.y = Math.max(0, r1(i.y + dy));
      b.x = i.box.x + (e.x - i.x);
      b.y = i.box.y + (e.y - i.y);
    }
    const principal = g.ini.find((i) => i.id === g.clique) || g.ini[0];
    const pe = el(principal.id);
    tip = { texto: `X ${fmt(pe.x)} · Y ${fmt(pe.y)}`, ...pontoPx(ev) };
    pintar();
  }

  function redimArrasto(ev, g) {
    const d = getDesign();
    let dx = (ev.clientX - g.sx) / scale, dy = (ev.clientY - g.sy) / scale;
    guias = { x: null, y: null };
    const tol = TOL_PX / scale;
    if (!ev.altKey) {
      // o lado que se move encaixa nas bordas, no centro e nos outros elementos
      const lin = linhasDeEncaixe(boxes, [g.id], d.widthMM, d.heightMM);
      const nb = caixaNova(g.bIni, g.alca, dx, dy);
      const ache = (v, lista) => lista.reduce((m, L) => (Math.abs(L - v) <= tol && (m === null || Math.abs(L - v) < Math.abs(m - v)) ? L : m), null);
      const cand = [];
      if (g.alca.includes('l')) cand.push(['x', nb.x + nb.w]);
      if (g.alca.includes('o')) cand.push(['x', nb.x]);
      if (g.alca.includes('n')) cand.push(['y', nb.y]);
      if (g.alca.includes('s')) cand.push(['y', nb.y + nb.h]);
      for (const [eixo, v] of cand) {
        const L = ache(v, eixo === 'x' ? lin.x : lin.y);
        if (L === null) continue;
        if (eixo === 'x') { dx += L - v; guias.x = L; } else { dy += L - v; guias.y = L; }
      }
    }
    const campos = redimensionar(g.eIni, g.bIni, g.alca, dx, dy);
    const e = el(g.id);
    Object.assign(e, JSON.parse(JSON.stringify(g.eIni)), campos);
    // desenho provisório: a camada é esticada até a caixa nova; o motor devolve o certo depois
    const nb = caixaPrevista(g.eIni, g.bIni, g.alca, dx, dy, campos);
    // na largura do texto só a moldura anda; as letras esperam a quebra de linha do motor
    const soMoldura = g.eIni.type === 'texto' && g.alca.length === 1;
    if (!soMoldura) Object.assign(boxDe(g.id), { x: nb.x, y: nb.y, w: nb.w, h: nb.h });
    tip = { texto: `${fmt(nb.w)} × ${fmt(nb.h)} mm`, ...pontoPx(ev) };
    pintar();
    const agora = performance.now();
    if (agora - g.t >= 120) { g.t = agora; aoMudar('redim', 0); }
  }

  function retanguloArrasto(ev, g) {
    const p = pontoMM(ev);
    rubber = { x: Math.min(g.x0, p.x), y: Math.min(g.y0, p.y), w: Math.abs(p.x - g.x0), h: Math.abs(p.y - g.y0) };
    const ids = noRetangulo(boxes, getDesign().elements, rubber);
    setSelecao([...new Set([...g.base, ...ids])]);
    pintar();
  }

  const fimGesto = (ev) => {
    const g = gesto;
    if (!g) return;
    gesto = null;
    if (stageEl().hasPointerCapture?.(ev.pointerId)) stageEl().releasePointerCapture(ev.pointerId);
    guias = { x: null, y: null };
    tip = null;
    rubber = null;
    if (g.tipo === 'mover') {
      if (g.moved) { soltou = true; aoMudar('mover', 0); }
      else if (sel.length > 1 && g.clique) setSelecao([g.clique]); // clique (sem arrastar) num de vários escolhe só ele
    } else if (g.tipo === 'redim') {
      if (g.moved) { soltou = true; aoMudar('fim', 0); }
      else congelados = new Set();
    } else if (!g.moved && !g.shift) {
      setSelecao([]); // clique no vazio limpa
    }
    // sem arrastar, nada ficou congelado; arrastado, quem libera é a próxima resposta do motor
    if (!g.moved) congelados = new Set();
    pintar();
  };
  stageEl().addEventListener('pointerup', fimGesto);
  stageEl().addEventListener('pointercancel', fimGesto);
  stageEl().addEventListener('lostpointercapture', (ev) => { if (gesto) fimGesto(ev); });
  stageEl().addEventListener('pointerleave', () => { if (hover) { hover = null; pintarSobreposicao(); } });

  stageEl().addEventListener('dblclick', (ev) => {
    if (ev.target.closest('#dz-edit')) return;
    const d = getDesign();
    const p = pontoMM(ev);
    const id = alvo(boxes, d.elements, p.x, p.y, 4 / scale);
    if (!id) return;
    const e = el(id);
    if (e.type === 'texto') { editarTexto(id); return; }
    if (!sel.includes(id)) setSelecao([id]);
    aoDuplo(e);
  });

  // Tab na área passa pelos elementos (o último sai da área).
  stageEl().addEventListener('keydown', (ev) => {
    if (ev.key !== 'Tab') return;
    const ids = getDesign().elements.map((e) => e.id);
    if (!ids.length) return;
    const i = sel.length ? ids.indexOf(sel[sel.length - 1]) : -1;
    const prox = ev.shiftKey ? i - 1 : i + 1;
    if (prox < 0 || prox >= ids.length) { if (sel.length) setSelecao([]); return; }
    ev.preventDefault();
    setSelecao([ids[prox]]);
  });

  // Desloca a seleção pelo teclado (setas). Travados não se movem; o conjunto fica com 1 mm dentro.
  function moverSelecao(dx, dy) {
    const ids = sel.filter((x) => !bloqueado(x));
    if (!ids.length) return false;
    const d = getDesign();
    const bs = ids.map((i) => boxDe(i)).filter(Boolean);
    const x0 = Math.min(...bs.map((b) => b.x)), x1 = Math.max(...bs.map((b) => b.x + b.w));
    const y0 = Math.min(...bs.map((b) => b.y)), y1 = Math.max(...bs.map((b) => b.y + b.h));
    const minX = Math.min(...ids.map((i) => el(i).x)), minY = Math.min(...ids.map((i) => el(i).y));
    let ax = clamp(dx, -minX, d.widthMM - 1 - x0), ay = clamp(dy, -minY, d.heightMM - 1 - y0);
    ax = Math.max(ax, 1 - x1); ay = Math.max(ay, 1 - y1);
    if (!ax && !ay) return false;
    for (const i of ids) {
      const e = el(i), b = boxDe(i);
      const nx = Math.max(0, r1(e.x + ax)), ny = Math.max(0, r1(e.y + ay));
      b.x += nx - e.x; b.y += ny - e.y;
      e.x = nx; e.y = ny;
    }
    pintar();
    return true;
  }

  // ---------- edição de texto em cima da etiqueta ----------
  function editarTexto(id, tudo = true) {
    const e = el(id), b = boxDe(id);
    if (!e || e.type !== 'texto') return;
    if (!sel.includes(id)) setSelecao([id]);
    const host = $('#dz-edit');
    const original = e.text ?? '';
    const ta = document.createElement('textarea');
    ta.className = 'dz-inline';
    ta.value = original;
    ta.setAttribute('aria-label', 'Texto da etiqueta');
    // letra parecida com a da impressora: condensada, na mesma altura
    const corpo = Math.max(11, e.fontMM * scale * 1.08);
    const fixa = e.blockMM > 0;
    const q = b ? quadro(e, b) : { x: e.x, y: e.y, w: 10, h: e.fontMM };
    ta.style.cssText = `left:${q.x * scale - 5}px;top:${q.y * scale - 5}px;font-size:${corpo}px;font-weight:${e.bold ? 700 : 400};` +
      `text-align:${{ L: 'left', C: 'center', R: 'right' }[e.align || 'L']};white-space:${fixa ? 'pre-wrap' : 'pre'}`;
    ta.rows = 1;
    // cresce com o que se digita; na largura fixa, quebra como na etiqueta
    const medir = () => {
      ta.style.width = '0px'; ta.style.height = '0px';
      ta.style.width = (fixa ? q.w * scale + 10 : Math.max(ta.scrollWidth + 6, 48)) + 'px';
      ta.style.height = ta.scrollHeight + 2 + 'px';
    };
    editando = id;
    hover = null;
    pintar();
    host.replaceChildren(ta);
    medir();
    ta.focus({ preventScroll: true });
    if (tudo) ta.select();
    let fim = false;
    const fechar = fecharTexto = (confirma) => {
      if (fim) return;
      fim = true;
      editando = null;
      fecharTexto = null;
      host.replaceChildren();
      if (!confirma) e.text = original;
      if (!String(e.text ?? '').trim()) {
        // texto vazio é apagado
        getDesign().elements = getDesign().elements.filter((x) => x.id !== id);
        setSelecao(sel.filter((x) => x !== id));
        aoMudar('apagar', 0);
        stage().focus({ preventScroll: true });
        return;
      }
      aoMudar('texto', 0);
      pintar();
    };
    ta.addEventListener('input', () => { e.text = ta.value; medir(); aoMudar('digitar', 180); });
    ta.addEventListener('keydown', (ev) => {
      ev.stopPropagation();
      if (ev.key === 'Escape') { ev.preventDefault(); fechar(false); stage().focus({ preventScroll: true }); }
      else if (ev.key === 'Enter' && (ev.ctrlKey || ev.metaKey)) { ev.preventDefault(); fechar(true); stage().focus({ preventScroll: true }); }
    });
    ta.addEventListener('blur', () => fechar(true));
  }

  // Zoom pelo teclado ou pelos botões
  function zoomPasso(f) { modo = 'num'; aplicarEscala(scale * f, null); }
  function zoomReal() { modo = 'num'; aplicarEscala(MM_PX, null); }
  function ajustar() { modo = 'ajustar'; layout(); }

  $('#dz-wrap').addEventListener('wheel', (ev) => {
    if (!(ev.ctrlKey || ev.metaKey)) return;
    ev.preventDefault();
    modo = 'num';
    aplicarEscala(scale * Math.exp(-ev.deltaY * 0.0015), { x: ev.clientX, y: ev.clientY });
  }, { passive: false });

  return {
    layout,
    aplicar,
    pintar,
    boxes: () => boxes,
    setBoxes(b) { boxes = b; },
    selecao: () => sel.slice(),
    setSelecao,
    limpar() { editando = null; fecharTexto = null; $('#dz-edit').replaceChildren(); gesto = null; congelados = new Set(); guias = { x: null, y: null }; tip = null; rubber = null; hover = null; sel = []; boxes = []; for (const img of camadas.values()) img.remove(); camadas.clear(); },
    moverSelecao,
    editarTexto,
    zoomPasso, zoomReal, ajustar,
    escala: () => scale,
    emGesto: () => !!gesto,
    fecharEdicao() { $('#dz-edit').replaceChildren(); },
  };
}
