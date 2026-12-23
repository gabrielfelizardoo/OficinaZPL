// Cópias de segurança: situação, segunda pasta (nuvem/pen drive) e restaurar em dois modos.
import * as App from '../wailsjs/go/main/App';

const AVISO = 'oficina.aviso-depois-de-recarregar';

const REASONS = {
  diaria: 'Cópia do dia',
  alteracao: 'Depois de uma mudança',
  manual: 'Feita por você',
  'antes-de-importar': 'Antes de importar',
  'antes-de-restaurar': 'Antes de restaurar',
  'antes-de-apagar-pasta': 'Antes de apagar uma pasta',
  antiga: 'Cópia antiga (só etiquetas)',
};

const pad = (n) => String(n).padStart(2, '0');

// "Hoje, 18:12" · "Ontem, 09:03" · "02/12, 18:00" · "30/11/2025, 18:00"
export function when(iso, t) {
  const d = new Date(iso);
  if (isNaN(d) || d.getFullYear() < 2000) return '—';
  const day = (x) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const diff = Math.round((day(new Date()) - day(d)) / 86400000);
  const hm = `${pad(d.getHours())}:${pad(d.getMinutes())}`;
  if (diff === 0) return `${t('Hoje')}, ${hm}`;
  if (diff === 1) return `${t('Ontem')}, ${hm}`;
  const dm = `${pad(d.getDate())}/${pad(d.getMonth() + 1)}`;
  return `${d.getFullYear() === new Date().getFullYear() ? dm : `${dm}/${d.getFullYear()}`}, ${hm}`;
}

