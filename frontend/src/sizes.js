// Tamanhos e calibração: os rolos do usuário e o ajuste de cada impressora com cada rolo.
import * as App from '../wailsjs/go/main/App';

const mm = (v) => (Math.round((v || 0) * 100) / 100).toString().replace('.', ',');

// Texto do ajuste, igual nos dois lugares (aba e painel lateral).
export function calibText(c, t) {
  const up = c?.upMM || 0, right = c?.rightMM || 0;
  const side = right === 0 ? t('sem ajuste') : `${mm(Math.abs(right))} mm ${right > 0 ? t('para a direita') : t('para a esquerda')}`;
  const height = up === 0 ? t('sem ajuste') : `${mm(Math.abs(up))} mm ${up > 0 ? t('para cima') : t('para baixo')}`;
  return { side, height, zero: up === 0 && right === 0 };
}

export function sizeLabel(l) {
  const dims = `${mm(l.widthMM)} x ${mm(l.heightMM)} mm`;
  return l.columns > 1 ? `${dims} · ${l.columns} colunas` : `${dims} · 1 coluna`;
}

export function initSizes(h) {
  const { $, esc, showResult, confirmDialog, printerName, t } = h;
  let s = null;          // preferências
  let printers = [];
  let sel = null;        // ID do rolo aberto ('' = rolo novo ainda não salvo)
  let draft = null;      // valores do formulário
  let printer = '';      // impressora escolhida na tabela

  const changed = () => window.dispatchEvent(new Event('oficina:rolos'));
  const newDraft = () => ({ id: '', name: '', widthMM: 50, heightMM: 30, columns: 1, colGapMM: 0, rowGapMM: 2 });

  let showSeq = 0;
  async function show(id) {
    const seq = ++showSeq;
    const fresh = await App.GetSettings();
    const list = (await App.Printers()).filter((p) => p);
    if (seq !== showSeq) return; // outra abertura mais nova já está desenhando
    s = fresh;
    printers = list;
    if (!printer || !printers.includes(printer)) printer = printerName() || printers[0] || '';
    const sizes = s.sizes || [];
    if (id !== undefined && sizes.some((l) => l.id === id)) sel = id;
    if (sel === null || (sel !== '' && !sizes.some((l) => l.id === sel))) sel = sizes[0]?.id ?? '';
    draft = sel === '' ? (draft && draft.id === '' ? draft : newDraft()) : { ...sizes.find((l) => l.id === sel) };
    render();
  }

  function render() {
    const sizes = s.sizes || [];
    const items = sel === '' ? [...sizes, { ...draft, name: draft.name || t('Rolo novo') }] : sizes;
    $('#sz-list').innerHTML = items.map((l) => {
      const c = Math.max(1, l.columns || 1);
      const k = 30 / Math.max(l.widthMM * c, l.heightMM * 1.4, 1);
      const box = `<i style="width:${Math.max(4, l.widthMM * k)}px;height:${Math.max(4, l.heightMM * k)}px"></i>`;
      return `<button class="sz-item" role="option" data-id="${esc(l.id)}" aria-selected="${l.id === sel}">
        <span class="sz-ico">${box.repeat(c)}</span>
        <span><span class="n" translate="no">${esc(l.name)}</span><span class="d">${esc(sizeLabel(l))}</span></span></button>`;
    }).join('') || `<p class="muted small">${t('Nenhum rolo cadastrado.')}</p>`;
    $('#sz-title').textContent = sel === '' ? t('Rolo novo') : draft.name;
    $('#sz-name').value = draft.name;
    $('#sz-w').value = draft.widthMM;
    $('#sz-h').value = draft.heightMM;
    $('#sz-c').value = draft.columns;
    $('#sz-cg').value = draft.colGapMM;
    $('#sz-rg').value = draft.rowGapMM;
    $('#sz-err').textContent = '';
    $('#sz-del').classList.toggle('hidden', sel === '');
    $('#sz-cg').disabled = draft.columns <= 1;
    drawRoll();
    $('#sz-cal').classList.toggle('hidden', sel === '');
    if (sel !== '') renderCal();
  }

  // Desenho do rolo com as medidas digitadas: duas linhas de etiquetas sobre o papel de fundo.
  function drawRoll() {
    const c = Math.max(1, Math.min(4, parseInt(draft.columns) || 1));
    const w = Math.max(1, +draft.widthMM || 1), hh = Math.max(1, +draft.heightMM || 1);
    const cg = c > 1 ? Math.max(0, +draft.colGapMM || 0) : 0, rg = Math.max(0, +draft.rowGapMM || 0);
    const margin = 2;
    const linerW = c * w + (c - 1) * cg + 2 * margin;
    const totalH = hh + rg + hh * 0.55;
    const k = Math.min(360 / linerW, 150 / totalH);
    const ox = 20, oy = 24;
    let out = `<rect x="${ox}" y="${oy}" width="${linerW * k}" height="${totalH * k}" fill="#e9e9e4" rx="2"/>`;
    for (let row = 0; row < 2; row++) {
      for (let i = 0; i < c; i++) {
        const x = ox + (margin + i * (w + cg)) * k;
        const y = oy + row * (hh + rg) * k;
        const height = row === 0 ? hh * k : (totalH - hh - rg) * k;
        out += `<rect x="${x}" y="${y}" width="${w * k}" height="${height}" rx="${Math.min(6, (w * k) / 8)}" fill="#fff"/>`;
      }
    }
    const lx = ox + margin * k, ty = oy - 8;
    out += `<line x1="${lx}" y1="${ty}" x2="${lx + w * k}" y2="${ty}" stroke="currentColor"/><text x="${lx + (w * k) / 2}" y="${ty - 4}" text-anchor="middle">${mm(w)} mm</text>`;
    const rx = ox + linerW * k + 8;
    out += `<line x1="${rx}" y1="${oy}" x2="${rx}" y2="${oy + hh * k}" stroke="currentColor"/><text x="${rx + 5}" y="${oy + (hh * k) / 2 + 4}">${mm(hh)} mm</text>`;
    if (rg > 0) out += `<text x="${rx + 5}" y="${oy + (hh + rg / 2) * k + 4}">↕ ${mm(rg)} mm</text>`;
    if (c > 1 && cg > 0) out += `<text x="${ox + (margin + w + cg / 2) * k}" y="${oy + totalH * k + 14}" text-anchor="middle">↔ ${mm(cg)} mm</text>`;
    const vbW = rx + 80, vbH = totalH * k + oy + 22;
    $('#sz-roll').innerHTML = `<svg width="${vbW}" height="${vbH}" viewBox="0 0 ${vbW} ${vbH}" style="color:var(--accent-ink)">${out}</svg>`;
  }

  const cal = (p) => (s.calibration || {})[`${p}|${sel}`] || { upMM: 0, rightMM: 0 };

  function renderCal() {
    const langName = { zpl: 'ZPL', tspl: 'TSPL', epl: 'EPL', pdf: 'PDF' };
    $('#sz-cal-rows').innerHTML = printers.map((p) => {
      const c = calibText(cal(p), t);
      const lang = langName[(s.languages || {})[p]?.lang || 'zpl'] || 'ZPL';
      return `<tr data-p="${esc(p)}" aria-selected="${p === printer}" tabindex="0">
        <td translate="no">${esc(p)} <span class="pill">${lang}</span></td>
        <td class="${(cal(p).rightMM || 0) === 0 ? 'zero' : ''}">${esc(c.side)}</td>
        <td class="${(cal(p).upMM || 0) === 0 ? 'zero' : ''}">${esc(c.height)}</td></tr>`;
    }).join('') || `<tr><td colspan="3" class="zero">${t('Nenhuma impressora encontrada')}</td></tr>`;
    const c = calibText(cal(printer), t);
    $('#sz-right-label').textContent = `${t('Lado')}: ${c.side}`;
    $('#sz-up-label').textContent = `${t('Altura')}: ${c.height}`;
    $('#sz-zero').disabled = c.zero;
    ['#sz-test', '#sz-measure'].forEach((id) => { $(id).disabled = !printer; });
    const want = sel;
    App.SizeTestPreview(sel, 640)
      .then((src) => { if (want === sel) $('#sz-prev-img').innerHTML = `<img src="${src}" alt="${esc(t('Etiqueta de teste'))}">`; })
      .catch(() => { $('#sz-prev-img').textContent = '—'; });
  }

  function readForm() {
    draft = {
      ...draft,
      name: $('#sz-name').value,
      widthMM: parseFloat($('#sz-w').value) || 0,
      heightMM: parseFloat($('#sz-h').value) || 0,
      columns: parseInt($('#sz-c').value) || 1,
      colGapMM: parseFloat($('#sz-cg').value) || 0,
      rowGapMM: parseFloat($('#sz-rg').value) || 0,
    };
    $('#sz-cg').disabled = draft.columns <= 1;
  }

  ['#sz-name', '#sz-w', '#sz-h', '#sz-c', '#sz-cg', '#sz-rg'].forEach((id) => {
    $(id).addEventListener('input', () => { readForm(); drawRoll(); });
  });

  $('#sz-list').addEventListener('click', (e) => {
    const b = e.target.closest('[data-id]');
    if (!b) return;
    sel = b.dataset.id;
    if (sel !== '') draft = { ...(s.sizes || []).find((l) => l.id === sel) };
    render();
  });
  $('#sz-new').onclick = () => { sel = ''; draft = newDraft(); render(); $('#sz-name').focus(); };
  $('#sz-save').onclick = async () => {
    readForm();
    const r = await App.SaveSize(draft);
    if (!r.ok) { $('#sz-err').textContent = r.message; return; }
    showResult(r);
    await show(r.id || sel);
    changed();
  };
  $('#sz-del').onclick = async () => {
    if (!(await confirmDialog(t('Apagar rolo'), `${t('Apagar o rolo')} “${draft.name}”? ${t('As calibrações dele também são apagadas. As etiquetas da biblioteca não mudam.')}`, t('Apagar'), true))) return;
    showResult(await App.DeleteSize(sel));
    sel = null;
    await show();
    changed();
  };

  $('#sz-cal-rows').addEventListener('click', (e) => {
    const row = e.target.closest('[data-p]');
    if (!row) return;
    printer = row.dataset.p;
    renderCal();
  });
  $('#sz-cal-rows').addEventListener('keydown', (e) => {
    if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); e.target.closest('[data-p]')?.click(); }
  });

  async function setCal(c) {
    const r = await App.SetCalibration(printer, sel, c);
    if (!r.ok) { showResult(r); return; }
    s = await App.GetSettings();
    renderCal();
    changed();
  }
  document.querySelectorAll('[data-cal]').forEach((b) => {
    b.onclick = () => {
      const c = { ...cal(printer) };
      const key = b.dataset.cal === 'up' ? 'upMM' : 'rightMM';
      c[key] = Math.max(-15, Math.min(15, Math.round(((c[key] || 0) + parseFloat(b.dataset.delta)) * 10) / 10));
      setCal(c);
    };
  });
  $('#sz-zero').onclick = () => setCal({ upMM: 0, rightMM: 0 });
  $('#sz-test').onclick = async () => { await h.settingsSaved(); showResult(await App.PrintSizeTest(printer, sel)); };
  $('#sz-measure').onclick = async () => { await h.settingsSaved(); showResult(await App.MeasureRoll(printer, sel)); };

  return { show };
}
