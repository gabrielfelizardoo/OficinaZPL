// Novidades: depois de uma atualização, a primeira abertura mostra o que mudou.
// O app decide se abre (WhatsNew, em news.go); os textos ficam aqui, dentro do app,
// para funcionar sem internet. Cada texto novo precisa da tradução em i18n.js.
//
// A cada versão, acrescente uma entrada NO TOPO da lista (e troque a parte "O que mudou" de
// .github/release-notes.md, que é o texto da página da versão). Escreva como o app fala:
// frases curtas, dizendo o que a pessoa ganha e onde encontrar.
import * as App from '../wailsjs/go/main/App';

const NEWS = [
  {
    version: '0.2.14',
    items: [
      {
        title: 'Numeração do arquivo em TSPL, EPL e pelo driver',
        text: 'Quando o arquivo pede para o número avançar a cada etiqueta, agora sai 001, 002, 003 também em impressoras TSPL, EPL, pelo driver e no PDF. Antes, todas saíam com o primeiro número. Em impressoras ZPL nada muda.',
      },
      {
        title: 'Numeração: o que observar',
        text: 'Se o arquivo não pede para manter os zeros à esquerda, sai 1, 2, 3 em vez de 001, como na Zebra. Se a contagem for passar de zero, ou se forem números demais para um envio só, o app avisa antes e não imprime nada.',
      },
    ],
  },
  {
    version: '0.2.13',
    items: [
      {
        title: 'Criador de etiquetas novo',
        text: 'Agora você edita direto na etiqueta: dois cliques mudam o texto, os cantos mudam o tamanho e o desenho encaixa nos outros elementos. Tem zoom, copiar e colar, travar e mover vários juntos. A etiqueta que você estava montando volta sozinha quando o app abre.',
        action: { label: 'Abrir o Criador', tab: 'criador' },
      },
      {
        title: 'Nome comprido e código que o leitor lê',
        text: 'No Criador, a opção “Diminuir a letra até caber” ajusta nomes de tamanhos diferentes, e o texto centralizado continua no centro. O app também avisa quando algo cobre o código de barras ou falta espaço em branco em volta dele.',
      },
      {
        title: 'Etiquetas salvas saem completas',
        text: 'Ao salvar uma etiqueta de um arquivo na Biblioteca, vão junto o tamanho das letras, a imagem e o modelo que ela usa. Antes, algumas saíam diferentes ou em branco.',
      },
      {
        title: 'Impressoras TSPL, EPL e pelo driver',
        text: 'As cópias pedidas no arquivo agora saem, e mais códigos de barras são desenhados. Se o app não souber desenhar algum, ele avisa em vez de imprimir sem o código.',
      },
      {
        title: 'Planilha: o que mudou',
        text: 'Linhas escondidas ou filtradas não são mais impressas. Uma quantidade como “dez” ou “2,5” para a impressão e mostra a linha. O app também avisa em quais linhas o texto não cabe na etiqueta.',
      },
      {
        title: 'Pasta monitorada mais cuidadosa',
        text: 'O app espera o arquivo terminar de ser gravado. Se um .zip tiver uma etiqueta com defeito, nada dele é impresso: o arquivo vai para a subpasta com-erro, com o motivo.',
      },
      {
        title: 'Impressão pelo celular',
        text: 'A página do celular aparece em português, inglês ou espanhol e ganhou os botões Sair e Atualizar. Com VPN ligada, o QR code aponta para a rede certa.',
      },
    ],
  },
  {
    version: '0.2.12',
    items: [
      {
        title: 'Servidor na rede com PIN sempre',
        text: 'O app cria sozinho o PIN do servidor na rede, e não dá mais para ligar sem ele. O PIN fica escondido até você pedir para ver, e dá para criar outro a qualquer hora.',
        action: { label: 'Ver nas Configurações', tab: 'config', focus: '#cfg-srv-pin-show' },
      },
      {
        title: 'A impressora fica como você deixou',
        text: 'Etiquetas que chegam pelo celular, por sites ou pela pasta monitorada imprimem normalmente, mas não mudam mais as configurações da impressora. Quando o próprio arquivo pede várias cópias (^PQ), o app conta essas cópias.',
      },
      {
        title: 'Pedidos de sites, um de cada vez',
        text: 'Se mais de um site pedir para imprimir, os pedidos esperam a vez em vez de um fechar o outro. O endereço aparece inteiro, com aviso quando a conexão não é segura (http).',
      },
      {
        title: 'Cópias de segurança mais cuidadosas',
        text: 'Voltar uma cópia traz as etiquetas e as preferências de impressão, sem mexer no servidor na rede, nos sites autorizados nem na pasta monitorada. O PIN do servidor não vai nas cópias.',
      },
      {
        title: 'Numeração sem repetir',
        text: 'Imprimir a mesma etiqueta numerada no computador e no celular ao mesmo tempo não repete números.',
      },
      {
        title: 'Arquivos estranhos não travam o app',
        text: 'Etiquetas, planilhas, imagens e arquivos .zip muito grandes ou com defeito agora mostram um aviso em vez de travar o OficinaZPL.',
      },
    ],
  },
  {
    version: '0.2.11',
    items: [
      {
        title: 'Novidades a cada atualização',
        text: 'Depois de cada atualização, o OficinaZPL mostra o que mudou nesta janela. Para ver de novo, vá em Configurações → Atualizações → Ver novidades.',
      },
    ],
  },
  {
    version: '0.2.10',
    items: [
      {
        title: 'Modo Browser Print',
        text: 'Sites feitos para o Zebra Browser Print, como o painel de vendedores do Mercado Livre, passam a imprimir pelo OficinaZPL, em qualquer impressora, com o rolo e o ajuste de posição do app.',
        action: { label: 'Ligar nas Configurações', tab: 'config', focus: '#cfg-bp-on' },
      },
      {
        title: 'Preferências que não somem',
        text: 'Mudar a impressora, o separador ou a velocidade não desfaz mais o que você mudou em outras telas, como um site autorizado ou a pasta monitorada.',
      },
    ],
  },
];

