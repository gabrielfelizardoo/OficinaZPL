// Testes das contas do editor (área de desenho) e do desfazer/refazer: node --test tools/
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { alvo, noRetangulo, encaixar, linhasDeEncaixe, alcas, redimensionar, alinharTexto, centralizar, distribuir } from '../frontend/src/editor/geometria.js';
import { criarHistorico } from '../frontend/src/editor/historico.js';
import { lerNumero, casaRolo, rotuloElemento } from '../frontend/src/editor/painel.js';

// Elementos e áreas fictícios (mm). A área vem como viria de RenderDesign.
const txt = { id: 't1', type: 'texto', x: 5, y: 5, rotation: 0, text: 'Teste', fontMM: 3, blockMM: 0, lines: 1, align: 'L' };
const txtBox = { id: 't1', x: 5, y: 5, w: 20, h: 3 };

test('alvo: pega o texto pelo miolo', () => {
  assert.equal(alvo([txtBox], [txt], 10, 6, 0.5), 't1');
  assert.equal(alvo([txtBox], [txt], 40, 40, 0.5), null);
});

test('alvo: caixa só conta perto da borda, nunca pelo miolo', () => {
  const caixa = { id: 'c', type: 'caixa', x: 1, y: 1, w: 40, h: 20, thickness: 0.3 };
  const box = { id: 'c', x: 1, y: 1, w: 40, h: 20 };
  assert.equal(alvo([box], [caixa], 20, 10, 0.5), null, 'miolo não pega a caixa');
  assert.equal(alvo([box], [caixa], 1.2, 10, 0.5), 'c', 'borda pega');
  assert.equal(alvo([box], [caixa], 0.8, 10, 0.5), 'c', 'um pouco fora da borda também');
});

test('alvo: linha tem folga dos dois lados', () => {
  const linha = { id: 'l', type: 'linha', x: 2, y: 10, rotation: 0, w: 30, thickness: 0.3 };
  const box = { id: 'l', x: 2, y: 10, w: 30, h: 0.3 };
  assert.equal(alvo([box], [linha], 16, 9.7, 1), 'l', 'acima da linha');
  assert.equal(alvo([box], [linha], 16, 10.6, 1), 'l', 'abaixo da linha');
  assert.equal(alvo([box], [linha], 16, 13, 1), null);
});

test('alvo: entre vários, o de menor área; travado não conta; empate vai para o de cima', () => {
  const caixa = { id: 'c', type: 'caixa', x: 0, y: 0, w: 50, h: 30, thickness: 0.3 };
  const texto = { id: 't', type: 'texto', x: 5, y: 5, rotation: 0 };
  const boxes = [{ id: 'c', x: 0, y: 0, w: 50, h: 30 }, { id: 't', x: 5, y: 5, w: 10, h: 3 }];
  assert.equal(alvo(boxes, [caixa, texto], 6, 6, 0.5), 't', 'o texto é menor');
  assert.equal(alvo(boxes, [caixa, { ...texto, locked: true }], 6, 6, 0.5), null, 'travado não é pego');
  const a = { id: 'a', type: 'texto', x: 0, y: 0, rotation: 0 };
  const b = { id: 'b', type: 'texto', x: 0, y: 0, rotation: 0 };
  const iguais = [{ id: 'a', x: 0, y: 0, w: 4, h: 4 }, { id: 'b', x: 0, y: 0, w: 4, h: 4 }];
  assert.equal(alvo(iguais, [a, b], 1, 1, 0.5), 'b', 'o de cima (último) ganha');
});

test('noRetangulo: moldura só entra inteira; texto basta tocar; travado fica de fora', () => {
  const els = [
    { id: 'c', type: 'caixa' },
    { id: 't', type: 'texto' },
    { id: 'l', type: 'texto', locked: true },
  ];
  const boxes = [
    { id: 'c', x: 10, y: 10, w: 30, h: 20 },
    { id: 't', x: 0, y: 0, w: 12, h: 4 },
    { id: 'l', x: 5, y: 5, w: 5, h: 5 },
  ];
  assert.deepEqual(noRetangulo(boxes, els, { x: 0, y: 0, w: 15, h: 15 }), ['t'], 'a caixa passa do retângulo');
  assert.deepEqual(noRetangulo(boxes, els, { x: 0, y: 0, w: 45, h: 35 }), ['c', 't']);
  assert.deepEqual(noRetangulo(boxes, els, { x: 45, y: 35, w: -45, h: -35 }), ['c', 't'], 'retângulo invertido vale');
});

