// Atualização automática: aviso de versão nova, progresso do download e opções nas Configurações.
import * as App from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime/runtime';

export function initUpdate(h) {
  const { $, toast, t } = h;
  const bar = $('#update-bar');

  function show(info) {
    $('#cfg-upd-version').textContent = `${t('Versão instalada:')} ${info.current}`;
    $('#cfg-upd-on').checked = !info.off;
    if (!info.available) return false;
    $('#update-text').textContent = `${t('Versão nova disponível:')} ${info.version}`;
    $('#update-go').classList.toggle('hidden', !info.canInstall);
    $('#update-reason').textContent = info.canInstall ? '' : info.reason;
    bar.classList.remove('hidden');
    return true;
  }

  $('#update-later').onclick = () => bar.classList.add('hidden');
  $('#update-go').onclick = async (e) => {
    e.target.disabled = true;
    $('#update-later').disabled = true;
    $('#update-text').textContent = t('Baixando atualização…');
    const r = await App.InstallUpdate();
    if (r.ok) {
      $('#update-text').textContent = t('Instalando… o app vai fechar e abrir de novo sozinho.');
    } else {
      toast(r.message, 'error');
      e.target.disabled = false;
      $('#update-later').disabled = false;
      $('#update-text').textContent = t('A atualização não foi instalada.');
    }
  };
  EventsOn('atualizacao', (pct) => { $('#update-text').textContent = `${t('Baixando atualização…')} ${pct}%`; });

  $('#cfg-upd-on').onchange = (e) => App.SetUpdatesOff(!e.target.checked);
  $('#cfg-upd-check').onclick = async (e) => {
    e.target.disabled = true;
    $('#cfg-upd-status').textContent = t('Procurando…');
    const info = await App.CheckUpdate(true);
    e.target.disabled = false;
    if (info.error) $('#cfg-upd-status').textContent = info.error;
    else if (show(info)) $('#cfg-upd-status').textContent = `${t('Versão nova disponível:')} ${info.version}`;
    else $('#cfg-upd-status').textContent = t('Você já está na versão mais nova.');
  };

  // procura ao abrir, sem atrapalhar o começo
  setTimeout(async () => show(await App.CheckUpdate(false)), 3000);
}
