// Contas da área de desenho do Criador. Sem DOM: os testes ficam em tools/editor.test.mjs.
// Unidades: mm. "boxes" são as áreas reais dos elementos (vêm de RenderDesign), na ordem de desenho
// (o último fica por cima). Alças (box): n, s, l (leste), o (oeste) e os cantos nl, no, sl, so.

const MIN_MM = 1;
const r1 = (v) => Math.round(v * 10) / 10;
const clamp = (v, a, b) => Math.min(b, Math.max(a, v));
const cantos = ['nl', 'no', 'sl', 'so'];

// Rotação em graus, sempre 0, 90, 180 ou 270 (sentido horário, como no ZPL).
const rotacao = (el) => (((Math.round((parseInt(el.rotation) || 0) / 90) * 90) % 360) + 360) % 360;
const vertical = (el) => rotacao(el) === 90 || rotacao(el) === 270;

// Lado do próprio elemento (s = base do código, o = lado esquerdo do texto etc.) -> lado na caixa.
const LADO = {
  0: { s: 's', o: 'o', n: 'n', l: 'l' },
  90: { s: 'o', o: 'n', n: 'l', l: 's' },
  180: { s: 'n', o: 'l', n: 's', l: 'o' },
  270: { s: 'l', o: 's', n: 'o', l: 'n' },
};
// Qual lado do próprio elemento está nesta alça da caixa (ou null).
function ladoProprio(alca, el) {
  const tab = LADO[rotacao(el)];
  return Object.keys(tab).find((p) => tab[p] === alca) || null;
}
const ehDoisD = (el) => el.type === 'codigo' && (el.symbology === 'datamatrix' || el.symbology === 'pdf417');

// Id do elemento sob o ponto (x, y), ou null. Caixa só conta perto da borda; linha tem folga dos dois lados;
// travado não conta. Entre vários, o de menor área; empate, o de cima.
export function alvo(boxes, elementos, x, y, folgaMM) {
  const porId = new Map(elementos.map((e) => [e.id, e]));
  let achado = null, area = Infinity;
  for (const b of boxes) {
    const el = porId.get(b.id);
    if (!el || el.locked) continue;
    let dentro;
    if (el.type === 'caixa') {
      const m = Math.max(el.thickness || 0.3, folgaMM);
      const dBorda = Math.min(x - b.x, b.x + b.w - x, y - b.y, b.y + b.h - y);
      dentro = x >= b.x - m && x <= b.x + b.w + m && y >= b.y - m && y <= b.y + b.h + m && dBorda <= m;
    } else if (el.type === 'linha') {
      dentro = x >= b.x - folgaMM && x <= b.x + b.w + folgaMM && y >= b.y - folgaMM && y <= b.y + b.h + folgaMM;
    } else {
      dentro = x >= b.x && x <= b.x + b.w && y >= b.y && y <= b.y + b.h;
    }
    if (!dentro) continue;
    const a = b.w * b.h;
    if (a <= area) { achado = b.id; area = a; }
  }
  return achado;
}

// Ids dentro do retângulo de seleção. Moldura e imagem só entram inteiras; o resto basta tocar.
export function noRetangulo(boxes, elementos, ret) {
  const porId = new Map(elementos.map((e) => [e.id, e]));
  const x0 = Math.min(ret.x, ret.x + ret.w), x1 = Math.max(ret.x, ret.x + ret.w);
  const y0 = Math.min(ret.y, ret.y + ret.h), y1 = Math.max(ret.y, ret.y + ret.h);
  const ids = [];
  for (const b of boxes) {
    const el = porId.get(b.id);
    if (!el || el.locked) continue;
    const inteira = el.type === 'caixa' || el.type === 'imagem';
    const ok = inteira
      ? b.x >= x0 && b.x + b.w <= x1 && b.y >= y0 && b.y + b.h <= y1
      : b.x <= x1 && b.x + b.w >= x0 && b.y <= y1 && b.y + b.h >= y0;
    if (ok) ids.push(b.id);
  }
  return ids;
}

