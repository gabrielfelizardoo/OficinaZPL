// PDF → impressora térmica: desenha as páginas com o pdf.js, encontra as etiquetas
// em cada página (ou usa uma grade) e manda os recortes para virar ZPL.
import * as pdfjs from 'pdfjs-dist';
import workerUrl from 'pdfjs-dist/build/pdf.worker.min.mjs?url';
import * as App from '../wailsjs/go/main/App';

pdfjs.GlobalWorkerOptions.workerSrc = workerUrl;

const PREVIEW_DPI = 100; // para mostrar e detectar
const OUTPUT_DPI = 300; // para gerar a etiqueta (depois reduzida a 203 dpi)
const MAX_PAGES = 200; // páginas por PDF; o resto não entra (o aviso mostra isso)

const SIZES = [
  ['100x150', 'Envio 100 x 150 mm (10 x 15)'],
  ['100x100', '100 x 100 mm'],
  ['100x50', '100 x 50 mm'],
  ['60x40', '60 x 40 mm'],
  ['custom', 'Personalizado…'],
];
const LAYOUTS = [
  ['auto', 'Encontrar as etiquetas automaticamente'],
  ['page', 'Página inteira = 1 etiqueta'],
  ['2v', '2 por folha (uma em cima da outra)'],
  ['2h', '2 por folha (lado a lado)'],
  ['4', '4 por folha (2 x 2)'],
];

const b64ToBytes = (b64) => {
  const bin = atob(b64);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
};

async function renderPage(page, dpi) {
  const viewport = page.getViewport({ scale: dpi / 72 });
  const canvas = document.createElement('canvas');
  canvas.width = Math.ceil(viewport.width);
  canvas.height = Math.ceil(viewport.height);
  const ctx = canvas.getContext('2d', { willReadFrequently: true });
  ctx.fillStyle = '#fff';
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  await page.render({ canvasContext: ctx, viewport }).promise;
  return canvas;
}

