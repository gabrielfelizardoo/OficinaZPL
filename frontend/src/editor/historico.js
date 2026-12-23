// Desfazer e refazer do Criador, sem DOM. Os estados são textos (JSON da etiqueta).
// Mudanças com menos de 350 ms entre si formam um passo só (um arrasto, uma digitação).
export function criarHistorico({ limite = 100, agrupaMS = 350 } = {}) {
  let passos = [], futuro = [], presente = null, aberto = false, ultimo = 0, grupo = '';

  return {
    // Começa do zero (etiqueta nova ou aberta): sem nada para desfazer.
    iniciar(estado) {
      passos = []; futuro = []; presente = estado; aberto = false; ultimo = 0;
    },
    // Registra o estado depois de uma mudança, no instante t (ms). Só se juntam mudanças do mesmo
    // tipo (g): mover com a seta e colar em seguida são dois passos, por mais rápido que seja.
    mudou(estado, t, g = 'x') {
      if (estado === presente) return;
      // Fora da janela de agrupamento (ou primeira mudança): o estado anterior vira um passo.
      if (!aberto || g !== grupo || t - ultimo > agrupaMS) {
        passos.push(presente);
        if (passos.length > limite) passos.shift();
        futuro = [];
      }
      presente = estado;
      aberto = true;
      ultimo = t;
      grupo = g;
    },
    // Volta um passo. Devolve o estado a aplicar, ou null se não há o que desfazer.
    desfazer() {
      aberto = false;
      if (!passos.length) return null;
      futuro.push(presente);
      presente = passos.pop();
      return presente;
    },
    // Refaz um passo. Devolve o estado a aplicar, ou null.
    refazer() {
      aberto = false;
      if (!futuro.length) return null;
      passos.push(presente);
      presente = futuro.pop();
      return presente;
    },
    podeDesfazer: () => passos.length > 0,
    podeRefazer: () => futuro.length > 0,
    atual: () => presente,
  };
}
