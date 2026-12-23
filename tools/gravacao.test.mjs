// Testes da corrente de gravações (node --test tools/). Sem dependência.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { criarGravacao } from '../frontend/src/gravacao.js';

const espera = (ms) => new Promise((ok) => setTimeout(ok, ms));

test('as gravações rodam na ordem em que foram pedidas, mesmo se a primeira for mais lenta', async () => {
  const feitas = [];
  const g = criarGravacao(async (c) => { await espera(c.n === 1 ? 30 : 0); feitas.push(c.n); });
  g.salvar({ n: 1 });
  g.salvar({ n: 2 });
  g.salvar({ n: 3 });
  await g.esperar();
  assert.deepEqual(feitas, [1, 2, 3]);
});

test('cada gravação leva uma cópia: mudar o objeto depois não muda o que foi pedido', async () => {
  const recebidas = [];
  const g = criarGravacao(async (c) => { recebidas.push(c); });
  const s = { preset: 'a', sizes: [{ id: 1 }] };
  g.salvar(s);
  s.preset = 'b';
  s.sizes[0].id = 99;
  g.salvar(s);
  await g.esperar();
  assert.equal(recebidas[0].preset, 'a');
  assert.equal(recebidas[0].sizes[0].id, 1);
  assert.equal(recebidas[1].preset, 'b');
});

test('esperar() só resolve depois de gravar tudo que foi pedido antes', async () => {
  let gravados = 0;
  const g = criarGravacao(async () => { await espera(10); gravados++; });
  g.salvar({});
  g.salvar({});
  await g.esperar();
  assert.equal(gravados, 2);
});

test('falha no meio avisa e não trava as gravações seguintes', async () => {
  const feitas = [], avisos = [];
  const g = criarGravacao(async (c) => {
    if (c.n === 2) throw new Error('disco cheio');
    if (c.n === 3) return { ok: false, message: 'não consegui salvar as preferências' };
    feitas.push(c.n);
    return { ok: true };
  }, (msg) => avisos.push(msg));
  g.salvar({ n: 1 });
  g.salvar({ n: 2 });
  g.salvar({ n: 3 });
  g.salvar({ n: 4 });
  await g.esperar();
  assert.deepEqual(feitas, [1, 4]);
  assert.deepEqual(avisos, ['disco cheio', 'não consegui salvar as preferências']);
});

test('salvar devolve a corrente, e esperar() sem nada pedido resolve logo', async () => {
  const g = criarGravacao(async () => {});
  await g.esperar();
  const p = g.salvar({});
  assert.ok(p instanceof Promise);
  await p;
});
