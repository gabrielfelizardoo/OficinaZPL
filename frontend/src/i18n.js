// Tradução da interface (português → inglês / espanhol).
// Um observador traduz os textos assim que aparecem na tela, inclusive mensagens vindas do app.
// Para acrescentar ou corrigir uma tradução, edite a tabela abaixo: [português, inglês, espanhol].
const T = [
  // Pastas da biblioteca
  ['Pastas', 'Folders', 'Carpetas'], ['+ Nova pasta', '+ New folder', '+ Carpeta nueva'], ['Nova pasta', 'New folder', 'Carpeta nueva'], ['Nova subpasta', 'New subfolder', 'Subcarpeta nueva'],
  ['Nova pasta (dentro da pasta aberta)', 'New folder (inside the open folder)', 'Carpeta nueva (dentro de la carpeta abierta)'],
  ['Renomear pasta', 'Rename folder', 'Renombrar carpeta'], ['Apagar pasta', 'Delete folder', 'Borrar carpeta'], ['Apagar a pasta', 'Delete the folder', '¿Borrar la carpeta'],
  ['As etiquetas dela não são apagadas: vão para', 'Its labels are not deleted: they go to', 'Sus etiquetas no se borran: van a'],
  ['Todas as etiquetas', 'All labels', 'Todas las etiquetas'], ['Sem pasta', 'No folder', 'Sin carpeta'], ['“Sem pasta”', '“No folder”', '“Sin carpeta”'],
  ['Nome da pasta', 'Folder name', 'Nombre de la carpeta'], ['Criar', 'Create', 'Crear'], ['Renomear', 'Rename', 'Renombrar'], ['Dentro de', 'Inside', 'Dentro de'],
  ['Abrir pasta', 'Expand folder', 'Abrir carpeta'], ['Fechar pasta', 'Collapse folder', 'Cerrar carpeta'], ['foi para', 'moved to', 'pasó a'], ['Pasta', 'Folder', 'Carpeta'],
  ['Arraste uma etiqueta até uma pasta para guardá-la ali.', 'Drag a label onto a folder to keep it there.', 'Arrastra una etiqueta a una carpeta para guardarla ahí.'],
  ['Esta pasta está vazia.', 'This folder is empty.', 'Esta carpeta está vacía.'],
  ['Arraste etiquetas até ela, ou escolha a pasta na janela de editar (lápis).', 'Drag labels onto it, or pick the folder in the edit window (pencil).', 'Arrastra etiquetas hasta ella o elige la carpeta en la ventana de edición (lápiz).'],
  ['Pasta criada.', 'Folder created.', 'Carpeta creada.'], ['Pasta renomeada.', 'Folder renamed.', 'Carpeta renombrada.'], ['Pasta apagada.', 'Folder deleted.', 'Carpeta borrada.'],
  ['As etiquetas dela', 'Its labels', 'Sus etiquetas'], ['foram para a pasta de cima; nenhuma foi apagada.', 'went to the parent folder; none was deleted.', 'pasaron a la carpeta de arriba; ninguna se borró.'],
  ['dê um nome para a pasta', 'give the folder a name', 'ponle un nombre a la carpeta'], ['o nome da pasta não pode ter “/”', 'the folder name cannot contain “/”', 'el nombre de la carpeta no puede tener “/”'],
  ['o nome da pasta é comprido demais', 'the folder name is too long', 'el nombre de la carpeta es demasiado largo'], ['já existe uma pasta com esse nome aqui', 'there is already a folder with that name here', 'ya existe una carpeta con ese nombre aquí'],
  ['Abrir no Criador', 'Open in Designer', 'Abrir en el Creador'],
  ['Troque o nome e as tags. Para mudar textos, códigos ou posições, abra no Criador.', 'Change the name and tags. To change texts, codes or positions, open it in the Designer.', 'Cambia el nombre y las etiquetas. Para cambiar textos, códigos o posiciones, ábrela en el Creador.'],
  ['Fechar etiqueta', 'Close label', 'Cerrar etiqueta'], ['Fechar sem salvar', 'Close without saving', 'Cerrar sin guardar'],
  ['Fecha esta etiqueta e volta para a Biblioteca', 'Closes this label and goes back to the Library', 'Cierra esta etiqueta y vuelve a la Biblioteca'],
  ['tem mudanças que não foram salvas na biblioteca. Fechar e perder essas mudanças?', 'has changes not saved to the library. Close and lose them?', 'tiene cambios sin guardar en la biblioteca. ¿Cerrar y perderlos?'],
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
  ['Não seguro (http)', 'Not secure (http)', 'No seguro (http)'],
  ['Este site não usa https: alguém na mesma rede pode se passar por ele.', 'This site does not use https: someone on the same network could pretend to be it.', 'Este sitio no usa https: alguien en la misma red podría hacerse pasar por él.'],
  ['pode imprimir por aqui.', 'can print through here.', 'puede imprimir por aquí.'],
  ['Remover site', 'Remove site', 'Quitar sitio'],
  ['Desligada.', 'Off.', 'Apagada.'],
  // Modo Browser Print
  ['Modo Browser Print', 'Browser Print mode', 'Modo Browser Print'],
  ['Sites feitos para o Zebra Browser Print (como alguns painéis de marketplace) passam a imprimir por aqui, em qualquer impressora, com os ajustes do app. Não use junto com o Zebra Browser Print instalado: os dois disputam as mesmas portas.', 'Websites made for Zebra Browser Print (such as some marketplace dashboards) print through here instead, on any printer, with the app\'s adjustments. Don\'t use it while Zebra Browser Print is installed: both need the same ports.', 'Los sitios hechos para Zebra Browser Print (como algunos paneles de marketplace) imprimen por aquí, en cualquier impresora, con los ajustes de la app. No lo uses junto con Zebra Browser Print instalado: ambos usan los mismos puertos.'],
  ['Responder como o Browser Print', 'Answer as Browser Print', 'Responder como Browser Print'],
  ['Liberar no navegador…', 'Allow in the browser…', 'Permitir en el navegador…'],
  ['Faça uma vez em cada navegador: abre uma página do OficinaZPL; se o navegador avisar que a conexão não é particular, clique em Avançado e depois em continuar. Os sites ainda pedem permissão na primeira vez, como na integração acima.', 'Do this once in each browser: it opens an OficinaZPL page; if the browser warns that the connection is not private, click Advanced and then continue. Websites still ask for permission the first time, as in the integration above.', 'Hazlo una vez en cada navegador: abre una página de OficinaZPL; si el navegador avisa que la conexión no es privada, haz clic en Avanzado y luego en continuar. Los sitios igual piden permiso la primera vez, como en la integración de arriba.'],
  ['Zebra e Browser Print são marcas da Zebra Technologies. O OficinaZPL é um projeto independente, sem ligação com a Zebra.', 'Zebra and Browser Print are trademarks of Zebra Technologies. OficinaZPL is an independent project, not affiliated with Zebra.', 'Zebra y Browser Print son marcas de Zebra Technologies. OficinaZPL es un proyecto independiente, sin relación con Zebra.'],
  ['Ligado nas portas 9100 e 9101. Só este computador alcança esses endereços.', 'On at ports 9100 and 9101. Only this computer can reach these addresses.', 'Encendido en los puertos 9100 y 9101. Solo esta computadora llega a esas direcciones.'],
  ['Desligado.', 'Off.', 'Apagado.'],
  ['O que os sites pediram:', 'What websites asked for:', 'Lo que pidieron los sitios:'],
  ['Nenhum pedido ainda. Abra o site e mande imprimir: cada pedido aparece aqui.', 'No requests yet. Open the website and print: each request shows up here.', 'Ningún pedido todavía. Abre el sitio y manda imprimir: cada pedido aparece aquí.'],
  ['Modo Browser Print desligado.', 'Browser Print mode turned off.', 'Modo Browser Print apagado.'],
  ['Modo Browser Print ligado. Agora clique em Liberar no navegador.', 'Browser Print mode on. Now click Allow in the browser.', 'Modo Browser Print encendido. Ahora haz clic en Permitir en el navegador.'],
  ['já está em uso por outro programa, talvez o Zebra Browser Print. Feche esse programa e ligue de novo.', 'is already used by another program, maybe Zebra Browser Print. Close that program and turn this on again.', 'ya está en uso por otro programa, quizás Zebra Browser Print. Cierra ese programa y vuelve a encenderlo.'],
  ['Programa do computador', 'Program on this computer', 'Programa de la computadora'],
  ['Pediu a lista de impressoras', 'Asked for the printer list', 'Pidió la lista de impresoras'],
  ['Pediu a impressora padrão: nenhuma escolhida no OficinaZPL.', 'Asked for the default printer: none chosen in OficinaZPL.', 'Pidió la impresora predeterminada: ninguna elegida en OficinaZPL.'],
  ['Pediu a impressora padrão:', 'Asked for the default printer:', 'Pidió la impresora predeterminada:'],
  ['Pediu a versão do programa.', 'Asked for the program version.', 'Pidió la versión del programa.'],
  ['Imprimiu:', 'Printed:', 'Imprimió:'],
  ['Falhou ao imprimir:', 'Printing failed:', 'Falló al imprimir:'],
  ['Perguntou o estado da impressora (~HQES): o OficinaZPL respondeu "pronta".', 'Asked for the printer status (~HQES): OficinaZPL answered "ready".', 'Preguntó el estado de la impresora (~HQES): OficinaZPL respondió "lista".'],
  ['Perguntou o estado da impressora (~HS): o OficinaZPL respondeu "pronta".', 'Asked for the printer status (~HS): OficinaZPL answered "ready".', 'Preguntó el estado de la impresora (~HS): OficinaZPL respondió "lista".'],
  ['Perguntou a configuração da impressora', 'Asked for the printer settings', 'Preguntó la configuración de la impresora'],
  ['Site sem permissão para imprimir: o pedido foi recusado.', 'Website without permission to print: the request was refused.', 'Sitio sin permiso para imprimir: el pedido fue rechazado.'],
  ['Pediu para imprimir um arquivo por endereço (url), que o OficinaZPL ainda não aceita.', 'Asked to print a file by address (url), which OficinaZPL doesn\'t support yet.', 'Pidió imprimir un archivo por dirección (url), que OficinaZPL todavía no acepta.'],
  ['Mandou um pedido de impressão sem conteúdo.', 'Sent a print request with no content.', 'Mandó un pedido de impresión sin contenido.'],
  ['Mandou um pedido de impressão em formato desconhecido.', 'Sent a print request in an unknown format.', 'Mandó un pedido de impresión en un formato desconocido.'],
  ['Mandou um pedido sem etiqueta que o OficinaZPL não reconhece. Nada foi impresso.', 'Sent a request without a label that OficinaZPL doesn\'t recognize. Nothing was printed.', 'Mandó un pedido sin etiqueta que OficinaZPL no reconoce. No se imprimió nada.'],
  ['que o OficinaZPL não repassa. Nada foi impresso.', 'which OficinaZPL doesn\'t pass on. Nothing was printed.', 'que OficinaZPL no reenvía. No se imprimió nada.'],
  ['Mandou o comando', 'Sent the command', 'Mandó el comando'],
  ['Mandou um comando de configuração que o OficinaZPL não entendeu.', 'Sent a settings command OficinaZPL didn\'t understand.', 'Mandó un comando de configuración que OficinaZPL no entendió.'],
  ['que o OficinaZPL ainda não conhece.', 'which OficinaZPL doesn\'t know yet.', 'que OficinaZPL todavía no conoce.'],
  ['o OficinaZPL só tem impressoras.', 'OficinaZPL only has printers.', 'OficinaZPL solo tiene impresoras.'],
  ['Pediu um aparelho padrão do tipo', 'Asked for a default device of type', 'Pidió un dispositivo predeterminado del tipo'],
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
  ['a imprimir por cópia', 'to print per copy', 'a imprimir por copia'], 
  ['separador(es)', 'separator(s)', 'separador(es)'], ['Cópias', 'Copies', 'Copias'], ['Salvar ZPL', 'Save ZPL', 'Guardar ZPL'],
  ['Exportar PDF', 'Export PDF', 'Exportar PDF'], ['Imprimir', 'Print', 'Imprimir'], ['Fechar', 'Close', 'Cerrar'],
  ['Não consegui desenhar esta etiqueta.', 'Could not render this label.', 'No se pudo dibujar esta etiqueta.'],
  ['etiquetas em', 'labels in', 'etiquetas en'], ['linhas', 'rows', 'filas'], ['colunas', 'columns', 'columnas'],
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
  ['Aparece', 'Appears', 'Aparece'],
  ['⚠ Já está salva como “', '⚠ Already saved as “', '⚠ Ya está guardada como “'], ['Não há etiquetas para salvar (só separadores?).', 'No labels to save (only separators?).', 'No hay etiquetas para guardar (¿solo separadores?).'],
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
  // Novidades (frontend/src/novidades.js)
  ['Ver novidades', 'See what’s new', 'Ver novedades'], ['Novidades do OficinaZPL', 'What’s new in OficinaZPL', 'Novedades de OficinaZPL'],
  ['O app foi atualizado para a versão', 'The app was updated to version', 'La app se actualizó a la versión'], ['Versão', 'Version', 'Versión'],
  ['Para ver de novo: Configurações → Atualizações.', 'To see this again: Settings → Updates.', 'Para verlo de nuevo: Configuración → Actualizaciones.'], ['Entendi', 'Got it', 'Entendido'],
  ['Novidades a cada atualização', 'What’s new after every update', 'Novedades en cada actualización'],
  ['Depois de cada atualização, o OficinaZPL mostra o que mudou nesta janela. Para ver de novo, vá em Configurações → Atualizações → Ver novidades.', 'After every update, OficinaZPL shows what changed in this window. To see it again, go to Settings → Updates → See what’s new.', 'Después de cada actualización, OficinaZPL muestra lo que cambió en esta ventana. Para verlo de nuevo, ve a Configuración → Actualizaciones → Ver novedades.'],
  ['Sites feitos para o Zebra Browser Print, como o painel de vendedores do Mercado Livre, passam a imprimir pelo OficinaZPL, em qualquer impressora, com o rolo e o ajuste de posição do app.', 'Websites made for Zebra Browser Print, such as the Mercado Livre seller panel, now print through OficinaZPL, on any printer, with the app’s roll and position adjustment.', 'Los sitios hechos para Zebra Browser Print, como el panel de vendedores de Mercado Libre, ahora imprimen por OficinaZPL, en cualquier impresora, con el rollo y el ajuste de posición de la app.'],
  ['Ligar nas Configurações', 'Turn on in Settings', 'Activar en Configuración'],
  // Novidades 0.2.14
  ['Numeração do arquivo em TSPL, EPL e pelo driver', 'File numbering on TSPL, EPL and driver printers', 'Numeración del archivo en TSPL, EPL y por el controlador'],
  ['Quando o arquivo pede para o número avançar a cada etiqueta, agora sai 001, 002, 003 também em impressoras TSPL, EPL, pelo driver e no PDF. Antes, todas saíam com o primeiro número. Em impressoras ZPL nada muda.', 'When the file asks for the number to advance on each label, you now get 001, 002, 003 on TSPL, EPL and driver printers and in the PDF too. Before, every label came out with the first number. Nothing changes on ZPL printers.', 'Cuando el archivo pide que el número avance en cada etiqueta, ahora sale 001, 002, 003 también en impresoras TSPL, EPL, por el controlador y en el PDF. Antes, todas salían con el primer número. En impresoras ZPL no cambia nada.'],
  ['Numeração: o que observar', 'Numbering: what to watch for', 'Numeración: qué observar'],
  ['Se o arquivo não pede para manter os zeros à esquerda, sai 1, 2, 3 em vez de 001, como na Zebra. Se a contagem for passar de zero, ou se forem números demais para um envio só, o app avisa antes e não imprime nada.', 'If the file does not ask to keep leading zeros, you get 1, 2, 3 instead of 001, as on a Zebra. If the count would go below zero, or there are too many numbers for one job, the app tells you first and prints nothing.', 'Si el archivo no pide mantener los ceros a la izquierda, sale 1, 2, 3 en vez de 001, como en la Zebra. Si la cuenta fuera a pasar de cero, o si son demasiados números para un solo envío, la app avisa antes y no imprime nada.'],
  // Novidades 0.2.13
  ['Criador de etiquetas novo', 'New label designer', 'Creador de etiquetas nuevo'],
  ['Agora você edita direto na etiqueta: dois cliques mudam o texto, os cantos mudam o tamanho e o desenho encaixa nos outros elementos. Tem zoom, copiar e colar, travar e mover vários juntos. A etiqueta que você estava montando volta sozinha quando o app abre.', 'Now you edit right on the label: double-click changes the text, the corners change the size, and elements snap to each other. There is zoom, copy and paste, locking and moving several at once. The label you were working on comes back by itself when the app opens.', 'Ahora editas directo en la etiqueta: doble clic cambia el texto, las esquinas cambian el tamaño y los elementos encajan entre sí. Hay zoom, copiar y pegar, bloquear y mover varios juntos. La etiqueta que estabas armando vuelve sola cuando se abre la app.'],
  ['Abrir o Criador', 'Open the designer', 'Abrir el Creador'],
  ['Nome comprido e código que o leitor lê', 'Long names and codes that scan', 'Nombres largos y códigos que se leen'],
  ['No Criador, a opção “Diminuir a letra até caber” ajusta nomes de tamanhos diferentes, e o texto centralizado continua no centro. O app também avisa quando algo cobre o código de barras ou falta espaço em branco em volta dele.', 'In the designer, “Shrink the text to fit” adjusts names of different lengths, and centered text stays centered. The app also warns you when something covers the barcode or there is not enough white space around it.', 'En el Creador, la opción “Reducir la letra hasta que quepa” ajusta nombres de distintos tamaños, y el texto centrado sigue en el centro. La app también avisa cuando algo tapa el código de barras o falta espacio en blanco a su alrededor.'],
  ['Etiquetas salvas saem completas', 'Saved labels come out complete', 'Las etiquetas guardadas salen completas'],
  ['Ao salvar uma etiqueta de um arquivo na Biblioteca, vão junto o tamanho das letras, a imagem e o modelo que ela usa. Antes, algumas saíam diferentes ou em branco.', 'When you save a label from a file to the Library, its font sizes, image and template go with it. Before, some came out different or blank.', 'Al guardar en la Biblioteca una etiqueta de un archivo, van con ella el tamaño de las letras, la imagen y el modelo que usa. Antes, algunas salían distintas o en blanco.'],
  ['Impressoras TSPL, EPL e pelo driver', 'TSPL, EPL and driver printers', 'Impresoras TSPL, EPL y por el controlador'],
  ['As cópias pedidas no arquivo agora saem, e mais códigos de barras são desenhados. Se o app não souber desenhar algum, ele avisa em vez de imprimir sem o código.', 'Copies requested in the file now come out, and more barcodes are drawn. If the app cannot draw one, it tells you instead of printing without the code.', 'Las copias pedidas en el archivo ahora salen, y se dibujan más códigos de barras. Si la app no sabe dibujar alguno, avisa en vez de imprimir sin el código.'],
  ['Planilha: o que mudou', 'Spreadsheets: what changed', 'Planillas: qué cambió'],
  ['Linhas escondidas ou filtradas não são mais impressas. Uma quantidade como “dez” ou “2,5” para a impressão e mostra a linha. O app também avisa em quais linhas o texto não cabe na etiqueta.', 'Hidden or filtered rows are no longer printed. A quantity such as “ten” or “2.5” stops the print and shows the row. The app also tells you in which rows the text does not fit on the label.', 'Las filas ocultas o filtradas ya no se imprimen. Una cantidad como “diez” o “2,5” detiene la impresión y muestra la fila. La app también avisa en qué filas el texto no cabe en la etiqueta.'],
  ['Pasta monitorada mais cuidadosa', 'A more careful watched folder', 'Carpeta vigilada más cuidadosa'],
  ['O app espera o arquivo terminar de ser gravado. Se um .zip tiver uma etiqueta com defeito, nada dele é impresso: o arquivo vai para a subpasta com-erro, com o motivo.', 'The app waits for the file to finish being written. If a .zip has a damaged label, nothing in it is printed: the file goes to the com-erro subfolder, with the reason.', 'La app espera a que el archivo termine de grabarse. Si un .zip tiene una etiqueta dañada, no se imprime nada de él: el archivo va a la subcarpeta com-erro, con el motivo.'],
  ['Impressão pelo celular', 'Printing from the phone', 'Impresión desde el celular'],
  ['A página do celular aparece em português, inglês ou espanhol e ganhou os botões Sair e Atualizar. Com VPN ligada, o QR code aponta para a rede certa.', 'The phone page appears in Portuguese, English or Spanish and now has Sign out and Refresh buttons. With a VPN on, the QR code points to the right network.', 'La página del celular aparece en portugués, inglés o español y ahora tiene los botones Salir y Actualizar. Con una VPN activa, el código QR apunta a la red correcta.'],
  // Novidades 0.2.12
  ['Servidor na rede com PIN sempre', 'Network server always with a PIN', 'Servidor en red siempre con PIN'],
  ['O app cria sozinho o PIN do servidor na rede, e não dá mais para ligar sem ele. O PIN fica escondido até você pedir para ver, e dá para criar outro a qualquer hora.', 'The app creates the network server PIN by itself, and the server can no longer be turned on without it. The PIN stays hidden until you ask to see it, and you can create a new one at any time.', 'La app crea sola el PIN del servidor en red, y ya no se puede activar sin él. El PIN queda oculto hasta que pidas verlo, y puedes crear otro cuando quieras.'],
  ['Ver nas Configurações', 'See in Settings', 'Ver en Configuración'],
  ['A impressora fica como você deixou', 'Your printer stays the way you set it', 'La impresora queda como la dejaste'],
  ['Etiquetas que chegam pelo celular, por sites ou pela pasta monitorada imprimem normalmente, mas não mudam mais as configurações da impressora. Quando o próprio arquivo pede várias cópias (^PQ), o app conta essas cópias.', 'Labels that arrive from a phone, from websites or from the watched folder print as usual, but no longer change the printer settings. When the file itself asks for several copies (^PQ), the app counts those copies.', 'Las etiquetas que llegan por el celular, por sitios o por la carpeta vigilada se imprimen normalmente, pero ya no cambian la configuración de la impresora. Cuando el propio archivo pide varias copias (^PQ), la app cuenta esas copias.'],
  ['Pedidos de sites, um de cada vez', 'Website requests, one at a time', 'Pedidos de sitios, uno a la vez'],
  ['Se mais de um site pedir para imprimir, os pedidos esperam a vez em vez de um fechar o outro. O endereço aparece inteiro, com aviso quando a conexão não é segura (http).', 'If more than one website asks to print, the requests wait their turn instead of one closing the other. The full address is shown, with a warning when the connection is not secure (http).', 'Si más de un sitio pide imprimir, los pedidos esperan su turno en vez de que uno cierre al otro. La dirección aparece completa, con aviso cuando la conexión no es segura (http).'],
  ['Cópias de segurança mais cuidadosas', 'More careful backups', 'Copias de seguridad más cuidadosas'],
  ['Voltar uma cópia traz as etiquetas e as preferências de impressão, sem mexer no servidor na rede, nos sites autorizados nem na pasta monitorada. O PIN do servidor não vai nas cópias.', 'Restoring a backup brings back the labels and the print preferences, without touching the network server, the allowed websites or the watched folder. The server PIN is not included in backups.', 'Restaurar una copia trae las etiquetas y las preferencias de impresión, sin tocar el servidor en red, los sitios autorizados ni la carpeta vigilada. El PIN del servidor no va en las copias.'],
  ['Numeração sem repetir', 'Numbering without repeats', 'Numeración sin repetir'],
  ['Imprimir a mesma etiqueta numerada no computador e no celular ao mesmo tempo não repete números.', 'Printing the same numbered label on the computer and on the phone at the same time does not repeat numbers.', 'Imprimir la misma etiqueta numerada en la computadora y en el celular al mismo tiempo no repite números.'],
  ['Arquivos estranhos não travam o app', 'Odd files don’t freeze the app', 'Los archivos raros no traban la app'],
  ['Etiquetas, planilhas, imagens e arquivos .zip muito grandes ou com defeito agora mostram um aviso em vez de travar o OficinaZPL.', 'Labels, spreadsheets, images and .zip files that are too large or damaged now show a warning instead of freezing OficinaZPL.', 'Etiquetas, planillas, imágenes y archivos .zip muy grandes o dañados ahora muestran un aviso en vez de trabar OficinaZPL.'],
  // Mensagens dos canais automáticos (servidor, sites, pasta monitorada)
  ['Comandos de configuração da impressora ignorados:', 'Printer configuration commands ignored:', 'Comandos de configuración de la impresora ignorados:'],
  ['comandos de configuração da impressora ignorados:', 'printer configuration commands ignored:', 'comandos de configuración de la impresora ignorados:'],
  ['escolha a pasta pelo botão Escolher…', 'choose the folder with the Choose… button', 'elige la carpeta con el botón Elegir…'],
  ['Preferências que não somem', 'Preferences that stick', 'Preferencias que no se pierden'],
  ['Mudar a impressora, o separador ou a velocidade não desfaz mais o que você mudou em outras telas, como um site autorizado ou a pasta monitorada.', 'Changing the printer, separator or speed no longer undoes what you changed on other screens, such as an allowed website or the watched folder.', 'Cambiar la impresora, el separador o la velocidad ya no deshace lo que cambiaste en otras pantallas, como un sitio autorizado o la carpeta vigilada.'],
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
  ['"Deixar de lado" move para a subpasta "ignorados", sem imprimir e sem apagar. Só os arquivos que chegarem depois serão impressos.', '"Set aside" moves them to the "ignorados" subfolder, without printing or deleting. Only files that arrive later will be printed.', '"Dejar de lado" los mueve a la subcarpeta "ignorados", sin imprimir ni borrar. Solo se imprimirán los archivos que lleguen después.'],
  ['Deixar de lado', 'Set aside', 'Dejar de lado'], ['Imprimir agora', 'Print now', 'Imprimir ahora'],
  ['PDFs dentro de um .zip (lista de separação, DANFE)', 'PDFs inside a .zip (picking list, invoice)', 'PDFs dentro de un .zip (lista de separación, factura)'],
  ['As etiquetas vão para a impressora de etiquetas. Os PDFs que vierem junto no .zip podem sair numa impressora comum, pelo driver.', 'Labels go to the label printer. PDFs that come in the same .zip can print on a regular printer, through its driver.', 'Las etiquetas van a la impresora de etiquetas. Los PDF que vengan en el mismo .zip pueden salir en una impresora común, por su controlador.'],
  ['Ignorar os PDFs', 'Ignore the PDFs', 'Ignorar los PDF'], ['Imprimir em', 'Print on', 'Imprimir en'],
  ['Gerando PDF…', 'Creating PDF…', 'Generando PDF…'],
  ['Cópia de segurança', 'Backup', 'Copia de seguridad'],
  ['O app guarda sozinho a biblioteca e as preferências (rolos, calibração, impressoras) alguns minutos depois de cada mudança, e também antes de importar, restaurar ou apagar uma pasta. Ficam as cópias dos últimos 30 dias e das últimas 10 mudanças.', 'The app automatically saves the library and preferences (rolls, calibration, printers) a few minutes after each change, and also before importing, restoring or deleting a folder. Copies from the last 30 days and the last 10 changes are kept.', 'La app guarda sola la biblioteca y las preferencias (rollos, calibración, impresoras) unos minutos después de cada cambio, y también antes de importar, restaurar o borrar una carpeta. Se guardan las copias de los últimos 30 días y de los últimos 10 cambios.'],
  ['Segunda pasta', 'Second folder', 'Segunda carpeta'],
  ['Para não perder nada se o computador quebrar: escolha uma pasta do Google Drive, OneDrive, Dropbox ou um pen drive. A cópia do dia vai para lá também.', 'So nothing is lost if the computer breaks: pick a Google Drive, OneDrive or Dropbox folder, or a USB drive. The daily copy goes there too.', 'Para no perder nada si la computadora se rompe: elige una carpeta de Google Drive, OneDrive, Dropbox o un pendrive. La copia del día también va ahí.'],
  ['Escolher pasta…', 'Choose folder…', 'Elegir carpeta…'], ['Trocar pasta…', 'Change folder…', 'Cambiar carpeta…'], ['Parar de copiar para lá', 'Stop copying there', 'Dejar de copiar ahí'],
  ['Fazer cópia agora', 'Back up now', 'Copiar ahora'], ['Restaurar…', 'Restore…', 'Restaurar…'],
  ['cópia', 'copy', 'copia'], ['cópias', 'copies', 'copias'], ['última', 'latest', 'última'], ['de', 'of', 'de'], ['Hoje', 'Today', 'Hoy'], ['Ontem', 'Yesterday', 'Ayer'],
  ['Nenhuma cópia ainda. A primeira é feita alguns minutos depois da primeira mudança.', 'No copies yet. The first one is made a few minutes after the first change.', 'Aún no hay copias. La primera se hace unos minutos después del primer cambio.'],
  ['As cópias passaram do limite de espaço; as mais antigas foram apagadas', 'Copies went over the space limit; the oldest were deleted', 'Las copias pasaron el límite de espacio; se borraron las más antiguas'],
  ['Nenhuma pasta escolhida. Hoje as cópias ficam só neste computador.', 'No folder chosen. Copies are only on this computer for now.', 'Ninguna carpeta elegida. Por ahora las copias están solo en esta computadora.'],
  ['Não consegui copiar para lá:', 'Could not copy there:', 'No pude copiar ahí:'], ['Tento de novo na próxima cópia.', 'I will try again on the next copy.', 'Lo intento de nuevo en la próxima copia.'],
  ['Última cópia lá', 'Latest copy there', 'Última copia ahí'], ['A próxima cópia vai para lá também.', 'The next copy goes there too.', 'La próxima copia también va ahí.'],
  ['Parar de copiar para a segunda pasta?', 'Stop copying to the second folder?', '¿Dejar de copiar a la segunda carpeta?'], ['Parar de copiar', 'Stop copying', 'Dejar de copiar'],
  ['As cópias voltam a ficar só neste computador. As que já estão na segunda pasta não são apagadas.', 'Copies will be kept only on this computer again. The ones already in the second folder are not deleted.', 'Las copias vuelven a quedar solo en esta computadora. Las que ya están en la segunda carpeta no se borran.'],
  ['Cópia do dia', 'Daily copy', 'Copia del día'], ['Depois de uma mudança', 'After a change', 'Después de un cambio'], ['Feita por você', 'Made by you', 'Hecha por ti'],
  ['Antes de importar', 'Before importing', 'Antes de importar'], ['Antes de restaurar', 'Before restoring', 'Antes de restaurar'], ['Antes de apagar uma pasta', 'Before deleting a folder', 'Antes de borrar una carpeta'],
  ['Cópia antiga (só etiquetas)', 'Old copy (labels only)', 'Copia antigua (solo etiquetas)'], ['arquivo escolhido', 'chosen file', 'archivo elegido'], ['segunda pasta', 'second folder', 'segunda carpeta'],
  ['Restaurar uma cópia', 'Restore a copy', 'Restaurar una copia'], ['Cópias', 'Copies', 'Copias'], ['Como restaurar', 'How to restore', 'Cómo restaurar'],
  ['Escolha o momento e como voltar. Antes de mudar qualquer coisa, o app guarda o estado atual numa cópia, então dá para desfazer.', 'Pick the moment and how to go back. Before changing anything, the app saves the current state in a copy, so it can be undone.', 'Elige el momento y cómo volver. Antes de cambiar nada, la app guarda el estado actual en una copia, así que se puede deshacer.'],
  ['Nenhuma cópia neste computador ainda.', 'No copies on this computer yet.', 'Aún no hay copias en esta computadora.'],
  ['Usar uma cópia de outro lugar (pen drive, nuvem, outro computador)…', 'Use a copy from somewhere else (USB drive, cloud, another computer)…', 'Usar una copia de otro lugar (pendrive, nube, otra computadora)…'],
  ['Trazer só o que falta', 'Bring back only what is missing', 'Traer solo lo que falta'], ['Trazer o que falta', 'Bring back missing', 'Traer lo que falta'],
  ['Acrescenta as etiquetas e pastas dessa cópia que não estão na biblioteca. Nada é apagado nem alterado.', 'Adds the labels and folders from that copy that are not in the library. Nothing is deleted or changed.', 'Agrega las etiquetas y carpetas de esa copia que no están en la biblioteca. No se borra ni se cambia nada.'],
  ['Voltar tudo para aquele momento', 'Restore everything to that moment', 'Volver todo a ese momento'], ['Voltar tudo…', 'Restore everything…', 'Volver todo…'], ['Voltar tudo', 'Restore everything', 'Volver todo'], ['Voltar tudo?', 'Restore everything?', '¿Volver todo?'],
  ['A biblioteca fica exatamente como estava. Etiquetas criadas depois somem e as editadas voltam ao que eram.', 'The library goes back to exactly how it was. Labels created later disappear and edited ones go back to what they were.', 'La biblioteca queda exactamente como estaba. Las etiquetas creadas después desaparecen y las editadas vuelven a como eran.'],
  ['Também voltar as preferências de impressão (rolos, calibração, velocidade, densidade)', 'Also restore print preferences (rolls, calibration, speed, darkness)', 'También volver las preferencias de impresión (rollos, calibración, velocidad, densidad)'],
  ['As cópias levam todas as etiquetas da biblioteca (o PIN do servidor não vai). Se alguma etiqueta salva tem dados de clientes, use uma pasta que só você acessa.', 'Copies carry every label in the library (the server PIN is left out). If a saved label has customer data, use a folder only you can access.', 'Las copias llevan todas las etiquetas de la biblioteca (el PIN del servidor no va). Si alguna etiqueta guardada tiene datos de clientes, usa una carpeta a la que solo tú accedas.'],
  ['Servidor, sites autorizados, pasta monitorada, impressoras de rede e atualizações continuam como estão.', 'Server, allowed sites, watch folder, network printers and updates stay as they are.', 'El servidor, los sitios autorizados, la carpeta vigilada, las impresoras de red y las actualizaciones siguen como están.'],
  ['Esta cópia não tem preferências (é de uma versão antiga do app ou é uma exportação).', 'This copy has no preferences (it is from an older app version or an export).', 'Esta copia no tiene preferencias (es de una versión antigua de la app o una exportación).'],
  ['A biblioteca e as preferências voltam', 'The library and preferences go back', 'La biblioteca y las preferencias vuelven'], ['A biblioteca volta', 'The library goes back', 'La biblioteca vuelve'], ['para', 'to', 'a'],
  ['O estado atual fica guardado numa cópia “Antes de restaurar”.', 'The current state is kept in a “Before restoring” copy.', 'El estado actual queda guardado en una copia “Antes de restaurar”.'],
  ['etiqueta', 'label', 'etiqueta'], ['etiquetas', 'labels', 'etiquetas'], ['Mostrar mais', 'Show more', 'Mostrar más'],
  ['Pronto: as cópias não vão mais para a segunda pasta. As que já estão lá não foram apagadas.', 'Done: copies no longer go to the second folder. The ones already there were not deleted.', 'Listo: las copias ya no van a la segunda carpeta. Las que ya están ahí no se borraron.'],
  ['Ainda não há nada para copiar.', 'There is nothing to copy yet.', 'Aún no hay nada para copiar.'],

  ['A biblioteca é copiada sozinha uma vez por dia e as cópias dos últimos 30 dias ficam guardadas. Se o arquivo se estragar (queda de energia, disco cheio), o app recupera da cópia mais recente ao abrir.', 'The library is copied automatically once a day and the last 30 days of copies are kept. If the file gets damaged (power cut, full disk), the app restores the latest copy when it opens.', 'La biblioteca se copia sola una vez al día y se guardan las copias de los últimos 30 días. Si el archivo se daña (corte de luz, disco lleno), la app recupera la copia más reciente al abrir.'],
  ['Restaurar uma cópia…', 'Restore a copy…', 'Restaurar una copia…'],
  ['Abrir pasta das cópias', 'Open backups folder', 'Abrir carpeta de copias'],
  ['Para não perder nada se o computador quebrar, use também "Exportar…" na Biblioteca e guarde o arquivo num pen drive ou na nuvem.', 'To be safe if the computer breaks, also use "Export…" in the Library and keep the file on a USB drive or in the cloud.', 'Para no perder nada si la computadora se rompe, usa también "Exportar…" en la Biblioteca y guarda el archivo en un pendrive o en la nube.'],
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
  ['Porta', 'Port', 'Puerto'], ['PIN de acesso (criado pelo app)', 'Access PIN (created by the app)', 'PIN de acceso (creado por la app)'], ['Ligar servidor', 'Turn on server', 'Encender servidor'],
  ['Mostrar', 'Show', 'Mostrar'], ['Esconder', 'Hide', 'Ocultar'], ['Criar outro', 'New PIN', 'Crear otro'], ['Criado quando o servidor ligar', 'Created when the server turns on', 'Se crea al encender el servidor'],
  ['Cada celular pede este PIN na primeira vez. Se alguém de fora souber, clique em “Criar outro”.', 'Each phone asks for this PIN the first time. If someone outside should not know it, click “New PIN”.', 'Cada celular pide este PIN la primera vez. Si alguien de fuera lo sabe, haz clic en “Crear otro”.'],
  ['Na primeira vez o sistema pode pedir para permitir conexões. A conexão usa HTTP, sem criptografia: o PIN e as etiquetas passam abertos pela rede. Use só na rede da loja, nunca em Wi-Fi público, e não libere esta porta para a internet.', 'The system may ask to allow connections the first time. The connection uses HTTP, without encryption: the PIN and the labels travel in the clear over the network. Use it only on the shop network, never on public Wi-Fi, and do not open this port to the internet.', 'La primera vez el sistema puede pedir permitir conexiones. La conexión usa HTTP, sin cifrado: el PIN y las etiquetas viajan a la vista por la red. Úsala solo en la red de la tienda, nunca en Wi-Fi público, y no abras este puerto a internet.'],
  ['Atenção: o servidor está ligado sem PIN e qualquer aparelho da rede pode imprimir. Desligue e ligue de novo.', 'Warning: the server is on without a PIN and any device on the network can print. Turn it off and on again.', 'Atención: el servidor está encendido sin PIN y cualquier aparato de la red puede imprimir. Apágalo y vuelve a encenderlo.'],
  ['Criar outro PIN', 'Create a new PIN', 'Crear otro PIN'], ['Os celulares e computadores que já entraram vão pedir o PIN novo.', 'Phones and computers that already signed in will ask for the new PIN.', 'Los celulares y computadoras que ya entraron pedirán el PIN nuevo.'], ['Criar PIN novo', 'Create new PIN', 'Crear PIN nuevo'],
  ['PIN novo criado. Os aparelhos vão pedir o PIN de novo.', 'New PIN created. Devices will ask for the PIN again.', 'PIN nuevo creado. Los aparatos pedirán el PIN otra vez.'],
  ['Abra no celular ou em outro computador:', 'Open on a phone or another computer:', 'Abre en el celular u otra computadora:'], ['Será pedido o PIN.', 'The PIN will be requested.', 'Se pedirá el PIN.'], ['Idioma', 'Language', 'Idioma'],
  // PDF
  ['Converter PDF para etiqueta térmica', 'Convert PDF to thermal label', 'Convertir PDF a etiqueta térmica'],
  ['Tamanho da etiqueta', 'Label size', 'Tamaño de la etiqueta'], ['Envio 100 x 150 mm (10 x 15)', 'Shipping 100 x 150 mm (4 x 6 in)', 'Envío 100 x 150 mm (10 x 15)'],
  ['Largura x altura (mm)', 'Width x height (mm)', 'Ancho x alto (mm)'], ['Recorte', 'Crop', 'Recorte'],
  ['Encontrar as etiquetas automaticamente', 'Find labels automatically', 'Encontrar etiquetas automáticamente'], ['Página inteira = 1 etiqueta', 'Whole page = 1 label', 'Página entera = 1 etiqueta'],
  ['2 por folha (uma em cima da outra)', '2 per sheet (stacked)', '2 por hoja (una sobre otra)'], ['2 por folha (lado a lado)', '2 per sheet (side by side)', '2 por hoja (lado a lado)'],
  ['4 por folha (2 x 2)', '4 per sheet (2 x 2)', '4 por hoja (2 x 2)'], ['Girar para caber melhor', 'Rotate to fit better', 'Girar para que quepa mejor'],
  ['Pontilhar fotos/logos (deixe desligado para códigos de barras)', 'Dither photos/logos (leave off for barcodes)', 'Tramar fotos/logos (apagado para códigos de barras)'],
  ['desenhando páginas…', 'rendering pages…', 'dibujando páginas…'], ['desenhando…', 'rendering…', 'dibujando…'], ['Converter', 'Convert', 'Convertir'], ['Convertendo…', 'Converting…', 'Convirtiendo…'],
  ['Página', 'Page', 'Página'], ['Não consegui abrir', 'Could not open', 'No se pudo abrir'], ['Erro ao converter:', 'Conversion error:', 'Error al convertir:'],
  // histórico
  ['Últimas impressões (até 200)', 'Recent prints (up to 200)', 'Últimas impresiones (hasta 200)'], ['Limpar histórico', 'Clear history', 'Borrar historial'], ['Reimprimir', 'Reprint', 'Reimprimir'],
  ['Nada impresso ainda.', 'Nothing printed yet.', 'Nada impreso todavía.'], ['Hoje', 'Today', 'Hoy'], ['Ontem', 'Yesterday', 'Ayer'], ['Apagar', 'Delete', 'Borrar'],
  ['Apagar todo o histórico? As etiquetas já impressas não são afetadas, mas não dá mais para reimprimir por aqui.', 'Delete all history? Printed labels are not affected, but you will not be able to reprint from here.', '¿Borrar todo el historial? Las etiquetas impresas no se afectan, pero ya no podrás reimprimir desde aquí.'],
  // mensagens do app (trechos)
  ['Não entrou:', 'Not added:', 'No se agregó:', 'trecho'], ['não tem etiquetas ZPL', 'has no ZPL labels', 'no tiene etiquetas ZPL', 'trecho'],
  ['enviadas para', 'sent to', 'enviadas a', 'trecho'], ['escolha uma impressora', 'choose a printer', 'elige una impresora', 'trecho'],
  ['selecione pelo menos uma etiqueta', 'select at least one label', 'selecciona al menos una etiqueta', 'trecho'], ['PDF salvo:', 'PDF saved:', 'PDF guardado:', 'trecho'], ['Arquivo salvo:', 'File saved:', 'Archivo guardado:', 'trecho'],
  ['foi excluída da biblioteca.', 'was deleted from the library.', 'fue eliminada de la biblioteca.', 'trecho'], ['esta etiqueta já está salva como', 'this label is already saved as', 'esta etiqueta ya está guardada como', 'trecho'],
  ['Salva na biblioteca como', 'Saved to the library as', 'Guardada en la biblioteca como', 'trecho'], ['Nova etiqueta salva:', 'New label saved:', 'Nueva etiqueta guardada:', 'trecho'], ['Etiqueta atualizada.', 'Label updated.', 'Etiqueta actualizada.', 'trecho'],
  ['A impressora respondeu.', 'The printer responded.', 'La impresora respondió.', 'trecho'], ['Pasta monitorada desligada.', 'Watched folder turned off.', 'Carpeta vigilada apagada.', 'trecho'], ['Monitorando', 'Watching', 'Vigilando'],
  ['Servidor ligado na porta', 'Server on at port', 'Servidor encendido en el puerto', 'trecho'], ['Servidor na rede desligado.', 'Network server turned off.', 'Servidor de red apagado.', 'trecho'],
  ['nenhuma etiqueta da biblioteca tem o código', 'no library label has the code', 'ninguna etiqueta de la biblioteca tiene el código', 'trecho'],
  ['falta o valor de', 'missing value for', 'falta el valor de', 'trecho'],
  ['dígito verificador errado (o certo é', 'wrong check digit (correct is', 'dígito verificador incorrecto (el correcto es', 'trecho'], ['aceita só números', 'accepts digits only', 'acepta solo números', 'trecho'],
  ['enviado para', 'sent to', 'enviado a', 'trecho'], ['Teste', 'Test', 'Prueba'], ['Avanço', 'Feed', 'Avance'], ['Calibração', 'Calibration', 'Calibración'],
  ['Impressora de rede', 'Network printer', 'Impresora de red', 'trecho'], ['cadastrada.', 'added.', 'registrada.'], ['removida.', 'removed.', 'eliminada.'],
  ['nada respondeu em', 'nothing responded at', 'nada respondió en', 'trecho'], ['não consegui conectar em', 'could not connect to', 'no se pudo conectar a', 'trecho'],
  ['em', 'in', 'en'],
  // Textos do PDF, mensagens do app e modelos com lacunas
  ["Imprimir {0:n} etiquetas","Print {0:n} labels","Imprimir {0:n} etiquetas"],
  ["Imprimir {0:n}","Print {0:n}","Imprimir {0:n}"], ["Imprimir {0:t}?","Print {0:t}?","¿Imprimir {0:t}?"],
  ["Imprimir {0:n} etiqueta","Print {0:n} label","Imprimir {0:n} etiqueta"], ["Imprimir {0:n} linha","Print {0:n} row","Imprimir {0:n} fila"], ["Imprimir {0:n} linhas","Print {0:n} rows","Imprimir {0:n} filas"],
  ["{0:n} etiqueta","{0:n} label","{0:n} etiqueta"], ["{0:n} etiquetas","{0:n} labels","{0:n} etiquetas"], ["{0:n} linha","{0:n} row","{0:n} fila"], ["{0:n} linhas","{0:n} rows","{0:n} filas"],
  ["{0:n} separador","{0:n} separator","{0:n} separador"], ["{0:n} separadores","{0:n} separators","{0:n} separadores"], ["{0:n} arquivo","{0:n} file","{0:n} archivo"], ["{0:n} arquivos","{0:n} files","{0:n} archivos"],
  ["Como sai na impressora: contorno laranja = etiquetas do rolo","How it prints: orange outline = labels on the roll","Cómo sale en la impresora: contorno naranja = etiquetas del rollo"],
  ["Português (Brasil)","Português (Brasil)","Português (Brasil)"],
  ["6 pol/s (mais rápida)","6 in/s (fastest)","6 pulg/s (más rápida)"],
  ["Salva a fila num arquivo .zpl, para usar em outro programa","Saves the queue to a .zpl file, to use in another program","Guarda la cola en un archivo .zpl, para usar en otro programa"],
  ["Salva a etiqueta num arquivo .zpl, para usar em outro programa","Saves the label to a .zpl file, to use in another program","Guarda la etiqueta en un archivo .zpl, para usar en otro programa"],
  ["Salva as etiquetas num arquivo .zpl, para usar em outro programa","Saves the labels to a .zpl file, to use in another program","Guarda las etiquetas en un archivo .zpl, para usar en otro programa"],
  ["ex.: Expedição","e.g. Shipping","ej.: Despacho"],
  ["não vai mais poder imprimir por aqui. Se pedir de novo, o app pergunta outra vez.","will no longer be able to print through here. If it asks again, the app will ask once more.","ya no podrá imprimir por aquí. Si lo pide de nuevo, la app preguntará otra vez."],
  ["Ligada em {0}. Só este computador alcança esse endereço.","On at {0}. Only this computer can reach this address.","Encendida en {0}. Solo esta computadora llega a esa dirección."],
  ["variáveis:","variables:","variables:"],
  ["Seq. começa em","Seq. starts at","Sec. empieza en"],
  ["⚠ A etiqueta não tem variáveis. Use, por exemplo, {{sku}}, {{nome}} e {{ean}} nos textos e no código de barras.","⚠ The label has no variables. Use, for example, {{sku}}, {{nome}} and {{ean}} in the texts and in the barcode.","⚠ La etiqueta no tiene variables. Usa, por ejemplo, {{sku}}, {{nome}} y {{ean}} en los textos y en el código de barras."],
  ["A etiqueta que está no Criador","The label open in the Designer","La etiqueta que está en el Creador"],
  ["Editando “{0}” da biblioteca","Editing “{0}” from the library","Editando “{0}” de la biblioteca"],
  ["“{0}” tem mudanças que não foram salvas na biblioteca. Fechar e perder essas mudanças?","“{0}” has changes not saved to the library. Close and lose them?","“{0}” tiene cambios sin guardar en la biblioteca. ¿Cerrar y perderlos?"],
  ["Vai de {0} até {1}.","Goes from {0} to {1}.","Va de {0} a {1}."],
  ["(Última impressa: {0})","(Last printed: {0})","(Última impresa: {0})"],
  ["{0} tem mudanças que não foram salvas na biblioteca. Abrir “{1}” no lugar e perder essas mudanças?","{0} has changes not saved to the library. Open “{1}” instead and lose them?","{0} tiene cambios sin guardar en la biblioteca. ¿Abrir “{1}” en su lugar y perderlos?"],
  ["o tamanho que cada etiqueta declara","the size each label declares","el tamaño que declara cada etiqueta"],
  ["Sem etiquetas","No labels","Sin etiquetas"],
  ["· não deu para separar as colunas; a linha inteira será salva","· could not split the columns; the whole row will be saved","· no se pudieron separar las columnas; se guardará la fila entera"],
  ["Abra um arquivo na aba","Open a file in the","Abre un archivo en la pestaña"],
  ["e use “Salvar na biblioteca…”.","and use “Save to library…”.","y usa “Guardar en biblioteca…”."],
  ["Esta etiqueta não tem textos editáveis.","This label has no editable texts.","Esta etiqueta no tiene textos editables."],
  ["(variação)","(variant)","(variante)"],
  ["Tirar da fila","Remove from queue","Quitar de la cola"],
  ["Prévia da primeira linha do rolo, com o ajuste de posição","Preview of the first row on the roll, with the position adjustment","Vista previa de la primera fila del rollo, con el ajuste de posición"],
  ["nenhuma impressora","no printer","ninguna impresora"],
  ["{0} pode imprimir por aqui.","{0} can print through here.","{0} puede imprimir por aquí."],
  
  ["Etiqueta {0}","Label {0}","Etiqueta {0}"],
  ["Não entendi \"{0}\". Use algo como 1-5, 8","I did not understand \"{0}\". Use something like 1-5, 8","No entendí \"{0}\". Usa algo como 1-5, 8"],
  ["⚠ Já está salva como “{0}”","⚠ Already saved as “{0}”","⚠ Ya está guardada como “{0}”"],
  
    ["Mais {0} de “{1}” na fila: agora são {2}.","More {0} of “{1}” in the queue: now {2}.","Más {0} de “{1}” en la cola: ahora son {2}."],
  ["Excluir “{0}” da biblioteca? Isso não pode ser desfeito.","Delete “{0}” from the library? This cannot be undone.","¿Eliminar “{0}” de la biblioteca? Esto no se puede deshacer."],
  ["A etiqueta sai em {1} colunas com os mesmos textos. Desmarque para escrever um texto diferente em cada coluna.","The label comes out in {1} columns with the same texts. Uncheck to write a different text in each column.","La etiqueta sale en {1} columnas con los mismos textos. Desmarca para escribir un texto distinto en cada columna."],
  ["Esta fila foi impressa às {0}. Limpe a fila para começar outra.","This queue was printed at {0}. Clear the queue to start another one.","Esta cola se imprimió a las {0}. Vacía la cola para empezar otra."],
  ["{0:t} em {1:t} do rolo","{0:t} in {1:t} of the roll","{0:t} en {1:t} del rollo"],
  ["{0:t} às {1}","{0:t} at {1}","{0:t} a las {1}"],
  ["Igual à primeira vez ({0:t})","Same as the first time ({0:t})","Igual que la primera vez ({0:t})"],
  ["Etiqueta de teste enviada para {0}.","Test label sent to {0}.","Etiqueta de prueba enviada a {0}."],
  ["Pedido de medição enviado para {0}. A impressora deve puxar algumas etiquetas.","Measurement request sent to {0}. The printer should feed a few labels.","Pedido de medición enviado a {0}. La impresora debería avanzar algunas etiquetas."],
  ["já existe um rolo chamado {0}","there is already a roll named {0}","ya existe un rollo llamado {0}"],
  ["Pasta apagada. As etiquetas dela ({0}) foram para a pasta de cima; nenhuma foi apagada.","Folder deleted. Its labels ({0}) went to the parent folder; none was deleted.","Carpeta borrada. Sus etiquetas ({0}) pasaron a la carpeta de arriba; ninguna se borró."],
  ["não consegui abrir a janela de arquivos: {0:t}","could not open the files window: {0:t}","no pude abrir la ventana de archivos: {0:t}"],
  ["{0:t} em {1:t} enviada para {2}.", "{0:t} in {1:t} sent to {2}.", "{0:t} en {1:t} enviada a {2}."],
  ["{0:t} em {1:t} enviadas para {2}.", "{0:t} in {1:t} sent to {2}.", "{0:t} en {1:t} enviadas a {2}."],
  ["{0:t} enviada para {1}.","{0:t} sent to {1}.","{0:t} enviada a {1}."], ["{0:t} enviadas para {1}.","{0:t} sent to {1}.","{0:t} enviadas a {1}."],
  ["nenhuma etiqueta para exportar","no label to export","ninguna etiqueta para exportar"],
  ["não consegui salvar o PDF: {0:t}","could not save the PDF: {0:t}","no pude guardar el PDF: {0:t}"],
  ["não consegui salvar: {0:t}","could not save: {0:t}","no pude guardar: {0:t}"],
  ["Arquivo salvo: {0}","File saved: {0}","Archivo guardado: {0}"],
  ["Nova etiqueta salva: {0}","New label saved: {0}","Nueva etiqueta guardada: {0}"],
  ["etiqueta não encontrada","label not found","etiqueta no encontrada"],
  ["{0} foi excluída da biblioteca.","{0} was deleted from the library.","{0} fue eliminada de la biblioteca."],
  ["não consegui exportar: {0}","could not export: {0}","no pude exportar: {0}"],
  ["{0} enviado para {1}.","{0} sent to {1}.","{0} enviado a {1}."],
  ["não consegui salvar as preferências: {0:t}","could not save the preferences: {0:t}","no pude guardar las preferencias: {0:t}"],
  ["impressão não encontrada no histórico","print not found in the history","impresión no encontrada en el historial"],
  ["o conteúdo dessa impressão não está mais salvo","the content of that print is no longer saved","el contenido de esa impresión ya no está guardado"],
  ["{0} reimpresso em {1}.","{0} reprinted on {1}.","{0} reimpreso en {1}."],
  ["informe o nome e o IP da impressora","enter the printer name and IP","escribe el nombre y la IP de la impresora"],
  ["porta inválida: {0}","invalid port: {0}","puerto no válido: {0}"],
  ["impressora não cadastrada: o endereço fica fora da rede local","printer not added: the address is outside the local network","impresora no registrada: la dirección queda fuera de la red local"],
  ["já existe uma impressora de rede chamada {0}","there is already a network printer named {0}","ya existe una impresora de red llamada {0}"],
  ["Impressora de rede {0} cadastrada.","Network printer {0} added.","Impresora de red {0} registrada."],
  ["Impressora {0} removida.","Printer {0} removed.","Impresora {0} eliminada."],
  ["impressoras de rede não imprimem pelo driver; escolha ZPL, TSPL ou EPL","network printers do not print through the driver; choose ZPL, TSPL or EPL","las impresoras de red no imprimen por el controlador; elige ZPL, TSPL o EPL"],
  ["PDF só pode ir para uma impressora instalada no computador, não por IP","PDF can only go to a printer installed on the computer, not by IP","El PDF solo puede ir a una impresora instalada en la computadora, no por IP"],
  ["PDFs dentro dos .zip serão ignorados.","PDFs inside the .zip files will be ignored.","Los PDF dentro de los .zip se ignorarán."],
  ["PDFs dentro dos .zip vão para {0}.","PDFs inside the .zip files go to {0}.","Los PDF dentro de los .zip van a {0}."],
  ["não consegui mover os arquivos que já estavam na pasta: {0}","could not move the files already in the folder: {0}","no pude mover los archivos que ya estaban en la carpeta: {0}"],
  ["nenhuma etiqueta encontrada no PDF","no label found in the PDF","no se encontró ninguna etiqueta en el PDF"],
  ["tamanho de etiqueta inválido","invalid label size","tamaño de etiqueta no válido"],
  ["etiquetas demais de uma vez (máx. {0})","too many labels at once (max {0})","demasiadas etiquetas de una vez (máx. {0})"],
  ["etiqueta {0}: {1:t}","label {0}: {1:t}","etiqueta {0}: {1:t}"],
  ["não consegui criar um PIN novo: {0}","could not create a new PIN: {0}","no pude crear un PIN nuevo: {0}"],
  ["não consegui fazer a cópia: {0}","could not make the copy: {0}","no pude hacer la copia: {0}"],
  ["não fiz nada: antes, eu precisava guardar uma cópia do estado atual e não consegui ({0})","nothing was done: first I had to save a copy of the current state and could not ({0})","no hice nada: antes necesitaba guardar una copia del estado actual y no pude ({0})"],
  ["não consegui abrir a pasta: {0:t}","could not open the folder: {0:t}","no pude abrir la carpeta: {0:t}"],
  ["escolha uma pasta fora da pasta do app; a ideia é ter a cópia em outro lugar","choose a folder outside the app folder; the idea is to keep the copy somewhere else","elige una carpeta fuera de la carpeta de la app; la idea es tener la copia en otro lugar"],
  ["não consegui salvar a escolha: {0:t}","could not save the choice: {0:t}","no pude guardar la elección: {0:t}"],
  ["a pasta foi escolhida, mas {0}","the folder was chosen, but {0}","la carpeta se eligió, pero {0}"],
  ["Pronto: a cópia do dia também vai para {0}.","Done: the daily copy also goes to {0}.","Listo: la copia del día también va a {0}."],
  ["escolha a cópia na lista ou em \"Usar uma cópia de outro lugar\"","choose the copy in the list or under \"Use a copy from somewhere else\"","elige la copia de la lista o en \"Usar una copia de otro lugar\""],
  ["esta cópia não tem etiquetas, só preferências; use \"Voltar tudo\" para trazer as preferências","this copy has no labels, only preferences; use \"Restore everything\" to bring the preferences back","esta copia no tiene etiquetas, solo preferencias; usa \"Volver todo\" para traer las preferencias"],
  ["Nada faltava: todas as etiquetas dessa cópia já estão na biblioteca. As pastas dela foram conferidas.","Nothing was missing: all labels in that copy are already in the library. Its folders were checked.","No faltaba nada: todas las etiquetas de esa copia ya están en la biblioteca. Sus carpetas se revisaron."],
  ["a biblioteca foi restaurada, mas as preferências não: {0}","the library was restored, but the preferences were not: {0}","la biblioteca se restauró, pero las preferencias no: {0}"],
  ["esta cópia não tem o que restaurar","this copy has nothing to restore","esta copia no tiene nada que restaurar"],
  ["Pronto: {0}. O estado de antes ficou guardado numa cópia \"antes de restaurar\".","Done: {0}. The previous state was kept in a \"before restoring\" copy.","Listo: {0}. El estado anterior quedó guardado en una copia \"antes de restaurar\"."],
  ["modo de restauração desconhecido","unknown restore mode","modo de restauración desconocido"],
  ["Arraste os elementos. Setas movem 0,5 mm (Shift: 5 mm, Alt: 0,1 mm). Shift+clique marca vários para alinhar. Delete apaga, Ctrl+Z desfaz.","Drag elements. Arrows move 0.5 mm (Shift: 5 mm, Alt: 0.1 mm). Shift+click marks several to align. Delete removes, Ctrl+Z undoes.","Arrastra los elementos. Las flechas mueven 0,5 mm (Shift: 5 mm, Alt: 0,1 mm). Shift+clic marca varios para alinear. Supr borra, Ctrl+Z deshace."],
  ["Da primeira vez foi para {0}. Agora vai para {1:t}.","The first time it went to {0}. Now it goes to {1:t}.","La primera vez fue a {0}. Ahora va a {1:t}."],
  ["Reimprimir “{0}”","Reprint “{0}”","Reimprimir “{0}”"],
  ["Esta mesma impressão já foi enviada às {0}.","This same print was already sent at {0}.","Esta misma impresión ya se envió a las {0}."],
  ["Este PDF tem {0} páginas; só as {1} primeiras entram. Divida o arquivo para converter o resto.","This PDF has {0} pages; only the first {1} are included. Split the file to convert the rest.","Este PDF tiene {0} páginas; solo entran las primeras {1}. Divide el archivo para convertir el resto."],
  ["desenhando página {0} de {1}…","rendering page {0} of {1}…","dibujando página {0} de {1}…"],
  ["convertendo {0} de {1}…","converting {0} of {1}…","convirtiendo {0} de {1}…"],
  // Biblioteca: numeração, fila, busca, pastas recolhidas e impressora que sumiu
  ['Recomeçar do 1', 'Start again at 1', 'Empezar de nuevo desde 1'],
  ['Buscar por nome, tag ou pasta…', 'Search by name, tag or folder…', 'Buscar por nombre, tag o carpeta…'],
  ['Recusados há pouco:', 'Recently refused:', 'Rechazados hace poco:'],
  ['Perguntar de novo', 'Ask again', 'Preguntar de nuevo'],
  ['A pasta não está disponível. O app começa assim que ela voltar.', 'The folder is not available. The app starts as soon as it is back.', 'La carpeta no está disponible. La app empieza en cuanto vuelva.'],
  ['Recolher ajustes', 'Hide settings', 'Ocultar ajustes'],
  ['Ajustes', 'Settings', 'Ajustes'],
  ['Mostrar os ajustes de impressão', 'Show the print settings', 'Mostrar los ajustes de impresión'],
  ['(não encontrada)', '(not found)', '(no encontrada)'],
  ['A impressora salva não está disponível. Escolha outra.', 'The saved printer is not available. Choose another one.', 'La impresora guardada no está disponible. Elija otra.'],
  ['Escolha outra impressora', 'Choose another printer', 'Elija otra impresora'],
  ['Passou do total de etiquetas; o que sobrou foi ignorado.', 'Past the total number of labels; the rest was ignored.', 'Pasa el total de etiquetas; lo que sobró se ignoró.'],
  // Criador e Estação (segunda leva)
  ["Valendo agora:","Valid right now:","Válido ahora:"],
  ["Trocar","Change","Cambiar"], ["Limpar","Clear","Limpiar"],
  ["Digite o valor:","Type the value:","Escribe el valor:"],
  ["Confirmar","Confirm","Confirmar"],
  ["preencha","fill in","completa"],
  ["Cancelada","Cancelled","Cancelada"],
  ["nada foi impresso","nothing was printed","no se imprimió nada"],
  ["cancelada: nada foi impresso","cancelled: nothing was printed","cancelada: no se imprimió nada"],
  ["Aviso:","Warning:","Aviso:"],
  ["Impedimento:","Blocks printing:","Impide imprimir:"],
  ["Recomeçar do 1","Start over from 1","Empezar otra vez desde 1"],
  ["Linha na planilha","Sheet row","Fila en la hoja"],
  ["Linhas escondidas, fora da impressão:","Hidden rows, left out of printing:","Filas ocultas, fuera de la impresión:"],
  ["EAN-8 (código curto)","EAN-8 (short code)","EAN-8 (código corto)"],
  ['Preencha “{0}”.', 'Fill in “{0}”.', 'Completa “{0}”.'],
  ['Termine de preencher “{0}” antes de ler o próximo código.', 'Finish filling in “{0}” before scanning the next code.', 'Termina de completar “{0}” antes de leer el próximo código.'],
  ['Imprimir mesmo assim', 'Print anyway', 'Imprimir de todos modos'],
  // Contagens e avisos montados com números
  ["Quando o produto muda, entra uma etiqueta separadora. Os separadores que já vierem no arquivo são trocados. Etiquetas de envio (10 x 15) nunca recebem separador: é uma por pacote.", "When the product changes, a separator label goes in. Separators already in the file are replaced. Shipping labels (4 x 6 in) never get a separator: there is one per package.", "Cuando cambia el producto, entra una etiqueta separadora. Los separadores que ya vienen en el archivo se reemplazan. Las etiquetas de envío (10 x 15) nunca reciben separador: es una por paquete."],
  ["{0:n} diferente", "{0:n} distinct", "{0:n} distinta"],
  ["{0:n} diferentes", "{0:n} distinct", "{0:n} distintas"],
  ["{0:t} · {1:n} diferente", "{0:t} · {1:n} distinct", "{0:t} · {1:n} distinta"],
  ["{0:t} · {1:n} diferentes", "{0:t} · {1:n} distinct", "{0:t} · {1:n} distintas"],
  ["{0:t} em {1:t} · {2:t} · {3:n} colunas", "{0:t} in {1:t} · {2:t} · {3:n} columns", "{0:t} en {1:t} · {2:t} · {3:n} columnas"],
  ["{0:n} etiqueta diferente", "{0:n} different label", "{0:n} etiqueta distinta"],
  ["{0:n} etiquetas diferentes", "{0:n} different labels", "{0:n} etiquetas distintas"],
  ["{0:t} neste arquivo. Marque as que quer salvar.", "{0:t} in this file. Check the ones you want to save.", "{0:t} en este archivo. Marca las que quieres guardar."],
  ["{0:t} nas linhas selecionadas. Marque as que quer salvar.", "{0:t} in the selected rows. Check the ones you want to save.", "{0:t} en las filas seleccionadas. Marca las que quieres guardar."],
  ["{0:t} neste arquivo (colunas já separadas). Marque as que quer salvar.", "{0:t} in this file (columns already split). Check the ones you want to save.", "{0:t} en este archivo (columnas ya separadas). Marca las que quieres guardar."],
  ["{0:t} nas linhas selecionadas (colunas já separadas). Marque as que quer salvar.", "{0:t} in the selected rows (columns already split). Check the ones you want to save.", "{0:t} en las filas seleccionadas (columnas ya separadas). Marca las que quieres guardar."],
  ["{0:n} já salva", "{0:n} already saved", "{0:n} ya guardada"],
  ["{0:n} já salvas", "{0:n} already saved", "{0:n} ya guardadas"],
  ["{0:n} nova · {1:t}", "{0:n} new · {1:t}", "{0:n} nueva · {1:t}"],
  ["{0:n} novas · {1:t}", "{0:n} new · {1:t}", "{0:n} nuevas · {1:t}"],
  ["{0:n} etiqueta salva na biblioteca.", "{0:n} label saved to the library.", "{0:n} etiqueta guardada en la biblioteca."],
  ["{0:n} etiquetas salvas na biblioteca.", "{0:n} labels saved to the library.", "{0:n} etiquetas guardadas en la biblioteca."],
  ["{0:n} etiqueta ·", "{0:n} label ·", "{0:n} etiqueta ·"],
  ["{0:n} etiquetas ·", "{0:n} labels ·", "{0:n} etiquetas ·"],
  ["{0:t} × {1:n} cópias ·", "{0:t} × {1:n} copies ·", "{0:t} × {1:n} copias ·"],
  ["PDF salvo: {0} ({1:t}).", "PDF saved: {0} ({1:t}).", "PDF guardado: {0} ({1:t})."],
  ["A numeração recomeça do 1.", "Numbering starts again at 1.", "La numeración vuelve a empezar desde 1."],
  ["a pasta {0} não existe", "the folder {0} does not exist", "la carpeta {0} no existe"],
  ["{0:t} aberto.", "{0:t} opened.", "{0:t} abierto."],
  ["{0:t} abertos.", "{0:t} opened.", "{0:t} abiertos."],
  ["{0:t} aberto. Não entrou: {1}", "{0:t} opened. Not added: {1}", "{0:t} abierto. No se agregó: {1}"],
  ["{0:t} abertos. Não entrou: {1}", "{0:t} opened. Not added: {1}", "{0:t} abiertos. No se agregó: {1}"],
  ["O próprio arquivo pede cópias de algumas etiquetas (comando ^PQ): sai {0:t} a mais, {1:t} no total.", "The file itself asks for copies of some labels (^PQ command): {0:t} more will come out, {1:t} in total.", "El propio archivo pide copias de algunas etiquetas (comando ^PQ): sale {0:t} más, {1:t} en total."],
  ["O próprio arquivo pede cópias de algumas etiquetas (comando ^PQ): saem {0:t} a mais, {1:t} no total.", "The file itself asks for copies of some labels (^PQ command): {0:t} more will come out, {1:t} in total.", "El propio archivo pide copias de algunas etiquetas (comando ^PQ): salen {0:t} más, {1:t} en total."],
  ["Há etiqueta de {0}, mas o rolo escolhido no painel é {1}.", "There is a {0} label, but the roll chosen in the panel is {1}.", "Hay una etiqueta de {0}, pero el rollo elegido en el panel es {1}."],
  ["escolha o tamanho da etiqueta (o rolo que está na impressora) no painel ao lado: esta impressora precisa saber", "choose the label size (the roll in the printer) in the side panel: this printer needs to know it", "elige el tamaño de la etiqueta (el rollo que está en la impresora) en el panel de al lado: esta impresora necesita saberlo"],
  ["ex.: {0}", "e.g. {0}", "ej.: {0}"],
  ['Se o celular não abrir, tente outro endereço.', 'If the phone does not open, try another address.', 'Si el celular no abre, pruebe otra dirección.'],
  ["⚠ usa uma imagem ou um modelo gravado na impressora: só sai certo em impressora que já o tenha, e a prévia não mostra", "⚠ uses an image or a form stored in the printer: it only comes out right on a printer that has it, and the preview does not show it", "⚠ usa una imagen o un formulario guardado en la impresora: solo sale bien en una impresora que lo tenga, y la vista previa no lo muestra"],
  // Contagens das mensagens do app: singular e plural (o número vai como {0:n}; {1} é dado)
  ["{0:n} etiquetas enviadas para {1}", "{0:n} labels sent to {1}", "{0:n} etiquetas enviadas a {1}"],
  ["{0:n} etiqueta enviada para {1}", "{0:n} label sent to {1}", "{0:n} etiqueta enviada a {1}"],
  ["{0:n} etiquetas exportadas para {1}.", "{0:n} labels exported to {1}.", "{0:n} etiquetas exportadas a {1}."],
  ["{0:n} etiqueta exportada para {1}.", "{0:n} label exported to {1}.", "{0:n} etiqueta exportada a {1}."],
  ["{0:n} etiquetas importadas.", "{0:n} labels imported.", "{0:n} etiquetas importadas."],
  ["{0:n} etiqueta importada.", "{0:n} label imported.", "{0:n} etiqueta importada."],
  ["Cópia feita: {0:n} etiquetas e as preferências.", "Backup made: {0:n} labels and the preferences.", "Copia hecha: {0:n} etiquetas y las preferencias."],
  ["Cópia feita: {0:n} etiqueta e as preferências.", "Backup made: {0:n} label and the preferences.", "Copia hecha: {0:n} etiqueta y las preferencias."],
  ["{0:n} etiquetas trazidas de volta. Nada foi apagado.", "{0:n} labels brought back. Nothing was deleted.", "{0:n} etiquetas traídas de vuelta. No se borró nada."],
  ["{0:n} etiqueta trazida de volta. Nada foi apagado.", "{0:n} label brought back. Nothing was deleted.", "{0:n} etiqueta traída de vuelta. No se borró nada."],
  ["a biblioteca voltou a ter {0:n} etiquetas", "the library went back to {0:n} labels", "la biblioteca volvió a tener {0:n} etiquetas"],
  ["a biblioteca voltou a ter {0:n} etiqueta", "the library went back to {0:n} label", "la biblioteca volvió a tener {0:n} etiqueta"],
  ["{0:n} etiquetas criadas a partir do PDF, em {1} x {2} mm.", "{0:n} labels created from the PDF, at {1} x {2} mm.", "{0:n} etiquetas creadas desde el PDF, en {1} x {2} mm."],
  ["{0:n} etiqueta criada a partir do PDF, em {1} x {2} mm.", "{0:n} label created from the PDF, at {1} x {2} mm.", "{0:n} etiqueta creada desde el PDF, en {1} x {2} mm."],
  ["{0:n} etiquetas em {1:n} linhas do rolo", "{0:n} labels in {1:n} rows of the roll", "{0:n} etiquetas en {1:n} filas del rollo"],
  ["{0:n} etiqueta em {1:n} linha do rolo", "{0:n} label in {1:n} row of the roll", "{0:n} etiqueta en {1:n} fila del rollo"],
  ["{0:n} linhas ficaram de fora por quantidade vazia ou zero", "{0:n} rows were left out for an empty or zero quantity", "{0:n} filas quedaron fuera por cantidad vacía o cero"],
  ["{0:n} linha ficou de fora por quantidade vazia ou zero", "{0:n} row was left out for an empty or zero quantity", "{0:n} fila quedó fuera por cantidad vacía o cero"],
  ["{0:n} linhas escondidas na planilha ficaram de fora", "{0:n} hidden rows in the sheet were left out", "{0:n} filas ocultas en la hoja quedaron fuera"],
  ["{0:n} linha escondida na planilha ficou de fora", "{0:n} hidden row in the sheet was left out", "{0:n} fila oculta en la hoja quedó fuera"],
  ["e mais {0:n} avisos", "and {0:n} more warnings", "y {0:n} avisos más"],
  ["e mais {0:n} aviso", "and {0:n} more warning", "y {0:n} aviso más"],
  ["o arquivo pede {0:n} etiquetas, mais do que o limite deixa sair agora", "the file asks for {0:n} labels, more than the limit allows now", "el archivo pide {0:n} etiquetas, más de lo que el límite permite ahora"],
  ["o arquivo pede {0:n} etiqueta, mais do que o limite deixa sair agora", "the file asks for {0:n} label, more than the limit allows now", "el archivo pide {0:n} etiqueta, más de lo que el límite permite ahora"],
  ["{0:n} arquivos continuam na pasta ({1}): {2}", "{0:n} files still in the folder ({1}): {2}", "{0:n} archivos siguen en la carpeta ({1}): {2}"],
  ["{0:n} arquivo continua na pasta ({1}): {2}", "{0:n} file still in the folder ({1}): {2}", "{0:n} archivo sigue en la carpeta ({1}): {2}"],
  ['etiquetas enviadas para', 'labels sent to', 'etiquetas enviadas a', 'trecho'], ['etiqueta enviada para', 'label sent to', 'etiqueta enviada a', 'trecho'],
  ['arquivos que já estavam lá foram para', 'files that were already there were moved to', 'archivos que ya estaban allí pasaron a', 'trecho'],
  ['arquivo que já estava lá foi para', 'file that was already there was moved to', 'archivo que ya estaba allí pasó a', 'trecho'],
  ['sem imprimir.', 'without printing.', 'sin imprimir.', 'trecho'],
  ['PDFs do .zip ignorados', 'ZIP PDFs ignored', 'PDFs del .zip ignorados', 'trecho'], ['PDF do .zip ignorado', 'ZIP PDF ignored', 'PDF del .zip ignorado', 'trecho'],
  ['PDFs enviados para', 'PDFs sent to', 'PDFs enviados a', 'trecho'], ['PDF enviado para', 'PDF sent to', 'PDF enviado a', 'trecho'],
  ['(escolha uma impressora para eles)', '(choose a printer for them)', '(elige una impresora para ellos)', 'trecho'],
  ['arquivos de etiqueta já estão nesta pasta. O que fazer com eles?', 'label files are already in this folder. What should happen to them?', 'archivos de etiqueta ya están en esta carpeta. ¿Qué hacer con ellos?'],
  ['1 arquivo de etiqueta já está nesta pasta. O que fazer com ele?', '1 label file is already in this folder. What should happen to it?', '1 archivo de etiqueta ya está en esta carpeta. ¿Qué hacer con él?'],
  ['páginas. Confira os recortes (numerados) antes de converter.', 'pages. Check the (numbered) crops before converting.', 'páginas. Revisa los recortes (numerados) antes de convertir.'],
  ['página. Confira os recortes (numerados) antes de converter.', 'page. Check the (numbered) crops before converting.', 'página. Revisa los recortes (numerados) antes de convertir.'],
  ['etiquetas serão criadas', 'labels will be created', 'etiquetas serán creadas'], ['etiqueta será criada', 'label will be created', 'etiqueta será creada'],
  ['Arquivos impressos vão para a subpasta', 'Printed files go to the subfolder', 'Los archivos impresos van a la subcarpeta', 'trecho'],
  ["{0:t} em {1:t} do rolo", "{0:t} in {1:t} of the roll", "{0:t} en {1:t} del rollo"],
  ["sem permissão para acessar este arquivo ou pasta", "no permission to access this file or folder", "sin permiso para acceder a este archivo o carpeta"],
  ["arquivo ou pasta não encontrado; talvez tenha sido movido ou apagado", "file or folder not found; it may have been moved or deleted", "archivo o carpeta no encontrado; quizás se movió o se borró"],
  ["o programa do sistema falhou e não disse o motivo", "the system program failed and gave no reason", "el programa del sistema falló y no dijo el motivo"],
  ["não encontrei o serviço de impressão do sistema (CUPS)", "could not find the system printing service (CUPS)", "no encontré el servicio de impresión del sistema (CUPS)"],
  ["o sistema recusou a impressão em “{0}” e não disse o motivo; confira se a impressora está ligada e sem trabalhos parados na fila", "the system refused to print on “{0}” and gave no reason; check that the printer is on and has no stuck jobs in its queue", "el sistema rechazó la impresión en “{0}” y no dijo el motivo; revisa que la impresora esté encendida y sin trabajos detenidos en la cola"],
  ["não consegui imprimir em “{0}”: {1}", "could not print on “{0}”: {1}", "no pude imprimir en “{0}”: {1}"],
  ["o arquivo {0} continuou sendo gravado depois de impresso: as etiquetas do fim podem não ter saído; confira", "the file {0} kept being written after it was printed: the last labels may not have come out; check them", "el archivo {0} siguió grabándose después de impreso: las últimas etiquetas pueden no haber salido; revísalas"],
  ["{0:n} selecionada", "{0:n} selected", "{0:n} seleccionada"], ["{0:n} selecionadas", "{0:n} selected", "{0:n} seleccionadas"],
  ["{0:n} selecionada · {1:n} separador entre produtos", "{0:n} selected · {1:n} separator between products", "{0:n} seleccionada · {1:n} separador entre productos"],
  ["{0:n} selecionadas · {1:n} separador entre produtos", "{0:n} selected · {1:n} separator between products", "{0:n} seleccionadas · {1:n} separador entre productos"],
  ["{0:n} selecionada · {1:n} separadores entre produtos", "{0:n} selected · {1:n} separators between products", "{0:n} seleccionada · {1:n} separadores entre productos"],
  ["{0:n} selecionadas · {1:n} separadores entre produtos", "{0:n} selected · {1:n} separators between products", "{0:n} seleccionadas · {1:n} separadores entre productos"],
  ["Aparece {0}x", "Appears {0}x", "Aparece {0}x"],
  ["Aparece {0}x · não deu para separar as colunas; a linha inteira será salva", "Appears {0}x · could not split the columns; the whole row will be saved", "Aparece {0}x · no se pudieron separar las columnas; se guardará la fila entera"],
  ["{0} · {1:n} linhas. Ligue cada variável da etiqueta a uma coluna.", "{0} · {1:n} rows. Link each label variable to a column.", "{0} · {1:n} filas. Vincula cada variable de la etiqueta a una columna."],
  ["{0} · {1:n} linha. Ligue cada variável da etiqueta a uma coluna.", "{0} · {1:n} row. Link each label variable to a column.", "{0} · {1:n} fila. Vincula cada variable de la etiqueta a una columna."],
  ['Monitorando {0}. Arquivos impressos vão para a subpasta "{1}".', 'Watching {0}. Printed files go to the subfolder "{1}".', 'Vigilando {0}. Los archivos impresos van a la subcarpeta "{1}".'],
  ['Monitorando {0}. Arquivos impressos vão para a subpasta "{1}". {2:n} arquivos que já estavam lá foram para "{3}", sem imprimir.', 'Watching {0}. Printed files go to the subfolder "{1}". {2:n} files that were already there were moved to "{3}" without printing.', 'Vigilando {0}. Los archivos impresos van a la subcarpeta "{1}". {2:n} archivos que ya estaban allí pasaron a "{3}", sin imprimir.'],
  ['Monitorando {0}. Arquivos impressos vão para a subpasta "{1}". {2:n} arquivo que já estava lá foi para "{3}", sem imprimir.', 'Watching {0}. Printed files go to the subfolder "{1}". {2:n} file that was already there was moved to "{3}" without printing.', 'Vigilando {0}. Los archivos impresos van a la subcarpeta "{1}". {2:n} archivo que ya estaba allí pasó a "{3}", sin imprimir.'],
  ['{0:n} etiquetas', '{0:n} labels', '{0:n} etiquetas'], ['{0:n} etiqueta', '{0:n} label', '{0:n} etiqueta'],
  ['{0:n} linhas', '{0:n} rows', '{0:n} filas'], ['{0:n} linha', '{0:n} row', '{0:n} fila'],
  // avisos de borda do Criador (motor)
  ['{0:t} passa {1} mm da borda esquerda: vai sair cortado', '{0:t} goes {1} mm past the left edge: it will be cut off', '{0:t} pasa {1} mm del borde izquierdo: va a salir cortado'],
  ['{0:t} passa {1} mm da borda direita: vai sair cortado', '{0:t} goes {1} mm past the right edge: it will be cut off', '{0:t} pasa {1} mm del borde derecho: va a salir cortado'],
  ['{0:t} passa {1} mm da borda de cima: vai sair cortado', '{0:t} goes {1} mm past the top edge: it will be cut off', '{0:t} pasa {1} mm del borde superior: va a salir cortado'],
  ['{0:t} passa {1} mm da borda de baixo: vai sair cortado', '{0:t} goes {1} mm past the bottom edge: it will be cut off', '{0:t} pasa {1} mm del borde inferior: va a salir cortado'],
  ['{0:t}: o primeiro número do código passa {1} mm da borda esquerda: vai sair cortado; mova o código para a direita', '{0:t}: the first number of the code goes {1} mm past the left edge: it will be cut off; move the code to the right', '{0:t}: el primer número del código pasa {1} mm del borde izquierdo: va a salir cortado; mueve el código a la derecha'],
  ['{0:t} não cabe na etiqueta e vai sair cortado', '{0:t} does not fit on the label and will be cut off', '{0:t} no cabe en la etiqueta y va a salir cortado'],
  ["Esta etiqueta usa:", "This label uses:", "Esta etiqueta usa:"],
  ["Texto {0:n}", "Text {0:n}", "Texto {0:n}"], ["Código de barras {0:n}", "Barcode {0:n}", "Código de barras {0:n}"], ["QR code {0:n}", "QR code {0:n}", "Código QR {0:n}"],
  ["Linha {0:n}", "Line {0:n}", "Línea {0:n}"], ["Caixa {0:n}", "Box {0:n}", "Recuadro {0:n}"], ["Imagem {0:n}", "Image {0:n}", "Imagen {0:n}"],
  ["Diminuir a letra até caber", "Shrink the text to fit", "Reducir la letra hasta que quepa"],
  ["Cada linha fica inteira: a letra diminui quando o texto é comprido.", "Each line stays whole: the letters get smaller when the text is long.", "Cada línea queda entera: la letra se reduce cuando el texto es largo."],
  ["{0:t}: {1:t} está em cima do código; o leitor pode não ler", "{0:t}: {1:t} is on top of the code; the scanner may not read it", "{0:t}: {1:t} está encima del código; el lector puede no leerlo"],
  ["{0:t}: falta espaço em branco entre ele e {1:t}; deixe {2} mm para o leitor ler", "{0:t}: there is not enough white space between it and {1:t}; leave {2} mm so the scanner can read it", "{0:t}: falta espacio en blanco entre él y {1:t}; deja {2} mm para que el lector lo lea"],
  ["{0:t}: está muito perto da borda; deixe {1} mm em branco para o leitor ler", "{0:t}: it is too close to the edge; leave {1} mm of white space so the scanner can read it", "{0:t}: está muy cerca del borde; deja {1} mm en blanco para que el lector lo lea"],
  ["{0:t}: QR code pequeno; a câmera do celular pode não ler. Use tamanho 3 ou mais", "{0:t}: small QR code; the phone camera may not read it. Use size 3 or larger", "{0:t}: código QR pequeño; la cámara del celular puede no leerlo. Usa tamaño 3 o más"],
  ["{0:t}: barra muito fina; o leitor pode não ler. Use largura da barra 2 ou mais", "{0:t}: very thin bars; the scanner may not read them. Use bar width 2 or more", "{0:t}: barra muy fina; el lector puede no leerla. Usa ancho de barra 2 o más"],
  ["Ajustar", "Fit", "Ajustar"], ["Código", "Code", "Código"],
  ["Para frente (])", "Bring forward (])", "Traer al frente (])"], ["Para trás ([)", "Send back ([)", "Enviar atrás ([)"],
  ["Duplicar (Ctrl/⌘ D)", "Duplicate (Ctrl/⌘ D)", "Duplicar (Ctrl/⌘ D)"], ["Apagar (Delete)", "Delete (Delete)", "Borrar (Supr)"],
  ["{0:t}: escolha uma imagem", "{0:t}: choose an image", "{0:t}: elige una imagen"],
  ["Usar toda a área livre", "Use all the free area", "Usar toda el área libre"],
  ["Atalhos do teclado", "Keyboard shortcuts", "Atajos del teclado"],
  ["Área de desenho da etiqueta", "Label drawing area", "Área de dibujo de la etiqueta"],
  ["Desfazer (Ctrl+Z / ⌘Z)", "Undo (Ctrl+Z / ⌘Z)", "Deshacer (Ctrl+Z / ⌘Z)"],
  ["Refazer (Ctrl+Shift+Z / ⌘⇧Z)", "Redo (Ctrl+Shift+Z / ⌘⇧Z)", "Rehacer (Ctrl+Shift+Z / ⌘⇧Z)"],
  ["Desfazer (Ctrl+Z)", "Undo (Ctrl+Z)", "Deshacer (Ctrl+Z)"],
  ["Refazer (Ctrl+Shift+Z)", "Redo (Ctrl+Shift+Z)", "Rehacer (Ctrl+Shift+Z)"],
  ["Diminuir zoom", "Zoom out", "Reducir zoom"],
  ["Aumentar zoom", "Zoom in", "Aumentar zoom"],
  ["Diminuir zoom (Ctrl/⌘ −)", "Zoom out (Ctrl/⌘ −)", "Reducir zoom (Ctrl/⌘ −)"],
  ["Aumentar zoom (Ctrl/⌘ +)", "Zoom in (Ctrl/⌘ +)", "Aumentar zoom (Ctrl/⌘ +)"],
  ["Zoom: tamanho real", "Zoom: actual size", "Zoom: tamaño real"],
  ["Tamanho real (100%)", "Actual size (100%)", "Tamaño real (100%)"],
  ["Adicionar e elementos", "Add and elements", "Agregar y elementos"],
  ["Propriedades", "Properties", "Propiedades"],
  ["Texto da etiqueta", "Label text", "Texto de la etiqueta"],
  ["Imagem", "Image", "Imagen"],
  ["Alinhar texto à esquerda", "Align text left", "Alinear texto a la izquierda"],
  ["Centralizar texto", "Center text", "Centrar texto"],
  ["Alinhar texto à direita", "Align text right", "Alinear texto a la derecha"],
  ["Alinhamento do texto", "Text alignment", "Alineación del texto"],
  ["Diminuir a letra", "Smaller text", "Texto más pequeño"],
  ["Aumentar a letra", "Larger text", "Texto más grande"],
  ["Tamanho da letra (mm)", "Font size (mm)", "Tamaño de letra (mm)"],
  ["Largura do texto", "Text width", "Ancho del texto"],
  ["Automática", "Automatic", "Automático"],
  ["Fixa", "Fixed", "Fijo"],
  ["Na largura fixa, o texto quebra de linha sozinho.", "At a fixed width, the text wraps onto new lines by itself.", "Con ancho fijo, el texto se parte en líneas solo."],
  ["Máximo de linhas", "Maximum lines", "Máximo de líneas"],
  ["Sem limite", "No limit", "Sin límite"],
  ["Largura da barra", "Bar width", "Ancho de barra"],
  ["2 é o comum; aumente se o leitor não lê.", "2 is the usual value; raise it if the reader cannot read the code.", "2 es lo habitual; súbelo si el lector no lee el código."],
  ["Mostrar número embaixo", "Show number below", "Mostrar número debajo"],
  ["Conteúdo (link, texto…)", "Content (link, text…)", "Contenido (enlace, texto…)"],
  ["Tamanho (1 a 10)", "Size (1 to 10)", "Tamaño (1 a 10)"],
  ["Comprimento (mm)", "Length (mm)", "Longitud (mm)"],
  ["Espessura (mm)", "Thickness (mm)", "Grosor (mm)"],
  ["Direção", "Direction", "Dirección"],
  ["Horizontal", "Horizontal", "Horizontal"],
  ["Vertical", "Vertical", "Vertical"],
  ["Escolher imagem…", "Choose image…", "Elegir imagen…"],
  ["Trocar imagem…", "Change image…", "Cambiar imagen…"],
  ["PNG ou JPG. A imagem é ajustada à área abaixo, mantendo a proporção.", "PNG or JPG. The image fits the area below, keeping its proportions.", "PNG o JPG. La imagen se ajusta al área de abajo, manteniendo la proporción."],
  ["Pontilhar (para fotos e degradês)", "Dither (for photos and gradients)", "Tramar (para fotos y degradados)"],
  ["Travado: não move nem apaga. Destrave na lista para mudar a posição.", "Locked: it cannot be moved or deleted. Unlock it in the list to change its position.", "Bloqueado: no se mueve ni se borra. Desbloquéelo en la lista para cambiar la posición."],
  [" · travado", " · locked", " · bloqueado"],
  ["Posição e tamanho", "Position and size", "Posición y tamaño"],
  ["Alinhar na etiqueta", "Align on the label", "Alinear en la etiqueta"],
  ["Travar", "Lock", "Bloquear"],
  ["Destravar", "Unlock", "Desbloquear"],
  ["Travar todos", "Lock all", "Bloquear todos"],
  ["Destravar todos", "Unlock all", "Desbloquear todos"],
  ["{0} elementos selecionados", "{0} elements selected", "{0} elementos seleccionados"],
  ["Mova com o mouse ou com as setas. Travados não se movem. Alt solta o ímã.", "Move with the mouse or the arrow keys. Locked elements do not move. Alt turns off the snapping.", "Mueva con el ratón o con las flechas. Los bloqueados no se mueven. Alt desactiva el imán."],
  ["Alinhar entre eles", "Align among them", "Alinear entre ellos"],
  ["Distribuir", "Distribute", "Distribuir"],
  ["Espaços iguais na horizontal", "Equal spaces horizontally", "Espacios iguales en horizontal"],
  ["Espaços iguais na vertical", "Equal spaces vertically", "Espacios iguales en vertical"],
  ["Elementos", "Elements", "Elementos"],
  ["Elementos, do de cima para o de baixo", "Elements, from the top one down", "Elementos, del de arriba al de abajo"],
  ["Clique para escolher; Shift+clique soma", "Click to choose; Shift+click adds", "Clic para elegir; Mayús+clic suma"],
  ["Travar: não move nem apaga", "Lock: it cannot be moved or deleted", "Bloquear: no se mueve ni se borra"],
  ["Para frente", "Bring forward", "Traer al frente"],
  ["Para trás", "Send back", "Enviar atrás"],
  ["A etiqueta está vazia. Use “Adicionar”, ao lado.", "The label is empty. Use “Add”, next to it.", "La etiqueta está vacía. Use “Agregar”, al lado."],
  ["Rolo ou tamanho", "Roll or size", "Rollo o tamaño"],
  ["Outro tamanho", "Other size", "Otro tamaño"],
  ["Colunas", "Columns", "Columnas"],
  ["Distância entre colunas (mm)", "Distance between columns (mm)", "Distancia entre columnas (mm)"],
  ["Inserir {0}", "Insert {0}", "Insertar {0}"],
  ["Atalhos do Criador", "Label Creator shortcuts", "Atajos del Creador de etiquetas"],
  ["Sua última etiqueta continua aqui.", "Your last label is still here.", "Tu última etiqueta sigue aquí."],
  ["Clique", "Click", "Clic"],
  ["Escolher um elemento; Shift+clique soma ou tira", "Choose an element; Shift+click adds or removes it", "Elegir un elemento; Mayús+clic suma o quita"],
  ["Arrastar no vazio", "Drag on empty space", "Arrastrar en el vacío"],
  ["Selecionar vários com um retângulo", "Select several with a rectangle", "Seleccionar varios con un rectángulo"],
  ["Duplo clique", "Double click", "Doble clic"],
  ["Editar o texto ou o conteúdo do código", "Edit the text or the code content", "Editar el texto o el contenido del código"],
  ["Enter", "Enter", "Intro"],
  ["Editar o texto selecionado (Ctrl/⌘+Enter confirma; Esc cancela)", "Edit the selected text (Ctrl/⌘+Enter confirms; Esc cancels)", "Editar el texto seleccionado (Ctrl/⌘+Intro confirma; Esc cancela)"],
  ["Delete", "Delete", "Suprimir"],
  ["Apagar o selecionado (travados ficam)", "Delete the selection (locked ones stay)", "Borrar lo seleccionado (los bloqueados se quedan)"],
  ["Ctrl/⌘ + Z, Shift+Z, Y", "Ctrl/⌘ + Z, Shift+Z, Y", "Ctrl/⌘ + Z, Mayús+Z, Y"],
  ["Desfazer e refazer", "Undo and redo", "Deshacer y rehacer"],
  ["Ctrl/⌘ + C, X, V, D", "Ctrl/⌘ + C, X, V, D", "Ctrl/⌘ + C, X, V, D"],
  ["Copiar, recortar, colar e duplicar", "Copy, cut, paste and duplicate", "Copiar, cortar, pegar y duplicar"],
  ["Ctrl/⌘ + A", "Ctrl/⌘ + A", "Ctrl/⌘ + A"],
  ["Selecionar tudo", "Select all", "Seleccionar todo"],
  ["[ e ]", "[ and ]", "[ y ]"],
  ["Para trás e para frente", "Send back and bring forward", "Enviar atrás y traer al frente"],
  ["Ctrl/⌘ + + , − , 0", "Ctrl/⌘ + + , − , 0", "Ctrl/⌘ + + , − , 0"],
  ["Zoom; 0 ajusta à área", "Zoom; 0 fits the area", "Zoom; 0 ajusta al área"],
  ["Ctrl/⌘ + roda do mouse", "Ctrl/⌘ + mouse wheel", "Ctrl/⌘ + rueda del ratón"],
  ["Zoom no ponto do cursor", "Zoom at the cursor", "Zoom en el punto del cursor"],
  ["Alt (ao arrastar)", "Alt (while dragging)", "Alt (al arrastrar)"],
  ["Solta o ímã", "Turns off the snapping", "Desactiva el imán"],
  ["Ctrl/⌘ + S", "Ctrl/⌘ + S", "Ctrl/⌘ + S"],
  ["Salvar na biblioteca", "Save to the library", "Guardar en la biblioteca"],
  ["Setas", "Arrows", "Flechas"],
  ["Mover 0,5 mm (Shift: 5 mm; Alt: 0,1 mm)", "Move 0.5 mm (Shift: 5 mm; Alt: 0.1 mm)", "Mover 0,5 mm (Mayús: 5 mm; Alt: 0,1 mm)"]
];