test('encaixar: pega a borda mais perto dentro da tolerância e informa a guia', () => {
  const r = encaixar({ x: 0.3, y: 9.6, w: 20, h: 4 }, { x: [0, 50], y: [10, 40] }, 0.5);
  assert.equal(r.dx, -0.3);
  assert.equal(r.guiaX, 0);
  assert.ok(Math.abs(r.dy - 0.4) < 1e-9);
  assert.equal(r.guiaY, 10);
  const longe = encaixar({ x: 7, y: 20, w: 5, h: 5 }, { x: [0], y: [0] }, 0.5);
  assert.deepEqual(longe, { dx: 0, dy: 0, guiaX: null, guiaY: null });
});

test('encaixar: o meio do elemento também encaixa', () => {
  const r = encaixar({ x: 20.3, y: 0, w: 20, h: 4 }, { x: [30], y: [] }, 0.5);
  assert.ok(Math.abs(r.dx + 0.3) < 1e-9);
  assert.equal(r.guiaX, 30);
});

test('linhasDeEncaixe: bordas e centro da etiqueta, e os elementos que não se movem', () => {
  const boxes = [{ id: 'a', x: 4, y: 6, w: 10, h: 2 }, { id: 'b', x: 30, y: 2, w: 6, h: 6 }];
  const l = linhasDeEncaixe(boxes, ['b'], 50, 30);
  assert.deepEqual(l.x, [0, 25, 50, 4, 9, 14]);
  assert.deepEqual(l.y, [0, 15, 30, 6, 7, 8]);
});

test('alcas: por tipo e rotação', () => {
  assert.deepEqual(alcas({ type: 'linha', rotation: 0 }), ['l', 'o']);
  assert.deepEqual(alcas({ type: 'linha', rotation: 90 }), ['n', 's']);
  assert.deepEqual(alcas({ type: 'texto', rotation: 0 }), ['nl', 'no', 'sl', 'so', 'o', 'l']);
  assert.deepEqual(alcas({ type: 'texto', rotation: 90 }), ['nl', 'no', 'sl', 'so', 'n', 's']);
  assert.deepEqual(alcas({ type: 'codigo', symbology: 'code128', rotation: 0 }), ['s', 'o', 'l']);
  assert.deepEqual(alcas({ type: 'codigo', symbology: 'datamatrix', rotation: 0 }), ['nl', 'no', 'sl', 'so']);
  assert.equal(alcas({ type: 'qr' }).length, 4);
  assert.equal(alcas({ type: 'caixa' }).length, 8);
});

test('redimensionar caixa: o lado oposto fica parado e o elemento anda junto', () => {
  const el = { id: 'c', type: 'caixa', x: 10, y: 10, w: 20, h: 10, thickness: 0.3 };
  const box = { id: 'c', x: 10, y: 10, w: 20, h: 10 };
  assert.deepEqual(redimensionar(el, box, 'sl', 5, 4), { w: 25, h: 14 });
  assert.deepEqual(redimensionar(el, box, 'no', 3, -2), { x: 13, y: 8, w: 17, h: 12 });
});

test('redimensionar: nunca fica menor que 1 mm', () => {
  const el = { id: 'c', type: 'caixa', x: 10, y: 10, w: 20, h: 10 };
  const box = { id: 'c', x: 10, y: 10, w: 20, h: 10 };
  assert.equal(redimensionar(el, box, 'l', -50, 0).w, 1);
});

test('redimensionar imagem: cantos mantêm a proporção; lados são livres', () => {
  const el = { id: 'i', type: 'imagem', x: 4, y: 4, w: 20, h: 10 };
  const box = { id: 'i', x: 4, y: 4, w: 20, h: 10 };
  const r = redimensionar(el, box, 'sl', 10, 0);
  assert.equal(r.w, 30);
  assert.equal(r.h, 15, 'o eixo que mais mudou manda');
  assert.deepEqual(redimensionar(el, box, 'l', 10, 0), { w: 30 });
});

