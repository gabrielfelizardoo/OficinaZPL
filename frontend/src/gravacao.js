// Gravação das preferências, em ordem. Cada pedido leva uma cópia do objeto no momento em que
// foi feito, e as gravações rodam uma depois da outra: a última mudança é sempre a que fica.
// Uma gravação que falha avisa (onErro) e não atrapalha as seguintes.

export function criarGravacao(gravar, onErro = () => {}) {
  let corrente = Promise.resolve();
  return {
    // Enfileira a gravação de uma cópia de `objeto`. Devolve a corrente até essa gravação.
    salvar(objeto) {
      const copia = JSON.parse(JSON.stringify(objeto)); // structuredClone falta em macOS antigo
      corrente = corrente.then(async () => {
        try {
          const r = await gravar(copia);
          if (r && r.ok === false) onErro(r.message || 'falha ao gravar');
        } catch (e) {
          onErro(e && e.message ? e.message : String(e));
        }
      });
      return corrente;
    },
    // Resolve quando tudo o que foi pedido até agora já está gravado.
    esperar() {
      return corrente;
    },
  };
}
