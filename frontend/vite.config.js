import { defineConfig } from 'vite';

// Regras de conteúdo da janela do app: só roda script que vem do próprio app.
// Mesmo que um texto de etiqueta, de arquivo importado ou de cópia escape sem querer
// para o HTML, o navegador não executa nada dele.
// Entra só no app compilado: no "wails dev" o Vite usa conexões que estas regras barrariam.
const CSP = [
  "default-src 'self'",
  "script-src 'self'",
  "style-src 'self' 'unsafe-inline'",
  "img-src 'self' data: blob:",
  "font-src 'self' data:",
  "worker-src 'self' blob:",
  "connect-src 'self'",
  "object-src 'none'",
  "base-uri 'none'",
  "form-action 'none'",
  "frame-src 'none'",
].join('; ');

export default defineConfig({
  plugins: [{
    name: 'oficinazpl-csp',
    apply: 'build',
    transformIndexHtml: () => [
      { tag: 'meta', attrs: { 'http-equiv': 'Content-Security-Policy', content: CSP }, injectTo: 'head-prepend' },
    ],
  }],
});