test('redimensionar linha: só as pontas mudam o comprimento', () => {
  const el = { id: 'l', type: 'linha', x: 5, y: 10, w: 30, thickness: 0.3, rotation: 0 };
  const box = { id: 'l', x: 5, y: 10, w: 30, h: 0.3 };
  assert.deepEqual(redimensionar(el, box, 'l', 4, 0), { w: 34 });
  assert.deepEqual(redimensionar(el, box, 'o', 4, 0), { x: 9, w: 26 });
  assert.deepEqual(redimensionar(el, box, 'n', 0, 3), {}, 'n não existe em linha horizontal');
});

test('redimensionar texto pelo canto: a letra segue a altura e o canto oposto fica parado', () => {
  const el = { id: 't', type: 'texto', x: 10, y: 10, rotation: 0, fontMM: 3, blockMM: 0, lines: 1 };
  const box = { id: 't', x: 10, y: 10, w: 20, h: 3 };
  const r = redimensionar(el, box, 'sl', 0, 3);
  assert.equal(r.fontMM, 6);
  assert.equal(r.x, undefined, 'canto de cima-esquerda fixo: não anda');
  assert.equal(r.y, undefined);
  const r2 = redimensionar(el, box, 'nl', 0, -3);
  assert.equal(r2.fontMM, 6);
  assert.equal(r2.y, 7, 'canto de baixo fixo: o texto cresce para cima');
});

test('redimensionar texto pelo canto: bloco fixo segue na mesma proporção', () => {
  const el = { id: 't', type: 'texto', x: 0, y: 0, rotation: 0, fontMM: 3, blockMM: 30, lines: 2 };
  const box = { id: 't', x: 0, y: 0, w: 30, h: 3 };
  const r = redimensionar(el, box, 'sl', 0, 1.5);
  assert.equal(r.fontMM, 4.5);
  assert.equal(r.blockMM, 45);
});

test('redimensionar texto pelo lado: muda a largura do bloco e põe lines 0', () => {
  const el = { id: 't', type: 'texto', x: 2, y: 2, rotation: 0, fontMM: 3, blockMM: 0, lines: 2 };
  const box = { id: 't', x: 2, y: 2, w: 20, h: 3 };
  assert.deepEqual(redimensionar(el, box, 'l', 6, 0), { blockMM: 26, lines: 0 });
  assert.deepEqual(redimensionar(el, box, 'o', 4, 0), { blockMM: 16, lines: 0, x: 6 });
});

test('redimensionar texto girado: o lado de cima muda o bloco', () => {
  const el = { id: 't', type: 'texto', x: 2, y: 2, rotation: 90, fontMM: 3, blockMM: 10, lines: 1 };
  const box = { id: 't', x: 2, y: 2, w: 3, h: 20 };
  assert.deepEqual(redimensionar(el, box, 'n', 0, -5), { blockMM: 25, lines: 0, y: -3 });
});

test('redimensionar código 1D: a base muda a altura; as laterais mudam o módulo em passos', () => {
  const el = { id: 'c', type: 'codigo', x: 4, y: 4, rotation: 0, symbology: 'code128', heightMM: 10, module: 2 };
  const box = { id: 'c', x: 4, y: 4, w: 60, h: 10 };
  assert.deepEqual(redimensionar(el, box, 's', 0, 5), { heightMM: 15 });
  assert.deepEqual(redimensionar(el, box, 'l', 30, 0), { module: 3 }, 'largura 60 -> 90: 2 vira 3');
  assert.deepEqual(redimensionar(el, box, 'l', 0.2, 0), {}, 'pouca coisa não muda o módulo');
  assert.deepEqual(redimensionar(el, box, 'n', 0, 3), {}, 'n não existe no código reto');
});

test('redimensionar código 1D girado: a base vira a lateral da caixa', () => {
  const el = { id: 'c', type: 'codigo', x: 4, y: 4, rotation: 90, symbology: 'ean13', heightMM: 10, module: 2 };
  const box = { id: 'c', x: 4, y: 4, w: 10, h: 60 };
  assert.ok(alcas(el).includes('o'), 'base no lado esquerdo da caixa');
  assert.deepEqual(redimensionar(el, box, 'o', -4, 0), { heightMM: 14, x: 0 });
});

