// Tradução da interface (português → inglês / espanhol).
// Um observador traduz os textos assim que aparecem na tela, inclusive mensagens vindas do app.
// Para acrescentar ou corrigir uma tradução, edite a tabela abaixo: [português, inglês, espanhol].
const T = [
  // Tamanhos e calibração
  ['Tamanhos e calibração', 'Sizes and calibration', 'Tamaños y calibración'],
  ['Cadastre os rolos que você usa e acerte cada impressora uma vez. O ajuste fica guardado para aquela impressora com aquele rolo: trocar de impressora ou de rolo não desalinha as outras.', 'Add the rolls you use and align each printer once. The adjustment is saved for that printer with that roll: switching printer or roll does not misalign the others.', 'Registra los rollos que usas y ajusta cada impresora una vez. El ajuste queda guardado para esa impresora con ese rollo: cambiar de impresora o de rollo no desalinea las demás.'],
  ['Seus rolos', 'Your rolls', 'Tus rollos'], ['+ Novo rolo', '+ New roll', '+ Rollo nuevo'], ['Rolo novo', 'New roll', 'Rollo nuevo'], ['Rolos', 'Rolls', 'Rollos'],
  ['Os rolos aparecem no “Tamanho / rolo” do painel ao lado. Dá para renomear, mudar as medidas ou apagar até os que vêm prontos.', 'Rolls show up in “Size / roll” on the side panel. You can rename, resize or delete them, even the built-in ones.', 'Los rollos aparecen en “Tamaño / rollo” del panel lateral. Puedes renombrarlos, cambiar las medidas o borrarlos, incluso los que vienen listos.'],
  ['Largura de cada etiqueta (mm)', 'Width of each label (mm)', 'Ancho de cada etiqueta (mm)'], ['Altura (mm)', 'Height (mm)', 'Alto (mm)'], ['Colunas', 'Columns', 'Columnas'],
  ['Vão entre colunas (mm)', 'Gap between columns (mm)', 'Espacio entre columnas (mm)'], ['Vão entre linhas (mm)', 'Gap between rows (mm)', 'Espacio entre filas (mm)'],
  ['Meça no rolo com uma régua. O vão entre linhas é o espaço entre uma etiqueta e a de baixo; as impressoras TSPL e EPL usam essa medida para não sair subindo.', 'Measure the roll with a ruler. The row gap is the space between a label and the one below it; TSPL and EPL printers use it so the print does not creep up.', 'Mide el rollo con una regla. El espacio entre filas es el hueco entre una etiqueta y la de abajo; las impresoras TSPL y EPL lo usan para que la impresión no se vaya subiendo.'],
  ['Apagar rolo', 'Delete roll', 'Borrar rollo'], ['Salvar rolo', 'Save roll', 'Guardar rollo'], ['Apagar o rolo', 'Delete the roll', '¿Borrar el rollo'],
  ['As calibrações dele também são apagadas. As etiquetas da biblioteca não mudam.', 'Its calibrations are deleted too. Library labels do not change.', 'Sus calibraciones también se borran. Las etiquetas de la biblioteca no cambian.'],
  ['Calibração das impressoras com este rolo', 'Printer calibration with this roll', 'Calibración de las impresoras con este rollo'],
  ['Para os lados', 'Sideways', 'Hacia los lados'], ['Impressora', 'Printer', 'Impresora'],
  ['Como a etiqueta de teste deve sair no papel com a calibração certa. Contorno laranja = etiquetas do rolo.', 'How the test label should come out on paper once calibrated. Orange outline = labels on the roll.', 'Cómo debe salir la etiqueta de prueba en el papel con la calibración correcta. Contorno naranja = etiquetas del rollo.'],
  ['Imprimir etiqueta de teste', 'Print test label', 'Imprimir etiqueta de prueba'], ['Etiqueta de teste', 'Test label', 'Etiqueta de prueba'],
  ['Medir rolo (sensor da impressora)', 'Measure roll (printer sensor)', 'Medir rollo (sensor de la impresora)'], ['Zerar', 'Reset', 'Restablecer'],
  ['Imprima o teste. Se a moldura sair cortada de um lado, mova para o outro e imprima de novo. Cada risquinho da borda vale 1 mm.', 'Print the test. If the frame is cut on one side, move it the other way and print again. Each tick on the edge is 1 mm.', 'Imprime la prueba. Si el marco sale cortado de un lado, muévelo hacia el otro e imprime de nuevo. Cada rayita del borde vale 1 mm.'],
  ['A moldura deve caber inteira', 'The frame must fit entirely', 'El marco debe caber entero'],
  ['para a direita', 'to the right', 'a la derecha'], ['para a esquerda', 'to the left', 'a la izquierda'], ['para cima', 'up', 'hacia arriba'], ['para baixo', 'down', 'hacia abajo'],
  ['sem ajuste', 'no adjustment', 'sin ajuste'], ['Sem ajuste', 'No adjustment', 'Sin ajuste'], ['Lado', 'Side', 'Lado'], ['Altura', 'Height', 'Altura'],
  ['Calibrar…', 'Calibrate…', 'Calibrar…'], ['Escolha um rolo para calibrar', 'Choose a roll to calibrate', 'Elige un rollo para calibrar'],
  ['tamanho do arquivo', 'file size', 'tamaño del archivo'], ['Escolha uma impressora', 'Choose a printer', 'Elige una impresora'],
  ['Nenhum rolo cadastrado.', 'No roll yet.', 'Ningún rollo registrado.'], ['Nenhuma impressora encontrada', 'No printer found', 'No se encontró ninguna impresora'],
  ['colunas', 'columns', 'columnas'], ['coluna', 'column', 'columna'],
  ['Rolo salvo.', 'Roll saved.', 'Rollo guardado.'], ['Rolo apagado.', 'Roll deleted.', 'Rollo borrado.'],
  ['dê um nome ao rolo', 'give the roll a name', 'ponle un nombre al rollo'],
  ['confira a largura e a altura da etiqueta (em milímetros)', 'check the label width and height (in millimeters)', 'revisa el ancho y el alto de la etiqueta (en milímetros)'],
  ['o rolo pode ter de 1 a 4 colunas', 'a roll can have 1 to 4 columns', 'el rollo puede tener de 1 a 4 columnas'],
  ['os vãos entre etiquetas vão de 0 a 30 mm', 'gaps between labels go from 0 to 30 mm', 'los espacios entre etiquetas van de 0 a 30 mm'],
  ['já existe um rolo chamado', 'there is already a roll named', 'ya existe un rollo llamado'],
  ['Etiqueta de teste enviada para', 'Test label sent to', 'Etiqueta de prueba enviada a'],
  ['Pedido de medição enviado para', 'Measure request sent to', 'Pedido de medición enviado a'],
  ['A impressora deve puxar algumas etiquetas.', 'The printer should feed a few labels.', 'La impresora debería avanzar algunas etiquetas.'],
  ['Envio', 'Shipping', 'Envío'], ['Produto 2 colunas', 'Product 2 columns', 'Producto 2 columnas'], ['Produto 1 coluna', 'Product 1 column', 'Producto 1 columna'],
  ['Integração com sites', 'Website integration', 'Integración con sitios'],
  ['Sistemas web (como o seu painel de vendas) mandam etiquetas direto para a impressora deste computador, sem baixar arquivo. Cada site pede permissão uma vez.', "Web systems (like your sales dashboard) send labels straight to this computer's printer, without downloading files. Each site asks for permission once.", 'Sistemas web (como tu panel de ventas) envían etiquetas directo a la impresora de este equipo, sin descargar archivos. Cada sitio pide permiso una vez.'],
  ['Deixar sites imprimirem por aqui', 'Let websites print through here', 'Dejar que los sitios impriman por aquí'],
  ['Como integrar um site…', 'How to integrate a site…', 'Cómo integrar un sitio…'],
  ['Sites que podem imprimir:', 'Sites allowed to print:', 'Sitios que pueden imprimir:'],
  ['Nenhum site liberado ainda. Quando um site pedir, o app pergunta.', 'No site allowed yet. When a site asks, the app will ask you.', 'Ningún sitio permitido aún. Cuando un sitio lo pida, la app te preguntará.'],
  ['Um site quer imprimir', 'A website wants to print', 'Un sitio quiere imprimir'],
  ['quer mandar etiquetas para a impressora deste computador pelo OficinaZPL.', "wants to send labels to this computer's printer through OficinaZPL.", 'quiere enviar etiquetas a la impresora de este equipo a través de OficinaZPL.'],
  ['Só permita sites que você usa e conhece. Dá para tirar a permissão depois em Configurações → Integração com sites.', 'Only allow sites you use and know. You can revoke it later in Settings → Website integration.', 'Permite solo sitios que usas y conoces. Puedes quitar el permiso después en Configuración → Integración con sitios.'],
  ['Permitir', 'Allow', 'Permitir'],
  ['Recusar', 'Deny', 'Rechazar'],
  ['Remover site', 'Remove site', 'Quitar sitio'],
  ['Desligada.', 'Off.', 'Apagada.'],
  ['Idioma e aparência', 'Language and appearance', 'Idioma y apariencia'],
  ['Tema', 'Theme', 'Tema'],
  ['Igual ao sistema', 'Same as the system', 'Igual que el sistema'],
  ['Claro', 'Light', 'Claro'],
  ['Escuro', 'Dark', 'Oscuro'],
  ['No escuro, as etiquetas continuam brancas, como o papel.', 'In dark mode, labels stay white, like the paper.', 'En modo oscuro, las etiquetas siguen blancas, como el papel.'],
  ['Elementos', 'Elements', 'Elementos'],
  ['A etiqueta está vazia. Use “Adicionar”, ao lado.', 'The label is empty. Use “Add”, on the side.', 'La etiqueta está vacía. Usa “Agregar”, al lado.'],
  ['Velocidade', 'Speed', 'Velocidad'],
  ['Densidade', 'Darkness', 'Densidad'],
  ['Da impressora', "Printer's own", 'De la impresora'],
  ['pol/s', 'in/s', 'pulg/s'],
  ['(mais lenta)', '(slowest)', '(más lenta)'],
  ['(mais rápida)', '(fastest)', '(más rápida)'],
  ['(normal)', '(normal)', '(normal)'],
  ['(mais clara)', '(lightest)', '(más clara)'],
  ['(mais escura)', '(darkest)', '(más oscura)'],
  ['Densidade mais alta escurece o preto (códigos de barras mais fáceis de ler). Velocidade mais baixa ajuda em detalhes pequenos.', 'Higher darkness makes black stronger (easier-to-read barcodes). Lower speed helps small details.', 'Más densidad oscurece el negro (códigos de barras más legibles). Menos velocidad ayuda en detalles pequeños.'],
  ['Reimprimir…', 'Reprint…', 'Reimprimir…'],
  ['Igual à primeira vez', 'Same as the first time', 'Igual que la primera vez'],
  ['da impressora', "printer's own", 'de la impresora'],
  ['densidade', 'darkness', 'densidad'],
  ['Sai do jeito que saiu da primeira vez, a menos que você troque algo abaixo.', 'It prints the same way as the first time, unless you change something below.', 'Sale igual que la primera vez, a menos que cambies algo abajo.'],
  ['Separador entre produtos', 'Separator between products', 'Separador entre productos'],
  ['Etiquetas de envio (10 x 15) nunca recebem separador.', 'Shipping labels (10 x 15) never get a separator.', 'Las etiquetas de envío (10 x 15) nunca llevan separador.'],
  ['Clique para reimprimir, com ou sem mudanças', 'Click to reprint, with or without changes', 'Haz clic para reimprimir, con o sin cambios'],
  ['versão de teste', 'test build', 'versión de prueba'],
  ['versão', 'version', 'versión'],
  ['Imprimir de novo', 'Print again', 'Imprimir de nuevo'],
  ['Reimprimir', 'Reprint', 'Reimprimir'],
  ['Primeira vez', 'First time', 'Primera vez'],
  ['Quantidade', 'Quantity', 'Cantidad'],
  ['Rolo', 'Roll', 'Rollo'],
  ['rolo', 'roll', 'rollo'],
  ['etiquetas', 'labels', 'etiquetas'],
  ['etiqueta', 'label', 'etiqueta'],
  ['linha', 'row', 'fila'],
  ['separadores', 'separators', 'separadores'],
  ['separador', 'separator', 'separador'],
  ['entre produtos', 'between products', 'entre productos'],
  ['selecionadas', 'selected', 'seleccionadas'],
  ['selecionada', 'selected', 'seleccionada'],
  ['enviadas para', 'sent to', 'enviadas a'],
  ['enviada para', 'sent to', 'enviada a'],
  ['nenhuma impressora escolhida', 'no printer chosen', 'ninguna impresora elegida'],
  ['Esta fila foi impressa às', 'This queue was printed at', 'Esta cola se imprimió a las'],
  ['Limpe a fila para começar outra.', 'Clear the queue to start another one.', 'Vacía la cola para empezar otra.'],
  ['Esta mesma impressão já foi enviada às', 'This same print was already sent at', 'Esta misma impresión ya se envió a las'],
  ['Da primeira vez foi para', 'The first time it went to', 'La primera vez fue a'],
  ['Agora vai para', 'Now it goes to', 'Ahora va a'],
  ['Mudar as 2 colunas juntas', 'Change both columns together', 'Cambiar las 2 columnas juntas'],
  ['Coluna', 'Column', 'Columna'],
  ['Campos da etiqueta', 'Label fields', 'Campos de la etiqueta'],
  ['Abrir outra etiqueta', 'Open another label', 'Abrir otra etiqueta'],
  ['Abrir e descartar', 'Open and discard', 'Abrir y descartar'],
  ['na fila', 'in the queue', 'en la cola'],
  ['agora são', 'now', 'ahora son'],
  ['Mais', 'More', 'Más'],
  ['Digite o IP da impressora (ex.: 192.168.0.50).', 'Type the printer IP (e.g. 192.168.0.50).', 'Escribe la IP de la impresora (ej.: 192.168.0.50).'],
  ['Nome', 'Name', 'Nombre'],
  ['Porta', 'Port', 'Puerto'],
  ['Nada impresso ainda. Cada impressão aparece aqui, com o botão Reimprimir.', 'Nothing printed yet. Each print shows up here, with a Reprint button.', 'Nada impreso todavía. Cada impresión aparece aquí, con el botón Reimprimir.'],
  ['Nenhuma leitura ainda. Cada código bipado aparece aqui, com o resultado.', 'No scans yet. Each scanned code shows up here, with the result.', 'Ninguna lectura todavía. Cada código escaneado aparece aquí, con el resultado.'],
  ['Clique num elemento da etiqueta para editar.', 'Click an element on the label to edit it.', 'Haz clic en un elemento de la etiqueta para editarlo.'],
  ['Desfazer', 'Undo', 'Deshacer'], ['Refazer', 'Redo', 'Rehacer'],
  // abas e topo
  ['Arquivos', 'Files', 'Archivos'], ['Biblioteca', 'Library', 'Biblioteca'], ['Criador', 'Designer', 'Diseñador'],
  ['Estação', 'Station', 'Estación'], ['Histórico', 'History', 'Historial'], ['Configurações', 'Settings', 'Configuración'],
  ['Impressora', 'Printer', 'Impresora'], ['Atualizar lista de impressoras', 'Refresh printer list', 'Actualizar lista de impresoras'],
  // arquivos
  ['Solte aqui seus arquivos de etiqueta', 'Drop your label files here', 'Suelta aquí tus archivos de etiquetas'],
  ['.zpl, .txt, .prn, .zip ou PDF (Mercado Livre, Shopee, Amazon, ERP…)', '.zpl, .txt, .prn, .zip or PDF (marketplaces, ERP…)', '.zpl, .txt, .prn, .zip o PDF (marketplaces, ERP…)'],
  ['Escolher arquivos…', 'Choose files…', 'Elegir archivos…'], ['+ Abrir mais arquivos', '+ Open more files', '+ Abrir más archivos'],
  ['Selecionar:', 'Select:', 'Seleccionar:'], ['Todas', 'All', 'Todas'], ['Nenhuma', 'None', 'Ninguna'], ['Nenhum', 'None', 'Ninguno'],
  ['ex.: 1-5, 8, 10-12', 'e.g. 1-5, 8, 10-12', 'ej.: 1-5, 8, 10-12'], ['Aplicar', 'Apply', 'Aplicar'], ['Fechar todos', 'Close all', 'Cerrar todos'],
  ['Números das etiquetas (de todos os arquivos, na ordem da tela)', 'Label numbers (all files, in screen order)', 'Números de etiquetas (todos los archivos, en orden)'],
  ['Salvar na biblioteca…', 'Save to library…', 'Guardar en biblioteca…'], ['Salvar na biblioteca', 'Save to library', 'Guardar en biblioteca'],
  ['Fechar este arquivo', 'Close this file', 'Cerrar este archivo'], ['sem tamanho no arquivo', 'no size in file', 'sin tamaño en el archivo'],
  ['Escolha o tamanho do rolo no painel ao lado', 'Choose the roll size in the side panel', 'Elige el tamaño del rollo en el panel lateral'],
  ['Separador', 'Separator', 'Separador'], ['carregando…', 'loading…', 'cargando…'], ['não deu para desenhar', 'could not render', 'no se pudo dibujar'],
  ['Nenhuma etiqueta selecionada', 'No labels selected', 'Ninguna etiqueta seleccionada'],
  ['a imprimir por cópia', 'to print per copy', 'a imprimir por copia'], ['selecionada(s)', 'selected', 'seleccionada(s)'],
  ['separador(es)', 'separator(s)', 'separador(es)'], ['Cópias', 'Copies', 'Copias'], ['Salvar ZPL', 'Save ZPL', 'Guardar ZPL'],
  ['Exportar PDF', 'Export PDF', 'Exportar PDF'], ['Imprimir', 'Print', 'Imprimir'], ['Fechar', 'Close', 'Cerrar'],
  ['Não consegui desenhar esta etiqueta.', 'Could not render this label.', 'No se pudo dibujar esta etiqueta.'],
  ['etiquetas em', 'labels in', 'etiquetas en'], ['linhas', 'rows', 'filas'], ['diferente(s)', 'distinct', 'distinta(s)'], ['colunas', 'columns', 'columnas'],
  // painel lateral
  ['Etiqueta', 'Label', 'Etiqueta'], ['Tamanho / rolo', 'Size / roll', 'Tamaño / rollo'],
  ['Usar o do arquivo (automático)', 'Use the file’s size (automatic)', 'Usar el del archivo (automático)'],
  ['Envio – 100 x 150 mm', 'Shipping – 100 x 150 mm', 'Envío – 100 x 150 mm'],
  ['Produto – 2 colunas de 40 x 25 mm', 'Product – 2 columns of 40 x 25 mm', 'Producto – 2 columnas de 40 x 25 mm'],
  ['Produto – 1 coluna de 40 x 25 mm', 'Product – 1 column of 40 x 25 mm', 'Producto – 1 columna de 40 x 25 mm'],
  ['Personalizado…', 'Custom…', 'Personalizado…'], ['Largura total (mm)', 'Total width (mm)', 'Ancho total (mm)'], ['Altura (mm)', 'Height (mm)', 'Alto (mm)'],
  ['Colunas', 'Columns', 'Columnas'],
  ['Usa o tamanho que vem no arquivo. Se não houver, a prévia mostra só a área com conteúdo.', 'Uses the size in the file. If there is none, the preview shows only the area with content.', 'Usa el tamaño del archivo. Si no hay, la vista previa muestra solo el área con contenido.'],
  ['O tamanho vai junto com cada etiqueta (o do arquivo, se existir, continua valendo).', 'The size is sent with each label (the file’s own size, if any, still wins).', 'El tamaño se envía con cada etiqueta (el del archivo, si existe, sigue valiendo).'],
  ['Ajuste de posição', 'Position adjustment', 'Ajuste de posición'], ['Altura: sem ajuste', 'Height: no adjustment', 'Altura: sin ajuste'],
  ['Lado: sem ajuste', 'Side: no adjustment', 'Lado: sin ajuste'], ['Subir 0,5 mm', 'Move up 0.5 mm', 'Subir 0,5 mm'], ['Descer 0,5 mm', 'Move down 0.5 mm', 'Bajar 0,5 mm'],
  ['0,5 mm para a esquerda', '0.5 mm to the left', '0,5 mm a la izquierda'], ['0,5 mm para a direita', '0.5 mm to the right', '0,5 mm a la derecha'],
  ['Zerar ajustes', 'Reset adjustments', 'Restablecer ajustes'], ['Subir', 'Up', 'Subir'], ['Descer', 'Down', 'Bajar'],
  ['mm p/ direita', 'mm right', 'mm a la derecha'], ['mm p/ esquerda', 'mm left', 'mm a la izquierda'],
  ['Separador entre produtos', 'Separator between products', 'Separador entre productos'],
  ['Etiqueta em branco', 'Blank label', 'Etiqueta en blanco'], ['Etiqueta com o nome do próximo', 'Label with the next product’s name', 'Etiqueta con el nombre del siguiente'],
  ['Quando o produto muda, entra uma etiqueta separadora. Os separadores que já vierem no arquivo são trocados.', 'When the product changes, a separator label is added. Separators already in the file are replaced.', 'Cuando cambia el producto, se agrega una etiqueta separadora. Los separadores del archivo se reemplazan.'],
  ['Uma por página, no tamanho da etiqueta', 'One per page, label size', 'Una por página, tamaño de la etiqueta'],
  ['Uma por página, tamanho personalizado', 'One per page, custom size', 'Una por página, tamaño personalizado'],
  ['Várias por folha A4 (com linhas de corte)', 'Several per A4 sheet (with cut lines)', 'Varias por hoja A4 (con líneas de corte)'],
  ['Largura (mm)', 'Width (mm)', 'Ancho (mm)'], ['Ferramentas', 'Tools', 'Herramientas'], ['Imprimir teste', 'Print test', 'Imprimir prueba'],
  ['Avançar etiqueta', 'Feed label', 'Avanzar etiqueta'], ['Calibrar', 'Calibrate', 'Calibrar'],
  ['Calibre sempre que trocar o rolo. Se não funcionar, segure FEED na impressora até a luz piscar.', 'Calibrate whenever you change the roll. If it does not work, hold FEED on the printer until the light blinks.', 'Calibra cada vez que cambies el rollo. Si no funciona, mantén FEED en la impresora hasta que la luz parpadee.'],
  // biblioteca
  ['Buscar por nome ou tag…', 'Search by name or tag…', 'Buscar por nombre o etiqueta…'], ['Importar…', 'Import…', 'Importar…'], ['Exportar…', 'Export…', 'Exportar…'],
  ['Fila para imprimir', 'Print queue', 'Cola de impresión'], ['Limpar fila', 'Clear queue', 'Vaciar cola'], ['Adicionar', 'Add', 'Agregar'],
  ['Excluir da biblioteca', 'Delete from library', 'Eliminar de la biblioteca'], ['Excluir etiqueta', 'Delete label', 'Eliminar etiqueta'], ['Excluir', 'Delete', 'Eliminar'],
  ['Editar nome, tags e textos', 'Edit name, tags and texts', 'Editar nombre, etiquetas y textos'], ['variáveis', 'variables', 'variables'], ['criador', 'designer', 'diseñador'],
  ['Escolha etiquetas ao lado, a quantidade e clique em “Adicionar”.', 'Pick labels, the quantity and click “Add”.', 'Elige etiquetas, la cantidad y haz clic en “Agregar”.'],
  ['linha(s) no rolo atual', 'row(s) on the current roll', 'fila(s) en el rollo actual'], ['etiqueta(s) em', 'label(s) in', 'etiqueta(s) en'],
  ['A biblioteca está vazia.', 'The library is empty.', 'La biblioteca está vacía.'], ['Nada encontrado.', 'Nothing found.', 'Nada encontrado.'],
  ['Valores das variáveis', 'Variable values', 'Valores de las variables'], ['Algumas etiquetas da fila mudam a cada impressão.', 'Some queued labels change on every print.', 'Algunas etiquetas de la cola cambian en cada impresión.'],
  ['Número inicial', 'Start number', 'Número inicial'], ['Dígitos', 'Digits', 'Dígitos'], ['Última impressa:', 'Last printed:', 'Última impresa:'],
  ['Editar etiqueta', 'Edit label', 'Editar etiqueta'], ['Só os textos podem mudar. Códigos de barras, QR codes, posições e imagens continuam iguais.', 'Only texts can change. Barcodes, QR codes, positions and images stay the same.', 'Solo los textos pueden cambiar. Códigos de barras, QR, posiciones e imágenes se mantienen.'],
  ['Nome', 'Name', 'Nombre'], ['Tags (separe por vírgula)', 'Tags (comma separated)', 'Etiquetas (separadas por coma)'], ['Campos da etiqueta', 'Label fields', 'Campos de la etiqueta'],
  ['Salvar como nova', 'Save as new', 'Guardar como nueva'], ['Salvar alterações', 'Save changes', 'Guardar cambios'], ['Cancelar', 'Cancel', 'Cancelar'],
  ['Mantém a original e cria outra com estes textos', 'Keeps the original and creates another one with these texts', 'Mantiene la original y crea otra con estos textos'],
  ['Número do código', 'Barcode number', 'Número del código'], ['Código de barras', 'Barcode', 'Código de barras'], ['Salvar marcadas', 'Save selected', 'Guardar marcadas'],
  ['Tags para todas:', 'Tags for all:', 'Etiquetas para todas:'], ['Nome da etiqueta', 'Label name', 'Nombre de la etiqueta'], ['Marque pelo menos uma etiqueta.', 'Select at least one label.', 'Marca al menos una etiqueta.'],
  ['(colunas já separadas)', '(columns already split)', '(columnas ya separadas)'], ['neste arquivo', 'in this file', 'en este archivo'], ['nas linhas selecionadas', 'in the selected rows', 'en las filas seleccionadas'],
  ['já salva(s)', 'already saved', 'ya guardada(s)'], ['nova(s)', 'new', 'nueva(s)'], ['Aparece', 'Appears', 'Aparece'],
  ['⚠ Já está salva como “', '⚠ Already saved as “', '⚠ Ya está guardada como “'], ['Não há etiquetas para salvar (só separadores?).', 'No labels to save (only separators?).', 'No hay etiquetas para guardar (¿solo separadores?).'],
  ['etiqueta(s) salva(s) na biblioteca.', 'label(s) saved to the library.', 'etiqueta(s) guardada(s) en la biblioteca.'],
  // criador
  ['Nova etiqueta', 'New label', 'Nueva etiqueta'], ['Tamanho', 'Size', 'Tamaño'], ['Colunas no rolo', 'Columns on the roll', 'Columnas en el rollo'],
  ['Distância entre colunas', 'Column pitch', 'Distancia entre columnas'], ['Adicionar', 'Add', 'Agregar'], ['Texto', 'Text', 'Texto'],

  ['Imagem / logo', 'Image / logo', 'Imagen / logo'], ['Lote', 'Batch', 'Lote'], ['Imprimir de planilha…', 'Print from spreadsheet…', 'Imprimir desde planilla…'],
  ['QR code', 'QR code', 'Código QR'], ['Linha', 'Line', 'Línea'], ['Caixa', 'Box', 'Caja'],
  ['Variáveis', 'Variables', 'Variables'], ['Use em textos e códigos:', 'Use in texts and codes:', 'Úsalas en textos y códigos:'], ['hoje', 'today', 'hoy'],
  ['validade', 'expiry', 'vencimiento'], ['número sequencial', 'serial number', 'número secuencial'], ['ou qualquer', 'or any', 'o cualquier'],
  [': preenchido ao imprimir', ': filled in at print time', ': se completa al imprimir'],
  ['Arraste os elementos. Setas movem 0,5 mm (Shift: 5 mm, Alt: 0,1 mm). Shift+clique marca vários para alinhar. Delete apaga.', 'Drag elements. Arrows move 0.5 mm (Shift: 5 mm, Alt: 0.1 mm). Shift+click marks several to align. Delete removes.', 'Arrastra los elementos. Las flechas mueven 0,5 mm (Shift: 5 mm, Alt: 0,1 mm). Shift+clic marca varios para alinear. Supr borra.'],
  ['Quantidade', 'Quantity', 'Cantidad'], ['Valores de teste', 'Test values', 'Valores de prueba'],
  ['A prévia usa estes valores. Na hora de imprimir você confirma ou troca.', 'The preview uses these values. You confirm or change them when printing.', 'La vista previa usa estos valores. Al imprimir los confirmas o cambias.'],
  ['Nenhuma variável livre (como {{lote}}) nesta etiqueta.', 'No free variables (like {{lote}}) in this label.', 'Ninguna variable libre (como {{lote}}) en esta etiqueta.'],
  ['Dicas', 'Tips', 'Consejos'], ['Clique num elemento para editar. Arraste para mover; setas movem 0,5 mm (Shift: 5 mm, Alt: 0,1 mm). Shift+clique marca vários para alinhar.', 'Click an element to edit. Drag to move; arrows move 0.5 mm (Shift: 5 mm, Alt: 0.1 mm). Shift+click marks several to align.', 'Haz clic en un elemento para editarlo. Arrastra para mover; las flechas mueven 0,5 mm (Shift: 5 mm, Alt: 0,1 mm). Shift+clic marca varios para alinear.'],
  ['Altura da letra (mm)', 'Font height (mm)', 'Altura de letra (mm)'], ['Negrito', 'Bold', 'Negrita'], ['Largura do bloco (mm, 0 = livre)', 'Block width (mm, 0 = free)', 'Ancho del bloque (mm, 0 = libre)'],
  ['Linhas', 'Lines', 'Líneas'], ['Alinhamento (com bloco)', 'Alignment (with block)', 'Alineación (con bloque)'], ['Esquerda', 'Left', 'Izquierda'], ['Centro', 'Center', 'Centro'], ['Direita', 'Right', 'Derecha'],
  ['Rotação', 'Rotation', 'Rotación'], ['Tipo', 'Type', 'Tipo'], ['Conteúdo', 'Content', 'Contenido'], ['Largura da barra', 'Bar width', 'Ancho de barra'],
  ['Mostrar número embaixo', 'Show number below', 'Mostrar número debajo'], ['Conteúdo (link, texto…)', 'Content (link, text…)', 'Contenido (enlace, texto…)'],
  ['Tamanho (1 a 10)', 'Size (1 to 10)', 'Tamaño (1 a 10)'], ['Comprimento (mm)', 'Length (mm)', 'Largo (mm)'], ['Espessura (mm)', 'Thickness (mm)', 'Grosor (mm)'],
  ['Direção', 'Direction', 'Dirección'], ['Horizontal', 'Horizontal', 'Horizontal'], ['Vertical', 'Vertical', 'Vertical'], ['Duplicar', 'Duplicate', 'Duplicar'], ['Apagar', 'Delete', 'Borrar'],
  ['Escolher imagem…', 'Choose image…', 'Elegir imagen…'], ['Trocar imagem…', 'Change image…', 'Cambiar imagen…'],
  ['PNG ou JPG. A imagem é ajustada à área abaixo, mantendo a proporção.', 'PNG or JPG. The image fits the area below, keeping proportions.', 'PNG o JPG. La imagen se ajusta al área, manteniendo la proporción.'],
  ['Pontilhar (para fotos e degradês)', 'Dither (for photos and gradients)', 'Tramado (para fotos y degradados)'],
  ['EAN-13 (produto / GTIN)', 'EAN-13 (product / GTIN)', 'EAN-13 (producto / GTIN)'], ['UPC-A (produto importado)', 'UPC-A (imported product)', 'UPC-A (producto importado)'],
  ['EAN-8 (sem prévia na tela)', 'EAN-8 (no on-screen preview)', 'EAN-8 (sin vista previa)'], ['Code 128 (SKU, lote, logística)', 'Code 128 (SKU, batch, logistics)', 'Code 128 (SKU, lote, logística)'],
  ['Code 39 (indústria)', 'Code 39 (industry)', 'Code 39 (industria)'], ['ITF / 2 de 5 (caixa, ITF-14)', 'ITF / 2 of 5 (case, ITF-14)', 'ITF / 2 de 5 (caja, ITF-14)'],
  ['DataMatrix (peças pequenas)', 'DataMatrix (small parts)', 'DataMatrix (piezas pequeñas)'], ['PDF417 (documentos)', 'PDF417 (documents)', 'PDF417 (documentos)'],
  ['Esta etiqueta usa', 'This label uses', 'Esta etiqueta usa'], ['numeração sequencial', 'serial numbering', 'numeración secuencial'],
  ['Preencha os valores desta impressão.', 'Fill in the values for this print.', 'Completa los valores de esta impresión.'],
  ['Quantidade de etiquetas', 'Number of labels', 'Cantidad de etiquetas'], ['Vai de', 'From', 'De'], ['até', 'to', 'a'],
  ['Atualize a etiqueta que você abriu ou salve uma nova.', 'Update the label you opened or save a new one.', 'Actualiza la etiqueta abierta o guarda una nueva.'],
  ['Dê um nome e tags para achar depois.', 'Give it a name and tags to find it later.', 'Dale un nombre y etiquetas para encontrarla después.'], ['Atualizar etiqueta', 'Update label', 'Actualizar etiqueta'],
  ['Nova etiqueta', 'New label', 'Nueva etiqueta'], ['Descartar', 'Discard', 'Descartar'],
  ['Descartar a etiqueta atual? O que não foi salvo na biblioteca será perdido.', 'Discard the current label? Anything not saved to the library will be lost.', '¿Descartar la etiqueta actual? Lo que no se guardó se perderá.'],
  ['A etiqueta está vazia.', 'The label is empty.', 'La etiqueta está vacía.'], ['Imprimir de planilha', 'Print from spreadsheet', 'Imprimir desde planilla'],
  ['Quantidade de cada linha (coluna)', 'Quantity per row (column)', 'Cantidad por fila (columna)'], ['Sem coluna de quantidade, sai 1 etiqueta por linha.', 'Without a quantity column, 1 label per row.', 'Sin columna de cantidad, sale 1 etiqueta por fila.'],
  ['Nº sequencial começa em', 'Serial number starts at', 'Nº secuencial empieza en'], ['Ligue cada variável da etiqueta a uma coluna.', 'Link each label variable to a column.', 'Vincula cada variable a una columna.'],
  ['Monte a etiqueta primeiro (use variáveis como {{sku}} e {{nome}}).', 'Design the label first (use variables like {{sku}} and {{nome}}).', 'Diseña la etiqueta primero (usa variables como {{sku}} y {{nome}}).'],
  ['Não consegui abrir essa imagem.', 'Could not open that image.', 'No se pudo abrir esa imagen.'],
  // estação
  ['Modo estação', 'Station mode', 'Modo estación'], ['Bipe o código de barras, o SKU ou digite o nome da etiqueta e aperte Enter.', 'Scan the barcode or SKU, or type the label name and press Enter.', 'Escanea el código de barras o SKU, o escribe el nombre y presiona Enter.'],
  ['⛶ Tela cheia', '⛶ Full screen', '⛶ Pantalla completa'], ['Bipe ou digite o código…', 'Scan or type the code…', 'Escanea o escribe el código…'],
  ['Quantidade por leitura', 'Quantity per scan', 'Cantidad por lectura'], ['Últimas leituras', 'Recent scans', 'Últimas lecturas'], ['Não encontrada', 'Not found', 'No encontrada'],
  ['precisa de:', 'needs:', 'necesita:'], ['Erro ao imprimir', 'Print error', 'Error al imprimir'],
  // configurações
  ['Impressoras de rede', 'Network printers', 'Impresoras de red'], ['Impressoras ligadas por cabo de rede ou Wi-Fi recebem as etiquetas direto pelo IP (porta 9100), sem instalar driver.', 'Printers on Ethernet or Wi-Fi receive labels directly by IP (port 9100), no driver needed.', 'Las impresoras en red reciben etiquetas por IP (puerto 9100), sin instalar driver.'],
  ['Nome (ex.: Expedição)', 'Name (e.g. Shipping)', 'Nombre (ej.: Despacho)'], ['IP (ex.: 192.168.0.50)', 'IP (e.g. 192.168.0.50)', 'IP (ej.: 192.168.0.50)'], ['Testar conexão', 'Test connection', 'Probar conexión'],
  ['Atualizar agora', 'Update now', 'Actualizar ahora'],
  ['Depois', 'Later', 'Después'],
  ['Atualizações', 'Updates', 'Actualizaciones'],
  ['Procurar versões novas ao abrir', 'Check for new versions on start', 'Buscar versiones nuevas al abrir'],
  ['Procurar agora', 'Check now', 'Buscar ahora'],
  ['Cada versão é assinada: o app só instala o que veio da OficinaZPL. Nenhum dado seu ou das etiquetas é enviado. A atualização nunca acontece no meio de uma impressão.', 'Every version is signed: the app only installs what came from OficinaZPL. None of your data or labels is sent. Updates never happen in the middle of a print.', 'Cada versión está firmada: la app solo instala lo que vino de OficinaZPL. No se envía ningún dato tuyo ni de las etiquetas. La actualización nunca ocurre en medio de una impresión.'],
  ['Versão instalada:', 'Installed version:', 'Versión instalada:'],
  ['Versão nova disponível:', 'New version available:', 'Nueva versión disponible:'],
  ['Baixando atualização…', 'Downloading update…', 'Descargando actualización…'],
  ['Instalando… o app vai fechar e abrir de novo sozinho.', 'Installing… the app will close and reopen by itself.', 'Instalando… la app se cerrará y se abrirá de nuevo sola.'],
  ['A atualização não foi instalada.', 'The update was not installed.', 'La actualización no se instaló.'],
  ['Procurando…', 'Checking…', 'Buscando…'],
  ['Você já está na versão mais nova.', 'You already have the latest version.', 'Ya tienes la versión más reciente.'],
  ['Alinhar na etiqueta:', 'Align on the label:', 'Alinear en la etiqueta:'],
  ['Alinhar os selecionados:', 'Align the selected ones:', 'Alinear los seleccionados:'],
  ['Shift+clique em outro elemento para alinhar entre eles.', 'Shift+click another element to align them to each other.', 'Shift+clic en otro elemento para alinearlos entre sí.'],
  ['Alinhar à esquerda', 'Align left', 'Alinear a la izquierda'], ['Centralizar na horizontal', 'Center horizontally', 'Centrar en horizontal'],
  ['Alinhar à direita', 'Align right', 'Alinear a la derecha'], ['Alinhar em cima', 'Align top', 'Alinear arriba'],
  ['Centralizar na vertical', 'Center vertically', 'Centrar en vertical'], ['Alinhar embaixo', 'Align bottom', 'Alinear abajo'],
  ['Enter quebra a linha.', 'Enter starts a new line.', 'Enter empieza una línea nueva.'], ['Enter quebra a linha', 'Enter starts a new line', 'Enter empieza una línea nueva'],
  ['Escolha o que cada impressora recebe. A maioria das térmicas entende ZPL. Algumas baratas só entendem TSPL ou EPL: nesse caso a OficinaZPL converte cada etiqueta em imagem antes de enviar.', 'Choose what each printer receives. Most thermal printers understand ZPL. Some cheap ones only understand TSPL or EPL: then OficinaZPL turns each label into an image before sending.', 'Elige qué recibe cada impresora. La mayoría de las térmicas entiende ZPL. Algunas económicas solo entienden TSPL o EPL: en ese caso OficinaZPL convierte cada etiqueta en imagen antes de enviarla.'],
  ['PDF / driver do sistema (qualquer impressora instalada)', 'PDF / system driver (any installed printer)', 'PDF / controlador del sistema (cualquier impresora instalada)'],
  ['Cada etiqueta vai como uma página do tamanho dela, pelo driver instalado no computador. O tamanho do papel e o espaço entre etiquetas são os do driver: confira se estão iguais ao rolo. Não serve para impressoras de rede por IP.', 'Each label goes as a page of its own size, through the driver installed on the computer. Paper size and label gap come from the driver: check they match the roll. Not available for IP network printers.', 'Cada etiqueta va como una página de su tamaño, por el controlador instalado en la computadora. El tamaño del papel y el espacio entre etiquetas son los del controlador: verifica que coincidan con el rollo. No sirve para impresoras de red por IP.'],
  ['A pasta já tem arquivos', 'The folder already has files', 'La carpeta ya tiene archivos'],
  ['arquivo(s) de etiqueta já estão nesta pasta. O que fazer com eles?', 'label file(s) are already in this folder. What should happen to them?', 'archivo(s) de etiqueta ya están en esta carpeta. ¿Qué hacer con ellos?'],
  ['"Deixar de lado" move para a subpasta "ignorados", sem imprimir e sem apagar. Só os arquivos que chegarem depois serão impressos.', '"Set aside" moves them to the "ignorados" subfolder, without printing or deleting. Only files that arrive later will be printed.', '"Dejar de lado" los mueve a la subcarpeta "ignorados", sin imprimir ni borrar. Solo se imprimirán los archivos que lleguen después.'],
  ['Deixar de lado', 'Set aside', 'Dejar de lado'], ['Imprimir agora', 'Print now', 'Imprimir ahora'],
  ['PDFs dentro de um .zip (lista de separação, DANFE)', 'PDFs inside a .zip (picking list, invoice)', 'PDFs dentro de un .zip (lista de separación, factura)'],
  ['As etiquetas vão para a impressora de etiquetas. Os PDFs que vierem junto no .zip podem sair numa impressora comum, pelo driver.', 'Labels go to the label printer. PDFs that come in the same .zip can print on a regular printer, through its driver.', 'Las etiquetas van a la impresora de etiquetas. Los PDF que vengan en el mismo .zip pueden salir en una impresora común, por su controlador.'],
  ['Ignorar os PDFs', 'Ignore the PDFs', 'Ignorar los PDF'], ['Imprimir em', 'Print on', 'Imprimir en'],
  ['Gerando PDF…', 'Creating PDF…', 'Generando PDF…'],
  ['Cópia de segurança', 'Backup', 'Copia de seguridad'],
  ['A biblioteca é copiada sozinha uma vez por dia e as cópias dos últimos 30 dias ficam guardadas. Se o arquivo se estragar (queda de energia, disco cheio), o app recupera da cópia mais recente ao abrir.', 'The library is copied automatically once a day and the last 30 days of copies are kept. If the file gets damaged (power cut, full disk), the app restores the latest copy when it opens.', 'La biblioteca se copia sola una vez al día y se guardan las copias de los últimos 30 días. Si el archivo se daña (corte de luz, disco lleno), la app recupera la copia más reciente al abrir.'],
  ['Restaurar uma cópia…', 'Restore a copy…', 'Restaurar una copia…'],
  ['Abrir pasta das cópias', 'Open backups folder', 'Abrir carpeta de copias'],
  ['Para não perder nada se o computador quebrar, use também "Exportar…" na Biblioteca e guarde o arquivo num pen drive ou na nuvem.', 'To be safe if the computer breaks, also use "Export…" in the Library and keep the file on a USB drive or in the cloud.', 'Para no perder nada si la computadora se rompe, usa también "Exportar…" en la Biblioteca y guarda el archivo en un pendrive o en la nube.'],
  ['cópia(s) guardada(s). Última:', 'copies kept. Latest:', 'copia(s) guardada(s). Última:'],
  ['Nenhuma cópia ainda. A primeira é feita quando houver etiquetas na biblioteca.', 'No copies yet. The first one is made once the library has labels.', 'Aún no hay copias. La primera se hace cuando haya etiquetas en la biblioteca.'],
  ['Nenhuma cadastrada.', 'None added.', 'Ninguna registrada.'], ['Remover', 'Remove', 'Quitar'], ['Remover impressora', 'Remove printer', 'Quitar impresora'], ['Remover a impressora de rede', 'Remove the network printer', 'Quitar la impresora de red'],
  ['Linguagem da impressora', 'Printer language', 'Lenguaje de la impresora'], ['Linguagem', 'Language', 'Lenguaje'],
  ['A maioria das térmicas entende ZPL. Algumas baratas só entendem TSPL ou EPL: nesse caso a OficinaZPL converte cada etiqueta em imagem antes de enviar.', 'Most thermal printers understand ZPL. Some cheap ones only speak TSPL or EPL: OficinaZPL then converts each label to an image before sending.', 'La mayoría entiende ZPL. Algunas económicas solo TSPL o EPL: OficinaZPL convierte cada etiqueta en imagen antes de enviar.'],
  ['ZPL (Zebra, Elgin L42, maioria)', 'ZPL (Zebra, Elgin L42, most)', 'ZPL (Zebra, Elgin L42, mayoría)'], ['TSPL (TSC e muitas térmicas chinesas)', 'TSPL (TSC and many Chinese printers)', 'TSPL (TSC y muchas chinas)'],
  ['EPL (Zebra antigas, como LP2844)', 'EPL (older Zebras, like LP2844)', 'EPL (Zebra antiguas, como LP2844)'], ['Espaço entre etiquetas (mm)', 'Gap between labels (mm)', 'Espacio entre etiquetas (mm)'],
  ['Inverter preto/branco', 'Invert black/white', 'Invertir negro/blanco'], ['Se sair "em negativo" (fundo preto), marque "Inverter".', 'If it prints as a negative (black background), check "Invert".', 'Si sale en negativo (fondo negro), marca "Invertir".'],
  ['Salvar', 'Save', 'Guardar'], ['Linguagem salva.', 'Language saved.', 'Lenguaje guardado.'], ['Pasta monitorada', 'Watched folder', 'Carpeta vigilada'],
  ['Todo arquivo .zpl, .txt, .prn ou .zip salvo nesta pasta (pelo ERP ou outro sistema) é impresso sozinho, com o tamanho, ajustes e separadores do painel ao lado. Depois vai para a subpasta "impressos" (ou "com-erro").', 'Every .zpl, .txt, .prn or .zip saved in this folder (by your ERP or another system) is printed automatically, with the size, adjustments and separators from the side panel. Then it moves to the "impressos" (or "com-erro") subfolder.', 'Todo .zpl, .txt, .prn o .zip guardado en esta carpeta (por el ERP u otro sistema) se imprime solo, con el tamaño, ajustes y separadores del panel. Luego pasa a la subcarpeta "impressos" (o "com-erro").'],
  ['Nenhuma pasta escolhida', 'No folder chosen', 'Ninguna carpeta elegida'], ['Escolher…', 'Choose…', 'Elegir…'], ['Monitorar esta pasta', 'Watch this folder', 'Vigilar esta carpeta'],
  ['Servidor na rede local', 'Local network server', 'Servidor en la red local'],
  ['Celulares, tablets e outros computadores da mesma rede abrem um endereço no navegador e imprimem etiquetas da biblioteca por este computador, sem instalar nada.', 'Phones, tablets and other computers on the same network open an address in the browser and print library labels through this computer, with nothing to install.', 'Celulares, tablets y otras computadoras de la red abren una dirección en el navegador e imprimen etiquetas por esta computadora, sin instalar nada.'],
  ['Porta', 'Port', 'Puerto'], ['PIN de acesso (4 a 8 números, opcional)', 'Access PIN (4 to 8 digits, optional)', 'PIN de acceso (4 a 8 números, opcional)'], ['Ligar servidor', 'Turn on server', 'Encender servidor'],
  ['Na primeira vez o sistema pode pedir para permitir conexões. A conexão não é criptografada: use só em rede de confiança e com PIN.', 'The system may ask to allow connections the first time. The connection is not encrypted: use only on a trusted network, with a PIN.', 'La primera vez el sistema puede pedir permitir conexiones. La conexión no está cifrada: úsala solo en una red de confianza y con PIN.'],
  ['Abra no celular ou em outro computador:', 'Open on a phone or another computer:', 'Abre en el celular u otra computadora:'], ['Será pedido o PIN.', 'The PIN will be requested.', 'Se pedirá el PIN.'], ['Idioma', 'Language', 'Idioma'],
  // PDF
  ['Converter PDF para etiqueta térmica', 'Convert PDF to thermal label', 'Convertir PDF a etiqueta térmica'],
  ['página(s). Confira os recortes (numerados) antes de converter.', 'page(s). Check the (numbered) crops before converting.', 'página(s). Revisa los recortes (numerados) antes de convertir.'],
  ['Tamanho da etiqueta', 'Label size', 'Tamaño de la etiqueta'], ['Envio 100 x 150 mm (10 x 15)', 'Shipping 100 x 150 mm (4 x 6 in)', 'Envío 100 x 150 mm (10 x 15)'],
  ['Largura x altura (mm)', 'Width x height (mm)', 'Ancho x alto (mm)'], ['Recorte', 'Crop', 'Recorte'],
  ['Encontrar as etiquetas automaticamente', 'Find labels automatically', 'Encontrar etiquetas automáticamente'], ['Página inteira = 1 etiqueta', 'Whole page = 1 label', 'Página entera = 1 etiqueta'],
  ['2 por folha (uma em cima da outra)', '2 per sheet (stacked)', '2 por hoja (una sobre otra)'], ['2 por folha (lado a lado)', '2 per sheet (side by side)', '2 por hoja (lado a lado)'],
  ['4 por folha (2 x 2)', '4 per sheet (2 x 2)', '4 por hoja (2 x 2)'], ['Girar para caber melhor', 'Rotate to fit better', 'Girar para que quepa mejor'],
  ['Pontilhar fotos/logos (deixe desligado para códigos de barras)', 'Dither photos/logos (leave off for barcodes)', 'Tramar fotos/logos (apagado para códigos de barras)'],
  ['desenhando páginas…', 'rendering pages…', 'dibujando páginas…'], ['desenhando…', 'rendering…', 'dibujando…'], ['Converter', 'Convert', 'Convertir'], ['Convertendo…', 'Converting…', 'Convirtiendo…'],
  ['etiqueta(s) serão criadas', 'label(s) will be created', 'etiqueta(s) serán creadas'], ['Página', 'Page', 'Página'], ['Não consegui abrir', 'Could not open', 'No se pudo abrir'], ['Erro ao converter:', 'Conversion error:', 'Error al convertir:'],
  // histórico
  ['Últimas impressões (até 200)', 'Recent prints (up to 200)', 'Últimas impresiones (hasta 200)'], ['Limpar histórico', 'Clear history', 'Borrar historial'], ['Reimprimir', 'Reprint', 'Reimprimir'],
  ['Nada impresso ainda.', 'Nothing printed yet.', 'Nada impreso todavía.'], ['Hoje', 'Today', 'Hoy'], ['Ontem', 'Yesterday', 'Ayer'], ['Apagar', 'Delete', 'Borrar'],
  ['Apagar todo o histórico? As etiquetas já impressas não são afetadas, mas não dá mais para reimprimir por aqui.', 'Delete all history? Printed labels are not affected, but you will not be able to reprint from here.', '¿Borrar todo el historial? Las etiquetas impresas no se afectan, pero ya no podrás reimprimir desde aquí.'],
  // mensagens do app (trechos)
  ['arquivo(s) aberto(s).', 'file(s) opened.', 'archivo(s) abierto(s).'], ['Não entrou:', 'Not added:', 'No se agregó:'], ['não tem etiquetas ZPL', 'has no ZPL labels', 'no tiene etiquetas ZPL'],
  ['etiqueta(s) enviada(s) para', 'label(s) sent to', 'etiqueta(s) enviada(s) a'], ['enviadas para', 'sent to', 'enviadas a'], ['escolha uma impressora', 'choose a printer', 'elige una impresora'],
  ['selecione pelo menos uma etiqueta', 'select at least one label', 'selecciona al menos una etiqueta'], ['PDF salvo:', 'PDF saved:', 'PDF guardado:'], ['Arquivo salvo:', 'File saved:', 'Archivo guardado:'],
  ['foi excluída da biblioteca.', 'was deleted from the library.', 'fue eliminada de la biblioteca.'], ['esta etiqueta já está salva como', 'this label is already saved as', 'esta etiqueta ya está guardada como'],
  ['Salva na biblioteca como', 'Saved to the library as', 'Guardada en la biblioteca como'], ['Nova etiqueta salva:', 'New label saved:', 'Nueva etiqueta guardada:'], ['Etiqueta atualizada.', 'Label updated.', 'Etiqueta actualizada.'],
  ['A impressora respondeu.', 'The printer responded.', 'La impresora respondió.'], ['Pasta monitorada desligada.', 'Watched folder turned off.', 'Carpeta vigilada apagada.'], ['Monitorando', 'Watching', 'Vigilando'],
  ['Servidor ligado na porta', 'Server on at port', 'Servidor encendido en el puerto'], ['Servidor na rede desligado.', 'Network server turned off.', 'Servidor de red apagado.'],
  ['nenhuma etiqueta da biblioteca tem o código', 'no library label has the code', 'ninguna etiqueta de la biblioteca tiene el código'],
  ['etiqueta(s) criada(s) a partir do PDF, em', 'label(s) created from the PDF, at', 'etiqueta(s) creada(s) desde el PDF, en'], ['falta o valor de', 'missing value for', 'falta el valor de'],
  ['dígito verificador errado (o certo é', 'wrong check digit (correct is', 'dígito verificador incorrecto (el correcto es'], ['aceita só números', 'accepts digits only', 'acepta solo números'],
  ['enviado para', 'sent to', 'enviado a'], ['Teste', 'Test', 'Prueba'], ['Avanço', 'Feed', 'Avance'], ['Calibração', 'Calibration', 'Calibración'],
  ['Impressora de rede', 'Network printer', 'Impresora de red'], ['cadastrada.', 'added.', 'registrada.'], ['removida.', 'removed.', 'eliminada.'],
  ['nada respondeu em', 'nothing responded at', 'nada respondió en'], ['não consegui conectar em', 'could not connect to', 'no se pudo conectar a'],
  ['linha(s) do rolo', 'roll row(s)', 'fila(s) del rollo'], ['linha(s) enviadas para', 'row(s) sent to', 'fila(s) enviadas a'], ['em', 'in', 'en'],
];

