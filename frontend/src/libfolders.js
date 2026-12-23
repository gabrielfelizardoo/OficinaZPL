// Pastas da biblioteca: árvore à esquerda, com subpastas, e arrastar etiquetas para dentro.
// Caminhos usam "/" entre as partes ("Produtos/Motos"). '*' = todas as etiquetas, '' = sem pasta.
import * as App from '../wailsjs/go/main/App';
import { icon } from './icons.js';

const inside = (path, folder) => path === folder || path.startsWith(folder + '/');
const lastPart = (p) => p.slice(p.lastIndexOf('/') + 1);
const parentOf = (p) => (p.includes('/') ? p.slice(0, p.lastIndexOf('/')) : '');
const CLOSED_KEY = 'oficina.pastas.fechadas';

export function initFolders(h) {
  const { $, esc, t, showResult, confirmDialog, openModal, closeModal, onChange } = h;
  let folders = [];
  let items = [];
  let current = '*';
  const closed = new Set(JSON.parse(localStorage.getItem(CLOSED_KEY) || '[]'));
  const saveClosed = () => localStorage.setItem(CLOSED_KEY, JSON.stringify([...closed]));

  async function load(list) {
    items = list;
    folders = await App.LibraryFolders();
    if (current !== '*' && current !== '' && !folders.includes(current)) current = '*';
    render();
  }

  const count = (path) => items.filter((it) => (path === '*' ? true : path === '' ? !it.folder : inside(it.folder || '', path))).length;

  function render() {
    const kids = (parent) => folders.filter((f) => parentOf(f) === parent);
    const row = (path, label, ico, depth, hasKids) => {
      const sel = path === current;
      const caret = hasKids
        ? `<span class="lf-caret${closed.has(path) ? '' : ' open'}" data-toggle="${esc(path)}" role="button" aria-label="${esc(closed.has(path) ? t('Abrir pasta') : t('Fechar pasta'))}">${icon('seta')}</span>`
        : '<span class="lf-caret-sp"></span>';
      const tools = sel && path !== '*' && path !== ''
        ? `<span class="lf-tools">
            <button class="ghost" data-f="sub" title="${esc(t('Nova subpasta'))}" aria-label="${esc(t('Nova subpasta'))}">${icon('pasta-nova')}</button>
            <button class="ghost" data-f="ren" title="${esc(t('Renomear pasta'))}" aria-label="${esc(t('Renomear pasta'))}">${icon('editar')}</button>
            <button class="ghost danger" data-f="del" title="${esc(t('Apagar pasta'))}" aria-label="${esc(t('Apagar pasta'))}">${icon('excluir')}</button>
          </span>` : '';
      return `<div class="lf-row${sel ? ' on' : ''}" data-path="${esc(path)}" role="treeitem" aria-selected="${sel}" tabindex="0" style="--d:${depth}">
        ${caret}<span class="lf-ico">${icon(ico)}</span><span class="lf-name" translate="no">${esc(label)}</span><span class="lf-n">${count(path)}</span>${tools}</div>`;
    };
    const tree = (parent, depth) => kids(parent).map((f) => {
      const sub = kids(f).length > 0;
      return row(f, lastPart(f), 'pasta', depth, sub) + (sub && !closed.has(f) ? tree(f, depth + 1) : '');
    }).join('');
    $('#lf-tree').innerHTML = row('*', t('Todas as etiquetas'), 'todas', 0, false)
      + (folders.length ? row('', t('Sem pasta'), 'pasta', 0, false) : '')
      + tree('', 0);
  }

  // Janela com um campo de nome (criar/renomear pasta). Fica aberta enquanto houver erro.
  function askName(title, text, value, okLabel, save) {
    const box = openModal(`
      <div class="modal-head"><h2>${esc(title)}</h2>${text ? `<p>${esc(text)}</p>` : ''}</div>
      <div class="modal-body form"><label>${esc(t('Nome da pasta'))}<input id="lf-name" maxlength="60"></label>
        <p id="lf-err" class="field-err" role="alert"></p></div>
      <div class="modal-foot"><button data-a="c">${esc(t('Cancelar'))}</button><button data-a="ok" class="primary">${esc(okLabel)}</button></div>`, 'small');
    const input = box.querySelector('#lf-name');
    input.value = value || '';
    setTimeout(() => { input.focus(); input.select(); }, 30);
    const ok = async () => {
      const res = await save(input.value);
      if (!res.ok) { box.querySelector('#lf-err').textContent = res.message; return; }
      closeModal();
      current = res.id;
      await onChange();
    };
    box.querySelector('[data-a=c]').onclick = closeModal;
    box.querySelector('[data-a=ok]').onclick = ok;
    input.addEventListener('keydown', (e) => { if (e.key === 'Enter') ok(); });
  }

  function create(parent) {
    const where = parent ? `${t('Dentro de')} “${parent.replaceAll('/', ' › ')}”.` : '';
    askName(parent ? t('Nova subpasta') : t('Nova pasta'), where, '', t('Criar'), (name) => {
      if (parent) { closed.delete(parent); saveClosed(); }
      return App.CreateFolder(parent, name);
    });
  }

  function rename(path) {
    askName(t('Renomear pasta'), '', lastPart(path), t('Renomear'), (name) => App.RenameFolder(path, name));
  }

  async function remove(path) {
    const n = count(path);
    const dest = parentOf(path) ? `“${lastPart(parentOf(path))}”` : t('“Sem pasta”');
    const text = n
      ? `${t('Apagar a pasta')} “${lastPart(path)}”? ${t('As etiquetas dela não são apagadas: vão para')} ${dest}.`
      : `${t('Apagar a pasta')} “${lastPart(path)}”?`;
    if (!(await confirmDialog(t('Apagar pasta'), text, t('Apagar pasta'), true))) return;
    showResult(await App.DeleteFolder(path));
    current = parentOf(path) || '*';
    await onChange();
  }

  $('#lf-tree').addEventListener('click', (e) => {
    const tog = e.target.closest('[data-toggle]');
    if (tog) {
      const p = tog.dataset.toggle;
      if (closed.has(p)) closed.delete(p); else closed.add(p);
      saveClosed();
      render();
      return;
    }
    const tool = e.target.closest('[data-f]');
    if (tool) {
      if (tool.dataset.f === 'sub') create(current);
      if (tool.dataset.f === 'ren') rename(current);
      if (tool.dataset.f === 'del') remove(current);
      return;
    }
    const row = e.target.closest('.lf-row');
    if (!row) return;
    current = row.dataset.path;
    render();
    h.onSelect();
  });
  $('#lf-tree').addEventListener('keydown', (e) => {
    if ((e.key === 'Enter' || e.key === ' ') && e.target.classList.contains('lf-row')) { e.preventDefault(); e.target.click(); }
  });
  $('#lf-new').onclick = () => create(current !== '*' ? current : '');

  // Arrastar um cartão até uma pasta (com o mouse, sem o arrastar do navegador,
  // que o app reserva para soltar arquivos).
  let drag = null;
  document.addEventListener('mousedown', (e) => {
    const card = e.target.closest('#lib-grid .lib-card');
    if (!card || e.button !== 0 || e.target.closest('button, input, textarea, select')) return;
    e.preventDefault(); // não deixa o sistema começar a arrastar a imagem da etiqueta
    drag = { id: card.dataset.id, x: e.clientX, y: e.clientY, ghost: null, over: null };
  });
  // Cancela o arraste sem mover nada (botão solto fora da janela, Esc, janela perdeu o foco).
  const cancelDrag = () => {
    if (!drag) return;
    drag.ghost?.remove();
    drag.over?.classList.remove('drop');
    document.body.classList.remove('lf-dragging');
    drag = null;
  };
  window.addEventListener('blur', cancelDrag);
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape') cancelDrag(); });
  document.addEventListener('mousemove', (e) => {
    if (!drag) return;
    if (e.buttons === 0) { cancelDrag(); return; } // soltou o botão fora da janela
    if (!drag.ghost) {
      if (Math.abs(e.clientX - drag.x) + Math.abs(e.clientY - drag.y) < 8) return;
      const it = items.find((i) => i.id === drag.id);
      drag.ghost = document.createElement('div');
      drag.ghost.className = 'lf-ghost';
      drag.ghost.innerHTML = `${icon('pasta')} <span translate="no">${esc(it ? it.name : '')}</span>`;
      document.body.appendChild(drag.ghost);
      document.body.classList.add('lf-dragging');
    }
    drag.ghost.style.left = e.clientX + 12 + 'px';
    drag.ghost.style.top = e.clientY + 10 + 'px';
    const row = document.elementFromPoint(e.clientX, e.clientY)?.closest('.lf-row');
    const target = row && row.dataset.path !== '*' ? row : null;
    if (drag.over !== target) {
      drag.over?.classList.remove('drop');
      target?.classList.add('drop');
      drag.over = target;
    }
  });
  document.addEventListener('mouseup', async () => {
    if (!drag) return;
    const d = drag;
    drag = null;
    if (!d.ghost) return;
    d.ghost.remove();
    document.body.classList.remove('lf-dragging');
    d.over?.classList.remove('drop');
    if (!d.over) return;
    const dest = d.over.dataset.path;
    const it = items.find((i) => i.id === d.id);
    if (!it || (it.folder || '') === dest) return;
    const r = await App.MoveItems([d.id], dest);
    if (!r.ok) { showResult(r); return; }
    h.toast(`“${it.name}” ${t('foi para')} ${dest ? '“' + lastPart(dest) + '”' : t('“Sem pasta”')}.`, 'ok');
    await onChange();
  });

  return {
    load,
    // A etiqueta aparece na pasta aberta e nas pastas de cima dela.
    matches: (it) => current === '*' || (current === '' ? !it.folder : inside(it.folder || '', current)),
    current: () => current,
    // Opções do campo "Pasta" da janela de editar.
    options: (selected) => [`<option value="">${esc(t('Sem pasta'))}</option>`,
      ...folders.map((f) => `<option value="${esc(f)}" translate="no"${f === selected ? ' selected' : ''}>${esc(f.replaceAll('/', ' › '))}</option>`)].join(''),
  };
}