// Detecção: testa grades (1x1, 2x2, 2x3…) sobre a área com conteúdo e escolhe a que
// tem linhas de corte em faixas brancas e células no formato da etiqueta escolhida.
// ratio = altura ÷ largura da etiqueta. Devolve retângulos em frações da página (0..1).
export function detect(canvas, ratio = 1.5) {
  const { width: W, height: H } = canvas;
  const data = canvas.getContext('2d').getImageData(0, 0, W, H).data;
  const dark = new Uint8Array(W * H);
  for (let i = 0, p = 0; i < dark.length; i++, p += 4) {
    dark[i] = data[p] * 0.299 + data[p + 1] * 0.587 + data[p + 2] * 0.114 < 170 ? 1 : 0;
  }
  function bbox(x0, y0, x1, y1) {
    let minX = x1, minY = y1, maxX = -1, maxY = -1;
    for (let y = y0; y < y1; y++) for (let x = x0; x < x1; x++) {
      if (dark[y * W + x]) { if (x < minX) minX = x; if (x > maxX) maxX = x; if (y < minY) minY = y; if (y > maxY) maxY = y; }
    }
    return maxX < 0 ? null : [minX, minY, maxX + 1, maxY + 1];
  }
  const all = bbox(0, 0, W, H);
  if (!all) return [];
  const [bx0, by0, bx1, by1] = all;
  const bw = bx1 - bx0, bh = by1 - by0;
  // tinta em cada coluna/linha dentro da área com conteúdo
  const colInk = new Float32Array(bw), rowInk = new Float32Array(bh);
  for (let y = by0; y < by1; y++) for (let x = bx0; x < bx1; x++) {
    if (dark[y * W + x]) { colInk[x - bx0]++; rowInk[y - by0]++; }
  }
  // melhor linha de corte perto da posição ideal (a mais branca, numa faixa de ±12% da célula)
  function bestCut(ink, ideal, cell, len) {
    const win = Math.round(cell * 0.12);
    let best = ideal, bestV = Infinity;
    for (let i = Math.max(1, ideal - win); i <= Math.min(ink.length - 2, ideal + win); i++) {
      const v = ink[i] + ink[i - 1] + ink[i + 1];
      if (v < bestV) { bestV = v; best = i; }
    }
    return { pos: best, ink: bestV / 3 / len };
  }
  const grids = [[1, 1], [2, 1], [1, 2], [2, 2], [3, 1], [1, 3], [3, 2], [2, 3], [3, 3], [4, 2], [2, 4], [4, 3], [3, 4]];
  const candidates = [];
  for (const [rows, cols] of grids) {
    const cellAspect = (bh / rows) / (bw / cols);
    // etiqueta "deitada" na folha é aceita, mas com penalidade (evita cortar uma etiqueta ao meio)
    const err = Math.min(Math.abs(Math.log(cellAspect / ratio)), Math.abs(Math.log(cellAspect * ratio)) + 0.25);
    if (err > 0.25) continue;
    const xs = [0], ys = [0];
    let clean = true;
    for (let c = 1; c < cols; c++) {
      const cut = bestCut(colInk, Math.round((bw * c) / cols), bw / cols, bh);
      if (cut.ink > 0.004) clean = false;
      xs.push(cut.pos);
    }
    for (let r = 1; r < rows; r++) {
      const cut = bestCut(rowInk, Math.round((bh * r) / rows), bh / rows, bw);
      if (cut.ink > 0.004) clean = false;
      ys.push(cut.pos);
    }
    xs.push(bw); ys.push(bh);
    if (!clean) continue;
    candidates.push({ n: rows * cols, xs, ys, err });
  }
  // a grade com formato mais parecido com a etiqueta; em empate, a que tem mais etiquetas
  const minErr = Math.min(...candidates.map((c) => c.err));
  let chosen = candidates.filter((c) => c.err <= minErr + 0.05).sort((a, b) => b.n - a.n)[0];
  if (!chosen) chosen = { n: 1, xs: [0, bw], ys: [0, bh] };
  const out = [];
  const m = Math.round(W * 0.006);
  for (let r = 0; r + 1 < chosen.ys.length; r++) {
    for (let c = 0; c + 1 < chosen.xs.length; c++) {
      const b = bbox(bx0 + chosen.xs[c], by0 + chosen.ys[r], bx0 + chosen.xs[c + 1], by0 + chosen.ys[r + 1]);
      if (!b) continue; // célula vazia (folha incompleta)
      if ((b[2] - b[0]) * (b[3] - b[1]) < bw * bh * 0.01) continue;
      out.push([Math.max(0, b[0] - m) / W, Math.max(0, b[1] - m) / H, Math.min(W, b[2] + m) / W, Math.min(H, b[3] + m) / H]);
    }
  }
  return out.length ? out : [[bx0 / W, by0 / H, bx1 / W, by1 / H]];
}

function grid(layout) {
  const m = 0.02;
  switch (layout) {
    case 'page': return [[0, 0, 1, 1]];
    case '2v': return [[m, m, 1 - m, 0.5], [m, 0.5, 1 - m, 1 - m]];
    case '2h': return [[m, m, 0.5, 1 - m], [0.5, m, 1 - m, 1 - m]];
    case '4': return [[m, m, 0.5, 0.5], [0.5, m, 1 - m, 0.5], [m, 0.5, 0.5, 1 - m], [0.5, 0.5, 1 - m, 1 - m]];
  }
  return null;
}