// Idioma escolhido (pt-BR não traduz nada).
let lang = 'pt-BR';
const motores = new Map(); // idioma → motor de tradução, montado na primeira vez

const palavras = (s) => s.toLowerCase().match(/\p{L}{2,}/gu) || [];
const esc = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

// Entrada com lacunas: casa a frase INTEIRA. {0} é dado da pessoa (fica como está), {0:n} só
// casa número e {0:t} traduz o conteúdo (que pode ter lacunas também).
function compilarModelo(origem, destino) {
  const grupos = [];
  let re = '^';
  const limpa = origem.trim();
  for (const parte of limpa.split(/(\{\d+(?::[tn])?\})/)) {
    const m = /^\{(\d+)(?::([tn]))?\}$/.exec(parte);
    if (m) { grupos.push({ n: m[1], t: m[2] === 't' }); re += m[2] === 'n' ? '(\\d[\\d.,]*)' : '(.+?)'; }
    else if (parte) re += esc(parte);
  }
  const primeira = limpa.split(/\s+/)[0];
  return { re: new RegExp(re + '$', 'u'), grupos, destino, chave: primeira.includes('{') ? null : primeira };
}

function montarMotor(idioma) {
  const col = idioma === 'es' ? 2 : 1;
  const motor = { exact: new Map(), modelos: new Map(), curinga: [], trechos: [], vocab: new Set(), cache: new Map() };
  // palavras que aparecem na tradução: se uma palavra do português não está aqui, ela "sobrou"
  const alvo = new Set();
  for (const row of T) for (const w of palavras(row[col])) alvo.add(w);
  for (const row of T) {
    const origem = row[0], destino = row[col];
    if (/\{\d+(:[tn])?\}/.test(origem)) {
      const m = compilarModelo(origem, destino);
      if (m.chave) {
        if (!motor.modelos.has(m.chave)) motor.modelos.set(m.chave, []);
        motor.modelos.get(m.chave).push(m);
      } else motor.curinga.push(m);
    } else motor.exact.set(origem, destino);
    // trecho: só entradas marcadas, com 2 palavras ou mais (nada de "em", "para" soltos)
    if (row[3] === 'trecho' && palavras(origem).length >= 2 && origem !== destino) {
      motor.trechos.push({ re: new RegExp('(^|[^\\p{L}])' + esc(origem) + '(?![\\p{L}])', 'gu'), rep: '$1' + destino.replace(/\$/g, '$$$$'), n: origem.length });
    }
    for (const w of palavras(origem)) if (!alvo.has(w)) motor.vocab.add(w);
  }
  motor.trechos.sort((a, b) => b.n - a.n);
  return motor;
}

