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
};

export function icon(name) {
  return `<svg class="ico" viewBox="0 0 16 16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">${P[name] || ''}</svg>`;
}