export async function importPDF(path, h) {
  const { esc, toast, openModal, closeModal, showResult, t } = h;
  const name = path.split(/[\\/]/).pop();
  let doc;
  try {
    const b64 = await App.ReadPDF(path);
    doc = await pdfjs.getDocument({ data: b64ToBytes(b64), isEvalSupported: false }).promise;
  } catch (err) {
    toast(`${t('Não consegui abrir')} ${name}: ${err?.message || err}`, 'error');
    return false;
  }
  const pageCount = Math.min(doc.numPages, MAX_PAGES);

  // Esc, clique fora ou outro modal por cima: a espera termina com false e nada é criado.
  // O doc só é liberado quando nenhum trabalho está usando ele.
  let resolver;
  const resultado = new Promise((r) => { resolver = r; });
  let fechado = false, ocupado = false, liberado = false;
  const liberar = () => {
    if (liberado) return;
    liberado = true;
    try { doc.destroy(); } catch { /* já estava liberado */ }
  };
  const box = openModal(`
    <div class="modal-head"><h2>${t('Converter PDF para etiqueta térmica')}</h2>
      <p>${esc(name)} · ${doc.numPages} ${t(doc.numPages === 1 ? 'página. Confira os recortes (numerados) antes de converter.' : 'páginas. Confira os recortes (numerados) antes de converter.')}</p></div>
    <div class="modal-body">
      ${doc.numPages > MAX_PAGES ? `<p class="dup small">⚠ ${esc(t(`Este PDF tem ${doc.numPages} páginas; só as ${pageCount} primeiras entram. Divida o arquivo para converter o resto.`))}</p>` : ''}
      <div class="pdf-opts">
        <label>${t('Tamanho da etiqueta')}<select id="pdf-size">${SIZES.map(([v, s]) => `<option value="${v}">${esc(t(s))}</option>`).join('')}</select></label>
        <label id="pdf-custom-wrap" class="hidden">${t('Largura x altura (mm)')}
          <span class="row-inline"><input id="pdf-cw" type="number" value="100" min="20"> x <input id="pdf-ch" type="number" value="150" min="20"></span></label>
        <label>${t('Recorte')}<select id="pdf-layout">${LAYOUTS.map(([v, s]) => `<option value="${v}">${esc(t(s))}</option>`).join('')}</select></label>
        <label class="check-row"><input type="checkbox" id="pdf-rotate" checked> ${t('Girar para caber melhor')}</label>
        <label class="check-row"><input type="checkbox" id="pdf-dither"> ${t('Pontilhar fotos/logos (deixe desligado para códigos de barras)')}</label>
      </div>
      <div id="pdf-pages" class="pdf-pages"><div class="muted" id="pdf-progresso"></div></div>
    </div>
    <div class="modal-foot">
      <span id="pdf-count" class="muted small grow"></span>
      <button data-a="c">${t('Cancelar')}</button>
      <button data-a="ok" class="primary" disabled>${t('Converter')}</button>
    </div>`, '', () => {
    fechado = true;
    resolver(false);
    if (!ocupado) liberar();
  });
  const escreve = (sel, texto) => { const el = box.querySelector(sel); if (el) el.textContent = texto; };

  // desenha as páginas; para se a janela for fechada no meio
  ocupado = true;
  const pages = [];
  try {
    for (let i = 1; i <= pageCount && !fechado; i++) {
      escreve('#pdf-progresso', t(`desenhando página ${i} de ${pageCount}…`));
      const page = await doc.getPage(i);
      const canvas = await renderPage(page, PREVIEW_DPI);
      if (!fechado) pages.push({ page, canvas });
    }
  } catch (err) {
    if (!fechado) {
      toast(t('Erro ao converter:') + ' ' + (err?.message || err), 'error');
      closeModal();
    }
  } finally {
    ocupado = false;
  }
  if (fechado) { liberar(); return resultado; }
  box.querySelector('[data-a=ok]').disabled = false;

  const ratio = () => {
    const sz = box.querySelector('#pdf-size').value;
    if (sz === 'custom') return (parseFloat(box.querySelector('#pdf-ch').value) || 150) / (parseFloat(box.querySelector('#pdf-cw').value) || 100);
    const [w, hh] = sz.split('x').map(Number);
    return hh / w;
  };
  const regionsFor = (p) => {
    const g = grid(box.querySelector('#pdf-layout').value);
    if (g) return g;
    const r = ratio();
    if (p.ratio !== r) { p.auto = detect(p.canvas, r); p.ratio = r; }
    return p.auto;
  };

  function draw() {
    let n = 0;
    const host = box.querySelector('#pdf-pages');
    host.innerHTML = '';
    pages.forEach((p, i) => {
      const wrap = document.createElement('div');
      wrap.className = 'pdf-page';
      // imagem e retângulos ficam num quadro só deles: a % é da imagem, não da legenda
      const quadro = document.createElement('div');
      quadro.className = 'pdf-quadro';
      const img = document.createElement('img');
      img.src = p.canvas.toDataURL('image/png');
      img.alt = '';
      quadro.appendChild(img);
      regionsFor(p).forEach(([x0, y0, x1, y1]) => {
        n++;
        const r = document.createElement('div');
        r.className = 'pdf-region';
        Object.assign(r.style, { left: x0 * 100 + '%', top: y0 * 100 + '%', width: (x1 - x0) * 100 + '%', height: (y1 - y0) * 100 + '%' });
        r.textContent = n;
        quadro.appendChild(r);
      });
      wrap.appendChild(quadro);
      const cap = document.createElement('div');
      cap.className = 'muted small';
      cap.textContent = `${t('Página')} ${i + 1}`;
      wrap.appendChild(cap);
      host.appendChild(wrap);
    });
    box.querySelector('#pdf-count').textContent = `${n} ${t(n === 1 ? 'etiqueta será criada' : 'etiquetas serão criadas')}`;
  }
  draw();
  box.querySelector('#pdf-layout').onchange = draw;
  box.querySelector('#pdf-size').onchange = () => {
    box.querySelector('#pdf-custom-wrap').classList.toggle('hidden', box.querySelector('#pdf-size').value !== 'custom');
    draw();
  };
  box.querySelector('#pdf-cw').onchange = draw;
  box.querySelector('#pdf-ch').onchange = draw;
  box.querySelector('[data-a=c]').onclick = () => closeModal(); // o fechamento resolve com false
  box.querySelector('[data-a=ok]').onclick = async (ev) => {
    const btn = ev.target;
    btn.disabled = true;
    btn.textContent = t('Convertendo…');
    let w, hmm;
    const sz = box.querySelector('#pdf-size').value;
    if (sz === 'custom') { w = parseFloat(box.querySelector('#pdf-cw').value); hmm = parseFloat(box.querySelector('#pdf-ch').value); }
    else [w, hmm] = sz.split('x').map(Number);
    const images = [];
    ocupado = true;
    try {
      for (let k = 0; k < pages.length && !fechado; k++) {
        escreve('#pdf-count', t(`convertendo ${k + 1} de ${pages.length}…`));
        const p = pages[k];
        const regions = regionsFor(p);
        if (!regions.length) continue;
        const hi = await renderPage(p.page, OUTPUT_DPI);
        for (const [x0, y0, x1, y1] of regions) {
          const c = document.createElement('canvas');
          c.width = Math.max(1, Math.round((x1 - x0) * hi.width));
          c.height = Math.max(1, Math.round((y1 - y0) * hi.height));
          c.getContext('2d').drawImage(hi, x0 * hi.width, y0 * hi.height, c.width, c.height, 0, 0, c.width, c.height);
          images.push(c.toDataURL('image/png'));
        }
        hi.width = hi.height = 0; // libera memória
      }
      // a janela foi fechada no meio: nada é criado
      if (fechado) { liberar(); return; }
      const r = await App.AddImageLabels({
        name: name.replace(/\.pdf$/i, '') + ' (PDF)', images, widthMM: w, heightMM: hmm,
        dither: box.querySelector('#pdf-dither').checked, rotate: box.querySelector('#pdf-rotate').checked,
      });
      resolver(r.ok); // antes de fechar: o fechamento sem resposta resolveria com false
      showResult(r);
      closeModal();
      liberar();
    } catch (err) {
      if (!fechado) {
        toast(t('Erro ao converter:') + ' ' + (err?.message || err), 'error');
        btn.disabled = false;
        btn.textContent = t('Converter');
      }
    } finally {
      ocupado = false;
      if (fechado) liberar();
    }
  };
  return resultado;
}