function motorDe(idioma) {
  if (!motores.has(idioma)) motores.set(idioma, montarMotor(idioma));
  return motores.get(idioma);
}

// Devolve a tradução de uma frase com lacunas, ou null.
function casarModelo(motor, s) {
  const primeira = s.split(/\s+/)[0];
  const candidatos = [...(motor.modelos.get(primeira) || []), ...motor.curinga];
  for (const m of candidatos) {
    const r = m.re.exec(s);
    if (!r) continue;
    const vals = {};
    m.grupos.forEach((g, i) => { const v = r[i + 1]; vals[g.n] = g.t ? traduzirCom(motor, v) : v; });
    return m.destino.replace(/\{(\d+)(?::[tn])?\}/g, (x, n) => (n in vals ? vals[n] : x));
  }
  return null;
}

function traduzirCom(motor, s) {
  const trimmed = s.trim();
  if (!trimmed) return s;
  if (motor.cache.has(s)) return motor.cache.get(s);
  let out;
  const hit = motor.exact.get(trimmed) ?? casarModelo(motor, trimmed);
  // os avisos põem maiúscula no começo da mensagem: procura também com a inicial minúscula
  const inicial = trimmed.charAt(0), menor = inicial.toLowerCase() + trimmed.slice(1);
  const hit2 = hit === null && inicial !== menor.charAt(0) ? motor.exact.get(menor) ?? casarModelo(motor, menor) : null;
  if (hit !== null) out = s.replace(trimmed, () => hit);
  else if (hit2 !== null) out = s.replace(trimmed, () => hit2.charAt(0).toUpperCase() + hit2.slice(1));
  else {
    // trechos só valem se não sobrar palavra portuguesa; senão a frase fica inteira em português
    let pedacos = s;
    for (const tr of motor.trechos) pedacos = pedacos.replace(tr.re, tr.rep);
    out = pedacos !== s && !palavras(pedacos).some((w) => motor.vocab.has(w)) ? pedacos : s;
  }
  if (motor.cache.size > 5000) motor.cache.clear();
  motor.cache.set(s, out);
  return out;
}

