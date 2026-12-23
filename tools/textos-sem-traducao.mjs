// Lista os textos em português do app que ainda não têm tradução em inglês ou espanhol.
// Lê frontend/index.html, frontend/src/*.js e as mensagens ok(...)/fail(...) dos arquivos Go.
// Uso: node tools/textos-sem-traducao.mjs
import { readFileSync, readdirSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';
import { casaDicionario } from '../frontend/src/i18n.js';

const raiz = join(dirname(fileURLToPath(import.meta.url)), '..');
const SINAL_PT = /[áàâãéêíóôõúç]|\b(de|do|da|dos|das|para|não|com|uma|um|você|seu|sua|ao|em|por|sem|que|imprim\w*|etiqueta\w*|impressora\w*|salv\w*|arquivo\w*|pasta\w*|rolo\w*|cópia\w*|erro|falhou|mandou|pediu)\b/i;

// Troca %s/%d/%v por lacunas {0}, {1}… (na ordem em que aparecem).
function comLacunas(s) {
  let i = 0;
  return s.replace(/%[sdvfqt]/g, () => `{${i++}}`);
}

function textosDeHtml(arq) {
  const html = readFileSync(arq, 'utf8').replace(/<(script|style)[\s\S]*?<\/\1>/gi, '');
  const out = [];
  for (const m of html.matchAll(/>([^<>{}]+)</g)) out.push(m[1]);
  for (const m of html.matchAll(/\s(?:placeholder|title|aria-label)="([^"]*)"/g)) out.push(m[1]);
  return out;
}

// Texto que está dentro de HTML num literal do JS: só o que fica entre as tags.
function pedacosDeTexto(s) {
  if (!s.includes('<')) return [s];
  return [...s.matchAll(/>([^<>]+)</g)].map((m) => m[1]);
}

function textosDeJs(arq) {
  const src = readFileSync(arq, 'utf8');
  const out = [];
  const literais = [...src.matchAll(/'((?:[^'\\\n]|\\.)*)'|"((?:[^"\\\n]|\\.)*)"/g)].map((m) => m[1] ?? m[2]);
  // template strings: ${...} vira lacuna numerada
  const modelos = [...src.matchAll(/`((?:[^`\\]|\\.)*)`/g)].map((m) => {
    let i = 0;
    return m[1].replace(/\$\{[^}]*\}/g, () => `{${i++}}`);
  });
  for (const bruto of [...literais, ...modelos]) out.push(...pedacosDeTexto(bruto));
  return out.map((s) => s.replace(/\\'/g, "'").replace(/\\"/g, '"'));
}

function textosDeGo(arq) {
  const src = readFileSync(arq, 'utf8');
  const out = [];
  for (const m of src.matchAll(/\b(?:ok|fail)\(\s*(?:fmt\.Sprintf\(\s*)?"((?:[^"\\\n]|\\.)*)"/g)) out.push(m[1].replace(/\\"/g, '"'));
  return out.map(comLacunas);
}

const fontes = [];
fontes.push([join(raiz, 'frontend/index.html'), textosDeHtml]);
for (const n of readdirSync(join(raiz, 'frontend/src'))) {
  if (n.endsWith('.js') && n !== 'i18n.js') fontes.push([join(raiz, 'frontend/src', n), textosDeJs]);
}
for (const n of ['app.go', 'features.go', 'sizes.go', 'backup.go', 'folders.go']) {
  fontes.push([join(raiz, n), textosDeGo]);
}

const vistos = new Map(); // texto → onde aparece
for (const [arq, extrai] of fontes) {
  for (const bruto of extrai(arq)) {
    const s = bruto.replace(/\s+/g, ' ').trim();
    if (!s || !/\p{L}/u.test(s) || !SINAL_PT.test(s) || /[=$<>]|\{\?\}|^[\w.-]+$/.test(s)) continue;
    if (!vistos.has(s)) vistos.set(s, relative(raiz, arq));
  }
}

const faltas = [];
for (const [s, onde] of vistos) {
  const en = !casaDicionario(s, 'en');
  const es = !casaDicionario(s, 'es');
  if (en || es) faltas.push({ s, onde, en, es });
}

for (const f of faltas) {
  console.log(`${f.en ? 'en' : '  '} ${f.es ? 'es' : '  '}  ${f.onde}  ${f.s}`);
}
console.log(`\n${faltas.length} de ${vistos.size} textos sem tradução completa (en/es).`);