test('redimensionar QR e 2D: só cantos, em passos inteiros', () => {
  const el = { id: 'q', type: 'qr', x: 4, y: 4, rotation: 0, qrSize: 3 };
  const box = { id: 'q', x: 4, y: 4, w: 9, h: 9 };
  assert.deepEqual(redimensionar(el, box, 'sl', 9, 9), { qrSize: 6 });
  assert.deepEqual(redimensionar(el, box, 'sl', 30, 30), { qrSize: 10 }, 'limite 10');
  assert.deepEqual(redimensionar(el, box, 'l', 3, 0), {}, 'lado não existe no QR');
  const dm = { id: 'd', type: 'codigo', x: 0, y: 0, rotation: 0, symbology: 'datamatrix', module: 2 };
  assert.deepEqual(redimensionar(dm, { id: 'd', x: 0, y: 0, w: 10, h: 10 }, 'sl', 10, 10), { module: 4 });
});

test('alinharTexto: com largura fixa só troca o alinhamento', () => {
  const el = { id: 't', type: 'texto', blockMM: 30 };
  assert.deepEqual(alinharTexto(el, { x: 1, y: 1, w: 10, h: 3 }, 'R', 50), { align: 'R' });
});

test('alinharTexto C: o texto fica onde está e ganha um bloco simétrico no centro', () => {
  const el = { id: 't', type: 'texto', blockMM: 0 };
  const r = alinharTexto(el, { x: 10, y: 1, w: 10, h: 3 }, 'C', 50);
  assert.equal(r.align, 'C');
  assert.equal(r.lines, 0);
  assert.equal(r.x + r.blockMM / 2, 15, 'centro do bloco = centro do texto');
  assert.equal(r.x, 15 - 14.5, 'o maior bloco que cabe com 0,5 mm de folga');
});

test('alinharTexto R: o bloco vai de 0,5 mm até a borda direita atual', () => {
  const r = alinharTexto({ id: 't', type: 'texto', blockMM: 0 }, { x: 10, y: 1, w: 10, h: 3 }, 'R', 50);
  assert.deepEqual(r, { x: 0.5, blockMM: 19.5, align: 'R', lines: 0 });
});

test('alinharTexto L: só troca o alinhamento, sem mexer na posição', () => {
  const r = alinharTexto({ id: 't', type: 'texto', blockMM: 30 }, { x: 10, y: 1, w: 10, h: 3 }, 'L', 50);
  assert.deepEqual(r, { align: 'L' }, 'com bloco fixo só troca o alinhamento');
  const s = alinharTexto({ id: 't', type: 'texto', blockMM: 0 }, { x: 10, y: 1, w: 10, h: 3 }, 'L', 50);
  assert.deepEqual(s, { align: 'L' });
});

test('centralizar: texto não girado vira bloco de 0,5 a largura - 0,5 mm, centro', () => {
  assert.deepEqual(centralizar({ id: 't', type: 'texto', rotation: 0 }, { x: 3, y: 1, w: 10, h: 3 }, 50),
    { x: 0.5, blockMM: 49, align: 'C', lines: 0 });
});

test('centralizar: outros tipos só mudam o X', () => {
  const el = { id: 'q', type: 'qr', x: 3, y: 4, rotation: 0 };
  assert.deepEqual(centralizar(el, { x: 3, y: 4, w: 10, h: 10 }, 50), { x: 20 });
});

test('distribuir: espaços iguais entre 3 ou mais; extremos parados', () => {
  const itens = [
    { id: 'a', x: 0, y: 0, w: 10, h: 5 },
    { id: 'b', x: 12, y: 0, w: 10, h: 5 },
    { id: 'c', x: 40, y: 0, w: 10, h: 5 },
  ];
  const r = distribuir(itens, 'x');
  // entre a (termina em 10) e c (começa em 40) sobram 30; b ocupa 10; cada lado fica com 10
  assert.deepEqual(r.map((o) => o.id), ['a', 'b', 'c']);
  assert.equal(r[0].dx, 0);
  assert.equal(r[2].dx, 0);
  assert.equal(r[1].dx, 8, 'b vai de 12 para 20: 10 de espaço de cada lado');
  assert.deepEqual(distribuir(itens.slice(0, 2), 'x').map((o) => o.dx), [0, 0], 'dois não distribuem');
});