// Ímã: testa início, meio e fim do retângulo em cada eixo contra as linhas e fica com a menor distância.
// linhas = {x: [...], y: [...]} em mm; tol em mm. Devolve o quanto mover e a guia (ou null).
export function encaixar(ret, linhas, tol) {
  const acha = (inicio, tamanho, lista) => {
    let melhor = null;
    for (const c of [inicio, inicio + tamanho / 2, inicio + tamanho]) {
      for (const L of lista) {
        const d = L - c;
        if (Math.abs(d) <= tol && (melhor === null || Math.abs(d) < Math.abs(melhor.d))) melhor = { d, L };
      }
    }
    return melhor;
  };
  const mx = acha(ret.x, ret.w, linhas.x || []), my = acha(ret.y, ret.h, linhas.y || []);
  return {
    dx: mx ? mx.d : 0,
    dy: my ? my.d : 0,
    guiaX: mx ? mx.L : null,
    guiaY: my ? my.L : null,
  };
}

// Linhas do ímã: bordas e centro da etiqueta, mais início, meio e fim de cada elemento que não está em foraIds.
export function linhasDeEncaixe(boxes, foraIds, largura, altura) {
  const fora = new Set(foraIds);
  const xs = [0, largura / 2, largura], ys = [0, altura / 2, altura];
  for (const b of boxes) {
    if (fora.has(b.id)) continue;
    xs.push(b.x, b.x + b.w / 2, b.x + b.w);
    ys.push(b.y, b.y + b.h / 2, b.y + b.h);
  }
  const unicos = (lista) => [...new Set(lista.map((v) => Math.round(v * 100) / 100))];
  return { x: unicos(xs), y: unicos(ys) };
}

// Alças que o elemento tem agora (nomes de lado da caixa).
export function alcas(el) {
  const rot = rotacao(el);
  switch (el.type) {
    case 'caixa':
    case 'imagem':
      return ['n', 's', 'l', 'o', ...cantos];
    case 'linha':
      return vertical(el) ? ['n', 's'] : ['l', 'o'];
    case 'texto':
      return [...cantos, LADO[rot].o, LADO[rot].l];
    case 'codigo':
      if (ehDoisD(el)) return cantos;
      return [LADO[rot].s, LADO[rot].o, LADO[rot].l];
    case 'qr':
      return cantos;
    default:
      return [];
  }
}

// Novo retângulo da caixa ao arrastar uma alça. O lado oposto (ou canto) fica parado; mínimo 1 mm.
function retangulo(box, alca, dx, dy) {
  const { x, y, w, h } = box;
  let nx = x, ny = y, nw = w, nh = h;
  if (alca.includes('l')) nw = Math.max(MIN_MM, w + dx);
  if (alca.includes('o')) { nw = Math.max(MIN_MM, w - dx); nx = x + w - nw; }
  if (alca.includes('s')) nh = Math.max(MIN_MM, h + dy);
  if (alca.includes('n')) { nh = Math.max(MIN_MM, h - dy); ny = y + h - nh; }
  return { nx, ny, nw, nh };
}

// Retângulo da caixa depois de arrastar uma alça (antes de ajustar o tipo). Usado no desenho provisório.
export function caixaNova(box, alca, dx, dy) {
  const r = retangulo(box, alca, dx, dy);
  return { x: r.nx, y: r.ny, w: r.nw, h: r.nh };
}

