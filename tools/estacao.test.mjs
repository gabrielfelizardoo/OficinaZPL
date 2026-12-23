// Testes da lógica do modo estação que não depende da tela (node --test tools/).
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { criarFila, criarDetectorLeitura, valorVigente, empurrarRegistro, diaDe, VALIDADE_MS, LIMITE_REGISTRO } from '../frontend/src/estacao-logica.js';

const espera = (ms) => new Promise((r) => setTimeout(r, ms));

test('fila trata uma leitura de cada vez, na ordem, sem perder nenhuma', async () => {
  const feitas = [];
  let simultaneas = 0, pico = 0;
  const fila = criarFila(async (x) => {
    simultaneas++; pico = Math.max(pico, simultaneas);
    await espera(x.ms);
    feitas.push(x.id);
    simultaneas--;
  });
  fila.push({ id: 'a', ms: 20 });
  fila.push({ id: 'b', ms: 1 });
  fila.push({ id: 'c', ms: 5 });
  await espera(80);
  assert.deepEqual(feitas, ['a', 'b', 'c']);
  assert.equal(pico, 1);
});

test('fila continua mesmo se uma leitura lançar erro', async () => {
  const feitas = [];
  const fila = criarFila(async (x) => { if (x === 'ruim') throw new Error('falhou'); feitas.push(x); });
  fila.push('ruim');
  fila.push('boa');
  await espera(10);
  assert.deepEqual(feitas, ['boa']);
});

test('leitor digita rápido (todas as teclas abaixo de 35 ms) e isso conta como leitura', () => {
  const d = criarDetectorLeitura();
  let t = 1000;
  for (const k of ['A', '1', '2', '3', 'Enter']) { d.tecla(t); t += 10; }
  assert.equal(d.leitura(), true);
});

test('digitação humana lenta não conta como leitura', () => {
  const d = criarDetectorLeitura();
  let t = 1000;
  for (const k of ['A', '1', '2', '3', 'Enter']) { d.tecla(t); t += 200; }
  assert.equal(d.leitura(), false);
});

test('uma tecla lenta no meio reinicia a rajada', () => {
  const d = criarDetectorLeitura();
  d.tecla(0); d.tecla(10); d.tecla(20); // rápido
  d.tecla(500); // pausa: começa outra rajada
  d.tecla(510); d.tecla(520); // só 3 teclas na rajada nova
  assert.equal(d.leitura(), false);
  d.tecla(530);
  assert.equal(d.leitura(), true);
});

test('zera o detector: a próxima rajada começa do zero', () => {
  const d = criarDetectorLeitura();
  for (let i = 0; i < 5; i++) d.tecla(i * 5);
  d.zera();
  d.tecla(1000); d.tecla(1005);
  assert.equal(d.leitura(), false);
});

test('tecla que começa uma rajada nova devolve true', () => {
  const d = criarDetectorLeitura();
  assert.equal(d.tecla(0), true);   // primeira tecla
  assert.equal(d.tecla(10), false); // continua a rajada
  assert.equal(d.tecla(500), true); // pausa: nova rajada
});

test('valor de variável vale por 8 horas', () => {
  const em = Date.parse('2026-12-23T10:00:00');
  const entrada = { v: 'A123', em, dia: diaDe(em) };
  assert.equal(valorVigente(entrada, em + 60 * 60 * 1000), 'A123');
  assert.equal(valorVigente(entrada, em + VALIDADE_MS), 'A123'); // exatamente 8 h ainda vale
  assert.equal(valorVigente(entrada, em + VALIDADE_MS + 1), null); // mais de 8 h: pergunta de novo
});

test('valor de variável não vale no dia seguinte, mesmo dentro de 8 horas', () => {
  const em = new Date(2026, 11, 23, 23, 0, 0).getTime();
  const entrada = { v: 'L9', em, dia: diaDe(em) };
  assert.equal(valorVigente(entrada, em + 30 * 60 * 1000), 'L9'); // 23:30 mesmo dia: vale
  assert.equal(valorVigente(entrada, em + 30 * 60 * 1000 * 2 + 1), null); // 00:00 do dia seguinte
});

test('sem entrada não há valor', () => {
  assert.equal(valorVigente(undefined, Date.now()), null);
});

test('registro de leituras para em 30 e põe a mais nova primeiro', () => {
  const lista = [];
  for (let i = 0; i < LIMITE_REGISTRO + 5; i++) empurrarRegistro(lista, { n: i });
  assert.equal(lista.length, LIMITE_REGISTRO);
  assert.equal(lista[0].n, LIMITE_REGISTRO + 4);
});