function parts(v) {
  const p = String(v || '').replace(/^v/, '').split(/[+-]/)[0].split('.');
  return [0, 1, 2].map((i) => parseInt(p[i], 10) || 0);
}
// newer diz se a versão a é mais nova que b (igual a update.Newer no Go).
function newer(a, b) {
  const pa = parts(a), pb = parts(b);
  for (let i = 0; i < 3; i++) if (pa[i] !== pb[i]) return pa[i] > pb[i];
  return false;
}

// entries escolhe as versões da lista: mais novas que since ("" = todas) e não mais novas
// que a instalada (numa versão de teste, "dev", aparecem todas).
export function entries(since, current) {
  return NEWS.filter((n) => (!since || newer(n.version, since)) && (current === 'dev' || !newer(n.version, current)));
}

export function initNews(h) {
  const { $, esc, t, openModal, closeModal, switchTab } = h;

  function open(list, current, afterUpdate) {
    if (!list.length) return;
    const sub = afterUpdate ? `<p>${esc(t('O app foi atualizado para a versão'))} ${esc(current)}.</p>` : '';
    const body = list.map((n) => `<section class="news-ver"><h3><span>${esc(t('Versão'))}</span> ${esc(n.version)}</h3>`
      + n.items.map((it, i) => `<div class="news-item"><b>${esc(t(it.title))}</b><p>${esc(t(it.text))}</p>`
        + (it.action ? `<button class="ghost" data-v="${esc(n.version)}" data-i="${i}">${esc(t(it.action.label))}</button>` : '')
        + '</div>').join('')
      + '</section>').join('');
    const box = openModal(`
      <div class="modal-head"><h2>${esc(t('Novidades do OficinaZPL'))}</h2>${sub}</div>
      <div class="modal-body news-body">${body}</div>
      <div class="modal-foot"><span class="small muted news-hint">${esc(t('Para ver de novo: Configurações → Atualizações.'))}</span><button data-a="ok" class="primary">${esc(t('Entendi'))}</button></div>`, 'news-modal');
    box.addEventListener('click', (e) => {
      if (e.target.closest('[data-a="ok"]')) { closeModal(); return; }
      const b = e.target.closest('[data-v]');
      if (!b) return;
      const action = NEWS.find((n) => n.version === b.dataset.v)?.items[+b.dataset.i]?.action;
      if (!action) return;
      closeModal();
      switchTab(action.tab);
      const el = action.focus && $(action.focus);
      if (el) {
        el.closest('.card-box')?.scrollIntoView({ block: 'center', behavior: 'smooth' });
        el.focus({ preventScroll: true });
      }
    });
  }

  // Ver novidades (Configurações → Atualizações): todas as da lista.
  $('#cfg-news').onclick = async () => {
    const current = await App.AppVersion();
    open(entries('', current), current, false);
  };

  return {
    // showIfNew abre as novidades uma vez depois de atualizar. Não interrompe outra janela
    // aberta: nesse caso fica para a próxima abertura do app.
    async showIfNew() {
      if (!$('#modal').classList.contains('hidden')) return;
      const info = await App.WhatsNew();
      if (!info.show || !$('#modal').classList.contains('hidden')) return;
      open(entries(info.since, info.current), info.current, true);
    },
  };
}