// Redimensiona um elemento pela alça. Devolve só os campos que mudam.
// Os campos seguem a caixa: o que a caixa cresce, o elemento cresce; a posição anda com o lado fixo.
export function redimensionar(el, box, alca, dx, dy) {
  if (!alcas(el).includes(alca)) return {};
  const { x, y, w, h } = box;
  const canto = alca.length === 2;
  const { nx, ny, nw, nh } = retangulo(box, alca, dx, dy);
  const out = {};
  // escala de um canto: vale o eixo que mais mudou, para puxar em qualquer direção responder
  const escala = () => (Math.abs(nw / w - 1) >= Math.abs(nh / h - 1) ? nw / w : nh / h);
  const ancora = (sw, sh) => ({
    x: alca.includes('o') ? x + w - w * sw : x,
    y: alca.includes('n') ? y + h - h * sh : y,
  });
  let px = nx, py = ny;

  if (el.type === 'caixa') {
    out.w = el.w + (nw - w);
    out.h = el.h + (nh - h);
  } else if (el.type === 'imagem') {
    if (canto) {
      const s = escala();
      const a = ancora(s, s);
      px = a.x; py = a.y;
      out.w = el.w + (w * s - w);
      out.h = el.h + (h * s - h);
    } else {
      out.w = el.w + (nw - w);
      out.h = el.h + (nh - h);
    }
  } else if (el.type === 'linha') {
    const vert = vertical(el);
    out.w = el.w + (vert ? nh - h : nw - w);
  } else if (el.type === 'texto') {
    if (canto) {
      // a letra segue a altura; o bloco fixo segue na mesma proporção
      const k = Math.max(0.5 / el.fontMM, escala());
      const a = ancora(k, k);
      px = a.x; py = a.y;
      out.fontMM = Math.max(0.5, r1(el.fontMM * k));
      if (el.blockMM > 0) out.blockMM = Math.max(MIN_MM, r1(el.blockMM * (out.fontMM / el.fontMM)));
    } else {
      // lados: mudam a largura do bloco e tiram a quebra automática fixa (lines 0)
      const horiz = rotacao(el) === 0 || rotacao(el) === 180;
      out.blockMM = Math.max(MIN_MM, r1(horiz ? nw : nh));
      out.lines = 0;
    }
  } else if (el.type === 'codigo') {
    if (ehDoisD(el)) {
      const s = escala();
      const a = ancora(s, s);
      px = a.x; py = a.y;
      out.module = clamp(Math.round(el.module * s), 1, 10);
    } else {
      const lado = ladoProprio(alca, el);
      const horiz = rotacao(el) === 0 || rotacao(el) === 180;
      if (lado === 's') {
        // base das barras: muda a altura do código
        out.heightMM = Math.max(2, r1(el.heightMM + (horiz ? nh - h : nw - w)));
      } else {
        // lados ao longo das barras: muda a largura das barras em passos inteiros
        const novo = horiz ? nw : nh, velho = horiz ? w : h;
        out.module = clamp(Math.round((el.module * novo) / velho), 1, 10);
      }
    }
  } else if (el.type === 'qr') {
    const s = escala();
    const a = ancora(s, s);
    px = a.x; py = a.y;
    out.qrSize = clamp(Math.round(el.qrSize * s), 1, 10);
  }

  // posição: a caixa andou; o elemento anda junto
  const ddx = px - x, ddy = py - y;
  if (Math.abs(ddx) > 1e-9) out.x = r1(el.x + ddx);
  if (Math.abs(ddy) > 1e-9) out.y = r1(el.y + ddy);
  // arredonda o que é mm; mantém só o que mudou
  for (const k of Object.keys(out)) {
    if (['module', 'qrSize', 'lines'].includes(k)) continue;
    out[k] = r1(out[k]);
  }
  for (const k of Object.keys(out)) if (out[k] === el[k]) delete out[k];
  return out;
}

// Moldura do elemento para contornos e alças. No texto de largura fixa é o bloco inteiro (blockMM),
// não só as letras: é ele que a pessoa está puxando.
export function quadro(el, box) {
  if (el.type !== 'texto' || !(el.blockMM > 0)) return { x: box.x, y: box.y, w: box.w, h: box.h };
  return vertical(el) ? { x: box.x, y: el.y, w: box.w, h: el.blockMM } : { x: el.x, y: box.y, w: el.blockMM, h: box.h };
}