// Função pura: traduz um texto para 'en' ou 'es' (pt-BR devolve o próprio texto).
export function traduzirTexto(s, idioma = 'en') {
  if (idioma === 'pt-BR' || !s) return s;
  return traduzirCom(motorDe(idioma), String(s));
}

// true se o texto tem entrada no dicionário (exata ou com lacunas) para o idioma.
export function casaDicionario(s, idioma) {
  const motor = motorDe(idioma);
  const trimmed = String(s).trim();
  return motor.exact.has(trimmed) || casarModelo(motor, trimmed) !== null;
}

export function t(s) {
  return lang === 'pt-BR' || !s ? s : traduzirTexto(String(s), lang);
}

// nodeType (valores fixos: assim o motor roda no node, sem a global Node)
const TEXTO = 3, ELEMENTO = 1;

// Dado da pessoa (translate="no") não é traduzido, nem o que está dentro dele.
// Um filho com translate="yes" volta a traduzir.
function bloqueadoEm(node) {
  for (let el = node.nodeType === ELEMENTO ? node : node.parentNode; el && el.nodeType === ELEMENTO; el = el.parentNode) {
    const v = el.getAttribute('translate');
    if (v === 'no') return true;
    if (v === 'yes') return false;
  }
  return false;
}

function traduzirNo(node, motor, bloqueado) {
  if (bloqueado === undefined) bloqueado = bloqueadoEm(node);
  if (node.nodeType === TEXTO) {
    if (bloqueado) return;
    const p = node.parentNode;
    if (p && (p.nodeName === 'SCRIPT' || p.nodeName === 'STYLE' || p.nodeName === 'CODE' || p.isContentEditable)) return;
    const nv = traduzirCom(motor, node.nodeValue);
    if (nv !== node.nodeValue) node.nodeValue = nv;
    return;
  }
  if (node.nodeType !== ELEMENTO) return;
  const marca = node.getAttribute('translate');
  if (marca === 'no') bloqueado = true;
  else if (marca === 'yes') bloqueado = false;
  if (!bloqueado) {
    for (const attr of ['placeholder', 'title', 'aria-label']) {
      const v = node.getAttribute(attr);
      if (v) { const nv = traduzirCom(motor, v); if (nv !== v) node.setAttribute(attr, nv); }
    }
  }
  for (const child of node.childNodes) traduzirNo(child, motor, bloqueado);
}

// Traduz uma árvore (usado pelos testes com um objeto falso de DOM).
export function traduzirArvore(node, idioma) {
  if (idioma === 'pt-BR') return;
  traduzirNo(node, motorDe(idioma));
}

export function initI18n(l) {
  lang = l || 'pt-BR';
  document.documentElement.lang = lang;
  if (lang === 'pt-BR') return;
  const motor = motorDe(lang);
  traduzirNo(document.body, motor);
  new MutationObserver((muts) => {
    for (const m of muts) {
      if (m.type === 'characterData' || m.type === 'attributes') traduzirNo(m.target, motor);
      else m.addedNodes.forEach((n) => traduzirNo(n, motor));
    }
  }).observe(document.body, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ['placeholder', 'title'] });
}