test('historico: agrupa mudanças em 350 ms e desfaz o grupo inteiro', () => {
  const h = criarHistorico();
  h.iniciar('A');
  h.mudou('B', 0);
  h.mudou('C', 200);
  h.mudou('D', 400);
  assert.equal(h.atual(), 'D');
  assert.equal(h.desfazer(), 'A', 'um desfazer volta ao estado antes do grupo');
  assert.equal(h.podeDesfazer(), false);
  assert.equal(h.refazer(), 'D');
});

test('historico: mudança depois da janela vira outro passo; mudança nova limpa o refazer', () => {
  const h = criarHistorico();
  h.iniciar('A');
  h.mudou('B', 0);
  h.mudou('C', 1000);
  assert.equal(h.desfazer(), 'B');
  assert.equal(h.desfazer(), 'A');
  assert.equal(h.desfazer(), null);
  assert.equal(h.refazer(), 'B');
  h.mudou('X', 5000);
  assert.equal(h.podeRefazer(), false, 'mudança nova apaga o refazer');
});

test('historico: no máximo 100 passos', () => {
  const h = criarHistorico();
  h.iniciar('s0');
  for (let i = 1; i <= 150; i++) h.mudou('s' + i, i * 1000);
  let n = 0;
  while (h.desfazer() !== null) n++;
  assert.equal(n, 100);
});

test('historico: mudança igual à atual não conta', () => {
  const h = criarHistorico();
  h.iniciar('A');
  h.mudou('A', 0);
  assert.equal(h.podeDesfazer(), false);
});

// Campos numéricos do painel: vírgula vale, vazio e texto não viram 0 (quem chama guarda o último valor bom).
test('lerNumero: aceita vírgula e ponto; vazio e inválido dão null (nunca 0)', () => {
  assert.equal(lerNumero('2,5'), 2.5);
  assert.equal(lerNumero(' 3.25 '), 3.25);
  assert.equal(lerNumero('-1'), -1);
  assert.equal(lerNumero('0'), 0);
  assert.equal(lerNumero(''), null);
  assert.equal(lerNumero('  '), null);
  assert.equal(lerNumero('1,2,3'), null);
  assert.equal(lerNumero('abc'), null);
  assert.equal(lerNumero('3,'), 3, 'digitando a vírgula ainda é válido');
});

test('casaRolo: acha o rolo pelas medidas; coluna dupla usa largura + espaço', () => {
  const rolos = [
    { id: 'a', name: 'Rolo pequeno', widthMM: 50, heightMM: 30, columns: 1, colGapMM: 0 },
    { id: 'b', name: 'Dupla', widthMM: 40, heightMM: 25, columns: 2, colGapMM: 3 },
  ];
  assert.equal(casaRolo({ widthMM: 50, heightMM: 30, columns: 1, pitchMM: 0 }, rolos)?.id, 'a');
  assert.equal(casaRolo({ widthMM: 40, heightMM: 25, columns: 2, pitchMM: 43 }, rolos)?.id, 'b');
  assert.equal(casaRolo({ widthMM: 40, heightMM: 25, columns: 2, pitchMM: 40 }, rolos), undefined, 'sem a distância do rolo não bate');
  assert.equal(casaRolo({ widthMM: 51, heightMM: 30, columns: 1, pitchMM: 0 }, rolos), undefined);
});

test('rotuloElemento: texto mostra o começo; tipo sem texto mostra só o nome', () => {
  assert.equal(rotuloElemento({ type: 'texto', text: '  Olá   mundo ' }), 'Olá mundo');
  assert.equal(rotuloElemento({ type: 'linha' }), 'Linha');
  assert.equal(rotuloElemento({ type: 'codigo', text: '123' }), 'Código: 123');
  assert.equal(rotuloElemento({ type: 'texto', text: 'um texto bem comprido mesmo' }), 'um texto bem comprido mesmo');
});

test('historico: ações de tipos diferentes não se juntam, mesmo rápidas', () => {
  const h = criarHistorico();
  h.iniciar('a');
  h.mudou('b', 10, 'setas');
  h.mudou('c', 20, 'setas');
  h.mudou('d', 30, 'colar');
  assert.equal(h.desfazer(), 'c');
  assert.equal(h.desfazer(), 'a');
});
