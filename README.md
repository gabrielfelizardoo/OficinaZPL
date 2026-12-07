# Histórico de downloads do OficinaZPL

Este ramo guarda só as estatísticas, separadas do código. Todo dia às 6h (horário de Brasília) a tarefa **Histórico de downloads** (aba Actions) anota quantas vezes cada arquivo das versões publicadas foi baixado.

- **[resumo.csv](resumo.csv)**: uma linha por dia.
  - `downloads_programa`: soma de Windows, macOS e Linux.
  - `novos_desde_anterior`: quanto entrou desde a anotação anterior.
  - `verificacoes_de_atualizacao`: quantas vezes o programa baixou o `atualizacao.json` para ver se tinha versão nova. Não conta como download.
- **[downloads.csv](downloads.csv)**: o detalhe, com uma linha por dia para cada arquivo de cada versão.

Os números são totais acumulados desde que cada versão foi publicada. Se algum dia não for anotado, nada se perde, porque a anotação seguinte já inclui tudo.

Para anotar na hora, vá em **Actions → Histórico de downloads → Run workflow**.