let lang = 'pt-BR';
const exact = new Map();
let phrases = [];

export function t(s) {
  if (lang === 'pt-BR' || !s) return s;
  return translate(String(s));
}

function translate(s) {
  const trimmed = s.trim();
  if (!trimmed) return s;
  const hit = exact.get(trimmed);
  if (hit !== undefined) return s.replace(trimmed, hit);
  // trechos (para frases montadas com números e nomes)
  let out = s;
  for (const [re, rep] of phrases) out = out.replace(re, rep);
  return out;
}

function translateNode(node) {
  if (node.nodeType === Node.TEXT_NODE) {
    const p = node.parentNode;
    if (p && (p.nodeName === 'SCRIPT' || p.nodeName === 'STYLE' || p.nodeName === 'CODE' || p.isContentEditable)) return;
    const nv = translate(node.nodeValue);
    if (nv !== node.nodeValue) node.nodeValue = nv;
    return;
  }
  if (node.nodeType !== Node.ELEMENT_NODE) return;
  for (const attr of ['placeholder', 'title', 'aria-label']) {
    const v = node.getAttribute(attr);
    if (v) { const nv = translate(v); if (nv !== v) node.setAttribute(attr, nv); }
  }
  for (const child of node.childNodes) translateNode(child);
}

const esc = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

export function initI18n(l) {
  lang = l || 'pt-BR';
  document.documentElement.lang = lang;
  if (lang === 'pt-BR') return;
  const col = lang === 'es' ? 2 : 1;
  for (const row of T) exact.set(row[0], row[col]);
  // trechos: mais longos primeiro, com limite de palavra
  phrases = T.filter((r) => r[0].length >= 4 && r[0] !== r[col])
    .sort((a, b) => b[0].length - a[0].length)
    .map((r) => [new RegExp('(^|[^\\p{L}])' + esc(r[0]) + '(?![\\p{L}])', 'gu'), '$1' + r[col].replace(/\$/g, '$$$$')]);
  translateNode(document.body);
  new MutationObserver((muts) => {
    for (const m of muts) {
      if (m.type === 'characterData') translateNode(m.target);
      else if (m.type === 'attributes') translateNode(m.target);
      else m.addedNodes.forEach(translateNode);
    }
  }).observe(document.body, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ['placeholder', 'title'] });
}
