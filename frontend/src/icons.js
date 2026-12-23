// Ícones desenhados (traço único, 16 px, cor do texto), no lugar de emojis e símbolos soltos,
// que mudam de cara entre Windows, Mac e Linux.
const P = {
  texto: '<path d="M3.5 3.5h9M8 3.5v9.5"/>',
  codigo: '<path d="M2.5 3.5v9M4.5 3.5v9M7 3.5v9M8.5 3.5v9M11 3.5v9M13.5 3.5v9"/>',
  qr: '<rect x="2.5" y="2.5" width="4" height="4" rx=".5"/><rect x="9.5" y="2.5" width="4" height="4" rx=".5"/><rect x="2.5" y="9.5" width="4" height="4" rx=".5"/><path d="M9.5 9.5h1.5v1.5M13.5 9.5v1.5M9.5 13.5h4M12 12v1.5"/>',
  linha: '<path d="M2.5 8h11"/>',
  caixa: '<rect x="2.5" y="3.5" width="11" height="9" rx="1"/>',
  imagem: '<rect x="2" y="3" width="12" height="10" rx="1.5"/><circle cx="6" cy="6.5" r="1.1"/><path d="M2.5 12l3.5-3.5 2.5 2.5 2-2 3 3"/>',
  planilha: '<rect x="2.5" y="2.5" width="11" height="11" rx="1"/><path d="M2.5 6h11M2.5 9.75h11M6.5 2.5v11"/>',
  editar: '<path d="M10.5 2.5l3 3-7.5 7.5H3v-3z"/><path d="M9 4l3 3"/>',
  excluir: '<path d="M3 4.5h10M6.5 4.5V3h3v1.5M4.5 4.5l.6 8.5h5.8l.6-8.5M7 7v3.5M9 7v3.5"/>',
  travado: '<rect x="3.5" y="7" width="9" height="6.5" rx="1"/><path d="M5.5 7V5a2.5 2.5 0 0 1 5 0v2"/>',
  atualizar: '<path d="M13 8a5 5 0 1 1-1.6-3.7"/><path d="M13 2.5v3h-3"/>',
  fechar: '<path d="M4 4l8 8M12 4l-8 8"/>',
  pasta: '<path d="M2 4.5a1 1 0 0 1 1-1h3l1.5 1.5H13a1 1 0 0 1 1 1V12a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1z"/>',
  'pasta-nova': '<path d="M2 4.5a1 1 0 0 1 1-1h3l1.5 1.5H13a1 1 0 0 1 1 1V12a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1z"/><path d="M8 7.5v3.5M6.25 9.25h3.5"/>',
  seta: '<path d="M6 4l4 4-4 4"/>',
  todas: '<rect x="2.5" y="2.5" width="4.5" height="4.5" rx="1"/><rect x="9" y="2.5" width="4.5" height="4.5" rx="1"/><rect x="2.5" y="9" width="4.5" height="4.5" rx="1"/><rect x="9" y="9" width="4.5" height="4.5" rx="1"/>',
  // alinhar: a barra é a referência, os retângulos são os elementos
  'al-left': '<path d="M2.5 2v12"/><rect x="4.5" y="4" width="8" height="3" rx=".5"/><rect x="4.5" y="9" width="5" height="3" rx=".5"/>',
  'al-hcenter': '<path d="M8 2v12"/><rect x="3" y="4" width="10" height="3" rx=".5"/><rect x="4.5" y="9" width="7" height="3" rx=".5"/>',
  'al-right': '<path d="M13.5 2v12"/><rect x="3.5" y="4" width="8" height="3" rx=".5"/><rect x="6.5" y="9" width="5" height="3" rx=".5"/>',
  'al-top': '<path d="M2 2.5h12"/><rect x="4" y="4.5" width="3" height="8" rx=".5"/><rect x="9" y="4.5" width="3" height="5" rx=".5"/>',
  'al-vcenter': '<path d="M2 8h12"/><rect x="4" y="3" width="3" height="10" rx=".5"/><rect x="9" y="4.5" width="3" height="7" rx=".5"/>',
  'al-bottom': '<path d="M2 13.5h12"/><rect x="4" y="3.5" width="3" height="8" rx=".5"/><rect x="9" y="6.5" width="3" height="5" rx=".5"/>',
  // alinhamento do texto dentro do bloco (linhas de texto)
  'tx-esq': '<path d="M2.5 4h11M2.5 7.5h7M2.5 11h9"/>',
  'tx-cen': '<path d="M2.5 4h11M4.5 7.5h7M3.5 11h9"/>',
  'tx-dir': '<path d="M2.5 4h11M6.5 7.5h7M4.5 11h9"/>',
  desfazer: '<path d="M6 4L2.5 7.5 6 11"/><path d="M3 7.5h7a3.5 3.5 0 0 1 0 7H8"/>',
  refazer: '<path d="M10 4l3.5 3.5L10 11"/><path d="M13 7.5H6a3.5 3.5 0 0 0 0 7h2"/>',
  frente: '<path d="M8 13V3M4.5 6.5L8 3l3.5 3.5"/>',
  tras: '<path d="M8 3v10M4.5 9.5L8 13l3.5-3.5"/>',
  duplicar: '<rect x="5.5" y="5.5" width="8" height="8" rx="1"/><path d="M10.5 3.5v-.5a1 1 0 0 0-1-1h-6a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h.5"/>',
  'dist-x': '<path d="M2.5 2v12M13.5 2v12"/><rect x="6.5" y="5" width="3" height="6" rx=".5"/>',
  'dist-y': '<path d="M2 2.5h12M2 13.5h12"/><rect x="5" y="6.5" width="6" height="3" rx=".5"/>',
};

export function icon(name) {
  return `<svg class="ico" viewBox="0 0 16 16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">${P[name] || ''}</svg>`;
}
