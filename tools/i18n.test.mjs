// Testes do motor de tradução (node --test tools/). Sem dependência: o DOM é um objeto falso.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { traduzirTexto, traduzirArvore, casaDicionario } from '../frontend/src/i18n.js';

// Objetos mínimos que imitam os nós do DOM usados pelo motor.
function el(tag, attrs = {}, filhos = []) {
  const e = {
    nodeType: 1, nodeName: tag.toUpperCase(), attributes: { ...attrs }, childNodes: [], parentNode: null,
    getAttribute(n) { return n in this.attributes ? this.attributes[n] : null; },
    setAttribute(n, v) { this.attributes[n] = v; },
  };
  for (const f of filhos) { f.parentNode = e; e.childNodes.push(f); }
  return e;
}
const txt = (v) => ({ nodeType: 3, nodeName: '#text', nodeValue: v, parentNode: null });

test('pt-BR devolve o texto igual', () => {
  assert.equal(traduzirTexto('Imprimir de planilha', 'pt-BR'), 'Imprimir de planilha');
});

test('frase exata é traduzida', () => {
  assert.equal(traduzirTexto('Imprimir de planilha', 'en'), 'Print from spreadsheet');
  assert.equal(traduzirTexto('Imprimir de planilha', 'es'), 'Imprimir desde planilla');
  assert.equal(casaDicionario('Imprimir de planilha', 'en'), true);
});

test('modelo com lacuna casa a frase inteira e mantém o número', () => {
  assert.equal(traduzirTexto('Imprimir 301 etiquetas', 'en'), 'Print 301 labels');
  assert.equal(traduzirTexto('Imprimir 301 etiquetas', 'es'), 'Imprimir 301 etiquetas');
});

test('frase sem tradução completa fica inteira em português', () => {
  const frase = 'Shift+clique marca vários para alinhar';
  assert.equal(traduzirTexto(frase, 'en'), frase);
  assert.equal(traduzirTexto(frase, 'es'), frase);
});

test('trecho só troca se não sobrar palavra portuguesa', () => {
  assert.equal(traduzirTexto('Não entrou: 2 não tem etiquetas ZPL', 'en'), 'Not added: 2 has no ZPL labels');
  // "etiquetas" sobra em português: a frase toda fica em português
  const sobra = 'Não entrou: 2 etiquetas sobrando xyz';
  assert.equal(traduzirTexto(sobra, 'en'), sobra);
});

test('palavras curtas soltas nunca são trocadas', () => {
  const frase = 'Teste de em para';
  assert.equal(traduzirTexto(frase, 'en'), frase);
});

test('Caixa com translate="no" não muda; filho com translate="yes" volta a traduzir', () => {
  const raiz = el('div', {}, [
    el('span', { translate: 'no' }, [txt('Imprimir de planilha')]),
    el('p', { translate: 'no' }, [el('b', { translate: 'yes' }, [txt('Imprimir de planilha')])]),
  ]);
  traduzirArvore(raiz, 'en');
  assert.equal(raiz.childNodes[0].childNodes[0].nodeValue, 'Imprimir de planilha');
  assert.equal(raiz.childNodes[1].childNodes[0].childNodes[0].nodeValue, 'Print from spreadsheet');
});

test('nome de etiqueta em translate="no" não é traduzido, mesmo com palavras do dicionário', () => {
  const nome = 'Caixa Linha vermelha Envio';
  const raiz = el('div', {}, [el('strong', { translate: 'no' }, [txt(nome)])]);
  traduzirArvore(raiz, 'en');
  assert.equal(raiz.childNodes[0].childNodes[0].nodeValue, nome);
});

test('atributos title, placeholder e aria-label também respeitam translate="no"', () => {
  const dentro = el('button', { translate: 'no', title: 'Imprimir de planilha' });
  const fora = el('button', { title: 'Imprimir de planilha' });
  const raiz = el('div', {}, [dentro, fora]);
  traduzirArvore(raiz, 'en');
  assert.equal(dentro.getAttribute('title'), 'Imprimir de planilha');
  assert.equal(fora.getAttribute('title'), 'Print from spreadsheet');
});

test('dicionário responde rápido com muitas frases', () => {
  const inicio = Date.now();
  for (let i = 0; i < 5000; i++) traduzirTexto(`Imprimir ${i} etiquetas`, 'en');
  assert.ok(Date.now() - inicio < 2000, 'muito lento');
});

test('lacuna {0:t} traduz o conteúdo; lacuna comum mantém o dado da pessoa', () => {
  assert.equal(traduzirTexto('Igual à primeira vez (da impressora)', 'en'), 'Same as the first time (printer\'s own)');
  assert.equal(traduzirTexto('Reimprimir “Caixa Linha vermelha”', 'en'), 'Reprint “Caixa Linha vermelha”');
  assert.equal(traduzirTexto('Este PDF tem 205 páginas; só as 200 primeiras entram. Divida o arquivo para converter o resto.', 'en'),
    'This PDF has 205 pages; only the first 200 are included. Split the file to convert the rest.');
});

test('{0:n} só casa número; {0:t} traduz por dentro; maiúscula inicial do aviso', () => {
  assert.equal(traduzirTexto('Imprimir 301 linhas', 'en'), 'Print 301 rows');
  assert.equal(traduzirTexto('Imprimir 1.200 etiquetas?', 'en'), 'Print 1.200 labels?');
  assert.equal(traduzirTexto('10 etiquetas enviadas para Zebra em uso.', 'en'), '10 labels sent to Zebra em uso.');
  assert.equal(traduzirTexto('Não consegui salvar: x', 'en'), 'Could not save: x');
  assert.equal(traduzirTexto('Imprimir Caneca azul', 'en'), 'Imprimir Caneca azul');
});

test('contagens montadas na tela saem inteiras', () => {
  assert.equal(traduzirTexto('6 etiquetas · 3 diferentes', 'en'), '6 labels · 3 distinct');
  assert.equal(traduzirTexto('8 etiquetas em 4 linhas · 1 diferente · 2 colunas', 'en'), '8 labels in 4 rows · 1 distinct · 2 columns');
  assert.equal(traduzirTexto('2 etiquetas × 3 cópias ·', 'es'), '2 etiquetas × 3 copias ·');
  assert.equal(traduzirTexto('Imprimir 301 linhas?', 'es'), '¿Imprimir 301 filas?');
});
