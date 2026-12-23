// Regras do modo estação que não dependem da tela (testadas com node --test tools/).
// Sem imports: assim o node consegue carregar este arquivo.

export const LIMITE_TECLA_MS = 35; // tecla mais lenta que isso não faz parte de uma leitura do leitor
export const VALIDADE_MS = 8 * 60 * 60 * 1000; // um valor de variável vale 8 horas…
export const LIMITE_REGISTRO = 30; // …e o registro guarda as 30 últimas leituras

// Dia do calendário local (muda à meia-noite).
export function diaDe(ms) {
  return new Date(ms).toDateString();
}

// Valor digitado para uma variável ("lote"). Devolve null se já não vale:
// passou de 8 horas ou mudou o dia desde que foi digitado.
export function valorVigente(entrada, agora) {
  if (!entrada) return null;
  if (agora - entrada.em > VALIDADE_MS) return null;
  if (diaDe(agora) !== entrada.dia) return null;
  return entrada.v;
}

// Fila: cada leitura é tratada depois da anterior, uma de cada vez, na ordem.
// Um erro numa leitura não para a fila.
export function criarFila(tratar) {
  const itens = [];
  let ocupada = false;
  async function drenar() {
    if (ocupada) return;
    ocupada = true;
    while (itens.length) {
      const item = itens.shift();
      try { await tratar(item); } catch { /* a leitura cuida do próprio erro */ }
    }
    ocupada = false;
  }
  return {
    push(item) { itens.push(item); drenar(); },
    get tamanho() { return itens.length + (ocupada ? 1 : 0); },
  };
}

// Detecta o leitor pelo ritmo das teclas: ele manda o código inteiro de uma vez, com menos
// de 35 ms entre uma tecla e outra, e termina com Enter. Pausa maior começa uma rajada nova.
export function criarDetectorLeitura() {
  let ultima = null;
  let folgas = []; // intervalos (ms) entre teclas da rajada atual
  return {
    // Chame a cada tecla de caractere e no Enter. Devolve true se esta tecla começou uma rajada nova.
    tecla(agora) {
      let novaRajada = ultima === null;
      if (ultima !== null) {
        const intervalo = agora - ultima;
        if (intervalo < LIMITE_TECLA_MS) folgas.push(intervalo);
        else { folgas = []; novaRajada = true; }
      }
      ultima = agora;
      return novaRajada;
    },
    // Com o Enter já contado: a rajada atual tem 4 teclas ou mais, todas rápidas.
    leitura() { return folgas.length >= 3; },
    zera() { ultima = null; folgas = []; },
  };
}

// Põe o item no começo da lista e corta o que passar do limite (guarda só as mais recentes).
export function empurrarRegistro(lista, item, limite = LIMITE_REGISTRO) {
  lista.unshift(item);
  if (lista.length > limite) lista.length = limite;
  return lista;
}