// Como o elemento deve ficar com os campos novos, até o motor devolver o desenho certo.
// Módulo, letra e QR andam em degraus: a caixa segue o degrau, não o ponteiro.
export function caixaPrevista(el, box, alca, dx, dy, campos) {
  const r = caixaNova(box, alca, dx, dy);
  let k = null;
  if (el.type === 'texto' && alca.length === 2) k = (campos.fontMM ?? el.fontMM) / el.fontMM;
  else if (el.type === 'qr') k = (campos.qrSize ?? el.qrSize) / el.qrSize;
  else if (ehDoisD(el)) k = (campos.module ?? el.module) / el.module;
  else if (el.type === 'imagem' && alca.length === 2) k = (campos.w ?? el.w) / el.w;
  if (k !== null) return ancorada(box, alca, k, k);
  if (el.type === 'codigo') {
    const m = (campos.module ?? el.module) / el.module;
    if (ladoProprio(alca, el) !== 's') return vertical(el) ? ancorada(box, alca, 1, m) : ancorada(box, alca, m, 1);
  }
  return r;
}
function ancorada(box, alca, kw, kh) {
  const w = box.w * kw, h = box.h * kh;
  return { x: alca.includes('o') ? box.x + box.w - w : box.x, y: alca.includes('n') ? box.y + box.h - h : box.y, w, h };
}

// Alinha um texto na etiqueta sem mexer no lugar onde ele está (sem pulo na tela).
export function alinharTexto(el, box, modo, larguraMM) {
  if (el.type !== 'texto') return {};
  if (el.blockMM > 0) return { align: modo };
  const esq = box.x, dir = box.x + box.w;
  if (modo === 'L') return { align: 'L' };
  if (modo === 'C') {
    const cx = esq + box.w / 2;
    // folga de 0,5 mm nas bordas, mas nunca menor que o próprio texto (senão ele quebraria)
    const meia = Math.max(Math.min(cx - 0.5, larguraMM - 0.5 - cx), Math.min(cx, box.w / 2 + 0.4));
    return { x: Math.max(0, r1(cx - meia)), blockMM: r1(meia * 2), align: 'C', lines: 0 };
  }
  // R: o bloco vai de 0,5 mm até a borda direita atual do texto
  const x = Math.max(0, Math.min(0.5, r1(esq - 0.4)));
  return { x, blockMM: r1(Math.max(MIN_MM, dir - x)), align: 'R', lines: 0 };
}

// Centraliza na etiqueta. Texto não girado vira um bloco de 0,5 mm até a largura - 0,5 mm, centro.
export function centralizar(el, box, larguraMM) {
  if (el.type === 'texto' && rotacao(el) === 0) {
    // largura que a pessoa escolheu: fica, e o bloco vai para o meio
    if (el.blockMM > 0 && el.blockMM < larguraMM - 1) return { x: r1((larguraMM - el.blockMM) / 2), align: 'C' };
    return { x: 0.5, blockMM: r1(larguraMM - 1), align: 'C', lines: 0 };
  }
  // só o X muda: a caixa vai para o centro da etiqueta e o elemento anda junto
  return { x: r1(el.x + (larguraMM - box.w) / 2 - box.x) };
}

// Distribui 3 ou mais itens com espaços iguais entre eles. itens = [{id, x, y, w, h}].
// Devolve [{id, dx, dy}] na mesma ordem. Os dois extremos ficam parados.
export function distribuir(itens, eixo) {
  const zero = itens.map((i) => ({ id: i.id, dx: 0, dy: 0 }));
  if (itens.length < 3) return zero;
  const ini = (i) => (eixo === 'x' ? i.x : i.y);
  const tam = (i) => (eixo === 'x' ? i.w : i.h);
  const ordem = itens.map((i, n) => ({ i, n })).sort((a, b) => ini(a.i) - ini(b.i) || a.n - b.n);
  const primeiro = ordem[0].i, ultimo = ordem[ordem.length - 1].i;
  const somaMeio = ordem.slice(0, -1).reduce((s, o) => s + tam(o.i), 0);
  const folga = (ini(ultimo) - ini(primeiro) - somaMeio) / (ordem.length - 1);
  let cursor = ini(primeiro);
  for (const o of ordem) {
    const novo = cursor;
    const d = novo - ini(o.i);
    if (eixo === 'x') zero[o.n].dx = d; else zero[o.n].dy = d;
    cursor = novo + tam(o.i) + folga;
  }
  return zero;
}