export function bytes(n) {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${Math.round(n / 1024)} KB`;
  const mb = n / 1024 / 1024;
  return `${(mb < 10 ? Math.round(mb * 10) / 10 : Math.round(mb)).toString().replace('.', ',')} MB`;
}

export function initBackups(h) {
  const { $, esc, t, toast, showResult, openModal, closeModal, confirmDialog } = h;

  // Aviso guardado antes de recarregar a tela (depois de "voltar tudo").
  const pending = sessionStorage.getItem(AVISO);
  if (pending) { sessionStorage.removeItem(AVISO); setTimeout(() => toast(pending, 'ok'), 300); }

  async function refresh() {
    const s = await App.GetBackupStatus();
    const parts = s.count
      ? [`${s.count} ${s.count === 1 ? t('cópia') : t('cópias')}`, `${t('última')}: ${when(s.last, t).replace(/^./, (c) => c.toLowerCase())}`, `${bytes(s.totalBytes)} ${t('de')} ${bytes(s.limitBytes)}`]
      : [t('Nenhuma cópia ainda. A primeira é feita alguns minutos depois da primeira mudança.')];
    $('#cfg-bkp-info').textContent = parts.join(' · ');
    $('#cfg-bkp-trim').textContent = s.trimmed
      ? `${t('As cópias passaram do limite de espaço; as mais antigas foram apagadas')} (${s.trimmed}).` : '';

    const extra = $('#cfg-bkp-extra');
    if (!s.extraDir) {
      extra.className = 'bk-extra';
      extra.innerHTML = `<span class="bk-dot off" aria-hidden="true"></span><span>${esc(t('Nenhuma pasta escolhida. Hoje as cópias ficam só neste computador.'))}</span>`;
    } else if (s.extraError) {
      extra.className = 'bk-extra err';
      extra.innerHTML = `<span class="bk-dot" aria-hidden="true"></span><span><b class="bk-path" translate="no" title="${esc(s.extraDir)}">${esc(s.extraDir)}</b>${esc(t('Não consegui copiar para lá:'))} ${esc(s.extraError)}. ${esc(t('Tento de novo na próxima cópia.'))}</span>`;
    } else {
      extra.className = 'bk-extra ok';
      const last = s.extraOK && new Date(s.extraOK).getFullYear() > 2000 ? `${t('Última cópia lá')}: ${when(s.extraOK, t)}.` : t('A próxima cópia vai para lá também.');
      extra.innerHTML = `<span class="bk-dot" aria-hidden="true"></span><span><b class="bk-path" translate="no" title="${esc(s.extraDir)}">${esc(s.extraDir)}</b>${esc(last)}</span>`;
    }
    $('#cfg-bkp-extra-pick').textContent = s.extraDir ? t('Trocar pasta…') : t('Escolher pasta…');
    $('#cfg-bkp-extra-clear').classList.toggle('hidden', !s.extraDir);
    return s;
  }

  $('#cfg-bkp-now').onclick = async (e) => {
    e.target.disabled = true;
    showResult(await App.BackupNow());
    e.target.disabled = false;
    refresh();
  };
  $('#cfg-bkp-open').onclick = async () => showResult(await App.OpenBackupFolder());
  $('#cfg-bkp-extra-pick').onclick = async () => { showResult(await App.ChooseBackupExtraDir()); refresh(); };
  $('#cfg-bkp-extra-clear').onclick = async () => {
    if (!(await confirmDialog(t('Parar de copiar para a segunda pasta?'), t('As cópias voltam a ficar só neste computador. As que já estão na segunda pasta não são apagadas.'), t('Parar de copiar')))) return;
    showResult(await App.ClearBackupExtraDir());
    refresh();
  };
  $('#cfg-bkp-restore').onclick = () => openRestore();

  // ---------- restaurar ----------
  async function openRestore(extraEntry) {
    const list = await App.ListBackups();
    if (extraEntry) list.unshift({ ...extraEntry, outside: true });
    // Começa marcada a cópia mais nova deste computador; as da segunda pasta (nuvem, pen drive)
    // só se a pessoa escolher, ou se ela mesma abriu um arquivo.
    let sel = (extraEntry ? list[0] : list.find((e) => !e.extra)) || list[0] || null;
    let mode = 'merge';

    const row = (e, i) => {
      const tags = [];
      if (e.outside) tags.push(t('arquivo escolhido'));
      if (e.extra) tags.push(t('segunda pasta'));
      return `<label class="bk-row" data-i="${i}">
        <input type="radio" name="bk-pick" value="${i}"${e === sel ? ' checked' : ''}>
        <span class="bk-when">${esc(when(e.when, t))}</span>
        <span class="bk-why">${esc(t(REASONS[e.reason] || e.reason))}${tags.map((x) => ` <span class="badge" translate="no">${esc(x)}</span>`).join('')}</span>
        <span class="bk-n">${e.labels} ${e.labels === 1 ? t('etiqueta') : t('etiquetas')}</span>
        <span class="bk-size">${bytes(e.size)}</span>
      </label>`;
    };

    const box = openModal(`
      <div class="modal-head"><h2>${esc(t('Restaurar uma cópia'))}</h2>
        <p>${esc(t('Escolha o momento e como voltar. Antes de mudar qualquer coisa, o app guarda o estado atual numa cópia, então dá para desfazer.'))}</p></div>
      <div class="modal-body bk-body">
        <div class="bk-list" role="radiogroup" aria-label="${esc(t('Cópias'))}">
          ${list.map(row).join('') || `<p class="muted small">${esc(t('Nenhuma cópia neste computador ainda.'))}</p>`}
        </div>
        <button class="ghost bk-other" data-a="other">${esc(t('Usar uma cópia de outro lugar (pen drive, nuvem, outro computador)…'))}</button>
        <fieldset class="bk-modes"${sel ? '' : ' disabled'}>
          <legend class="bk-legend">${esc(t('Como restaurar'))}</legend>
          <label class="bk-mode"><input type="radio" name="bk-mode" value="merge" checked>
            <span><b>${esc(t('Trazer só o que falta'))}</b>
            <span class="hint">${esc(t('Acrescenta as etiquetas e pastas dessa cópia que não estão na biblioteca. Nada é apagado nem alterado.'))}</span></span></label>
          <label class="bk-mode"><input type="radio" name="bk-mode" value="replace">
            <span><b>${esc(t('Voltar tudo para aquele momento'))}</b>
            <span class="hint">${esc(t('A biblioteca fica exatamente como estava. Etiquetas criadas depois somem e as editadas voltam ao que eram.'))}</span></span></label>
          <label class="check-row bk-prefs"><input type="checkbox" id="bk-prefs" checked> <span>${esc(t('Também voltar as preferências de impressão (rolos, calibração, velocidade, densidade)'))}
            <span class="hint">${esc(t('Servidor, sites autorizados, pasta monitorada, impressoras de rede e atualizações continuam como estão.'))}</span></span></label>
        </fieldset>
      </div>
      <div class="modal-foot"><button data-a="c">${esc(t('Cancelar'))}</button><button data-a="ok" class="primary"${sel ? '' : ' disabled'}>${esc(t('Trazer o que falta'))}</button></div>`, 'bk-modal');

    const okBtn = box.querySelector('[data-a=ok]');
    const sync = () => {
      const noPrefs = sel && !sel.hasSettings;
      const prefs = box.querySelector('#bk-prefs');
      prefs.disabled = mode !== 'replace' || noPrefs;
      prefs.closest('.bk-prefs').title = noPrefs ? t('Esta cópia não tem preferências (é de uma versão antiga do app ou é uma exportação).') : '';
      if (noPrefs) prefs.checked = false;
      okBtn.textContent = mode === 'replace' ? t('Voltar tudo…') : t('Trazer o que falta');
      okBtn.className = mode === 'replace' ? 'danger-fill' : 'primary';
      box.querySelectorAll('.bk-row').forEach((r) => r.classList.toggle('on', list[+r.dataset.i] === sel));
    };
    box.querySelector('.bk-list').addEventListener('change', (e) => { sel = list[+e.target.value]; sync(); });
    box.querySelectorAll('[name=bk-mode]').forEach((r) => { r.onchange = () => { mode = r.value; sync(); }; });
    box.querySelector('[data-a=c]').onclick = closeModal;
    box.querySelector('[data-a=other]').onclick = async () => {
      try {
        const e = await App.PickBackupFile();
        if (e && e.path) openRestore(e);
      } catch (err) { toast(String(err), 'error'); }
    };
    okBtn.onclick = async () => {
      if (!sel) return;
      const withPrefs = box.querySelector('#bk-prefs').checked;
      const picked = sel;
      if (mode === 'replace') {
        const what = withPrefs ? t('A biblioteca e as preferências voltam') : t('A biblioteca volta');
        const ok = await confirmDialog(t('Voltar tudo?'),
          `${what} ${t('para')} ${when(picked.when, t)} (${picked.labels} ${picked.labels === 1 ? t('etiqueta') : t('etiquetas')}). ${t('O estado atual fica guardado numa cópia “Antes de restaurar”.')}`,
          t('Voltar tudo'), true);
        if (!ok) return;
      }
      okBtn.disabled = true;
      const r = await App.RestoreBackup(picked.path, mode, mode === 'replace' && withPrefs);
      if (!r.ok) { okBtn.disabled = false; showResult(r); return; }
      closeModal();
      if (mode === 'replace') {
        // A tela inteira depende das preferências (rolos, impressoras, idioma): recarrega.
        sessionStorage.setItem(AVISO, r.message);
        location.reload();
        return;
      }
      showResult(r);
      await h.loadLibrary?.();
      refresh();
    };
    sync();
  }

  return { refresh };
}
