(function () {
  "use strict";
  var ZOOM_MIN = 0.05, ZOOM_MAX = 4;
  var VIEW_KEY = "odachi-design:view";
  var DEFAULT_KEYS = { navigate: "v", comment: "c", inspect: "i", fit: "f", minimap: "m", panel: "]", help: "?" };
  var SHORTCUT_ACTIONS = [
    { id: "navigate", label: "Navigate: leave Comment and Inspect", aria: "Shortcut for Navigate" },
    { id: "comment", label: "Comment mode", aria: "Shortcut for Comment mode" },
    { id: "inspect", label: "Inspect an element against the design system", aria: "Shortcut for Inspect" },
    { id: "fit", label: "Fit every artboard", aria: "Shortcut for Fit" },
    { id: "minimap", label: "Show or hide the minimap", aria: "Shortcut for Minimap" },
    { id: "panel", label: "Show or hide the comments panel", aria: "Shortcut for Comments panel" },
    { id: "help", label: "Show this list", aria: "Shortcut for Keyboard shortcuts" }
  ];
  // Fixed keys that stay as they are; a rebindable key may not collide with them.
  var RESERVED_KEYS = ["0", "+", "-", "=", "_", " ", "arrowleft", "arrowright", "arrowup", "arrowdown", "escape", "enter", "tab"];

  // Spanish UI dictionary, keyed by the English source string the code carries.
  // A missing entry falls back to English instead of leaving blank UI.
  var ES = {
    "Back to canvas": "Volver al lienzo",
    "Leave focus and return to the canvas (Shift+Esc)": "Salir del foco y volver al lienzo (Shift+Esc)",
    "Comment mode": "Modo comentario",
    "Inspect": "Inspeccionar",
    "Theme": "Tema",
    "Light, dark or follow the system": "Claro, oscuro o seguir al sistema",
    "Language": "Idioma",
    "design": "diseño",
    "Auto": "Automático",
    "Light": "Claro",
    "Dark": "Oscuro",
    "size": "tamaño",
    "Viewport size every artboard is drawn at": "Tamaño de ventana al que se dibuja cada lámina",
    "Manifest": "Manifiesto",
    "Phone": "Teléfono",
    "Tablet": "Tablet",
    "Desktop": "Escritorio",
    "All sizes": "Todos los tamaños",
    "Custom": "Personalizado",
    "custom width": "ancho personalizado",
    "custom height": "alto personalizado",
    "layout": "disposición",
    "How the boards are arranged on the canvas": "Cómo se ordenan las láminas en el lienzo",
    "Row": "Fila",
    "Column": "Columna",
    "Grid": "Cuadrícula",
    "Free": "Libre",
    "Fit": "Ajustar",
    "zoom out": "alejar",
    "Zoom out (-)": "Alejar (-)",
    "zoom in": "acercar",
    "Zoom in (+)": "Acercar (+)",
    "Minimap": "Minimapa",
    "Comments": "Comentarios",
    "Keyboard shortcuts": "Atajos de teclado",
    "Canvas panel": "Panel del lienzo",
    "Quality": "Calidad",
    "Parts": "Partes",
    "Send now": "Enviar ahora",
    "Collect": "Acumular",
    "Send every collected comment": "Enviar todos los comentarios acumulados",
    "Show comments": "Mostrar comentarios",
    "Run checks": "Ejecutar chequeos",
    "Send every open unsent part to the session": "Enviar todas las partes abiertas sin enviar a la sesión",
    "Position of the visible area among the artboards. Click or drag to move the view.": "Posición del área visible entre las láminas. Haz clic o arrastra para mover la vista.",
    "Compare the artboard with the running app": "Comparar la lámina con la app en ejecución",
    "Scale to fit": "Ajustar a la ventana",
    "Open the app in a new tab": "Abrir la app en una pestaña nueva",
    "Artboard": "Lámina",
    "Running app": "App en ejecución",
    "Element inspection": "Inspección de elemento",
    "Copy": "Copiar",
    "Close": "Cerrar",
    "Ask agent to fix": "Pedir al agente que lo arregle",
    "What should change here?": "¿Qué debería cambiar aquí?",
    "Attach a screenshot of what you saw (file or paste)": "Adjuntar una captura de lo que viste (archivo o pegar)",
    "Attach screenshot": "Adjuntar captura",
    "Build only this element in the project; the text is an optional note": "Construir solo este elemento en el proyecto; el texto es una nota opcional",
    "Implement only this": "Implementar solo esto",
    "Cancel": "Cancelar",
    "Change a letter or symbol in its box to rebind it; fixed keys stay as shown.": "Cambia una letra o símbolo en su casilla para reasignarlo; las teclas fijas quedan como se muestran.",
    "Navigate: leave Comment and Inspect": "Navegar: salir de Comentario e Inspeccionar",
    "Inspect an element against the design system": "Inspeccionar un elemento contra el sistema de diseño",
    "Fit every artboard": "Ajustar todas las láminas",
    "Zoom in and out": "Acercar y alejar",
    "Pan (hold Shift for a larger step)": "Desplazar (mantén Shift para un paso mayor)",
    "Show or hide the minimap": "Mostrar u ocultar el minimapa",
    "Show or hide the comments panel": "Mostrar u ocultar el panel de comentarios",
    "Pan from anywhere, even over an artboard": "Desplazar desde cualquier lugar, incluso sobre una lámina",
    "Focus the artboard that has keyboard focus": "Enfocar la lámina que tiene el foco del teclado",
    "Back to canvas from a focused artboard or Compare": "Volver al lienzo desde una lámina enfocada o Comparar",
    "Close a dialog, the comment box or Compare": "Cerrar un diálogo, el cuadro de comentario o Comparar",
    "Show this list": "Mostrar esta lista",
    "Reset shortcuts": "Restablecer atajos",
    "Click an element in an artboard to leave a comment ({key})": "Haz clic en un elemento de una lámina para dejar un comentario ({key})",
    "Click an element to measure it against the design system ({key})": "Haz clic en un elemento para medirlo contra el sistema de diseño ({key})",
    "Fit every artboard to the window ({key} or 0)": "Ajustar todas las láminas a la ventana ({key} o 0)",
    "Show or hide the minimap ({key})": "Mostrar u ocultar el minimapa ({key})",
    "Show or hide the comments panel ({key})": "Mostrar u ocultar el panel de comentarios ({key})",
    "Keyboard shortcuts ({key})": "Atajos de teclado ({key})",
    "Click or press Enter to focus": "Haz clic o pulsa Enter para enfocar",
    "Click or press Enter to focus; drag to pan; Ctrl/Cmd + wheel to zoom": "Haz clic o pulsa Enter para enfocar; arrastra para mover; Ctrl/Cmd + rueda para zoom",
    "Focus the Design system artboard": "Enfocar la lámina del sistema de diseño",
    "Focus artboard: {title}": "Enfocar lámina: {title}",
    "Click to show this comment's pin": "Haz clic para mostrar el pin de este comentario",
    "Partial implementation request": "Solicitud de implementación parcial",
    "Implement only this element.": "Implementar solo este elemento.",
    "Comment on {selector}": "Comentario en {selector}",
    "Quality checks finished: 1 finding.": "Chequeos terminados: 1 hallazgo.",
    "Quality checks finished: {count} findings.": "Chequeos terminados: {count} hallazgos.",
    "Quality checks finished, but 1 artboard did not answer.": "Los chequeos terminaron, pero 1 lámina no respondió.",
    "Quality checks finished, but {count} artboards did not answer.": "Los chequeos terminaron, pero {count} láminas no respondieron.",
    "the artboard could not be read": "no se pudo leer la lámina",
    "on": "sobre",
    "Shortcut for Navigate": "Atajo para Navegar",
    "Shortcut for Comment mode": "Atajo para Modo comentario",
    "Shortcut for Inspect": "Atajo para Inspeccionar",
    "Shortcut for Fit": "Atajo para Ajustar",
    "Shortcut for Minimap": "Atajo para Minimapa",
    "Shortcut for Comments panel": "Atajo para Panel de comentarios",
    "Shortcut for Keyboard shortcuts": "Atajo para Atajos de teclado",
    // board headers and canvas
    "no screenshot": "sin captura",
    "Chosen": "Elegida",
    "alternative": "alternativa",
    "Implementing…": "Implementando…",
    "sent": "enviado",
    "implemented": "implementada",
    "Compare": "Comparar",
    "Implement this": "Implementar esta",
    "Export PNG": "Exportar PNG",
    "Export PDF": "Exportar PDF",
    "Export HTML": "Exportar HTML",
    "Choose this artboard for implementation and mark the handoff sent": "Elegir esta lámina para implementación y marcar el handoff como enviado",
    "Download {file} as a PNG at its own size (uses the browser's tab capture)": "Descargar {file} como PNG a su tamaño real (usa la captura de pestaña del navegador)",
    "Print {file} at its own size; save it as PDF from the print dialog": "Imprimir {file} a su tamaño real; guarda como PDF desde el diálogo de impresión",
    "Download {file} exactly as it is on disk, without the inspector": "Descargar {file} tal como está en disco, sin el inspector",
    "Design system": "Sistema de diseño",
    "the tokens every artboard follows": "los tokens que siguen todas las láminas",
    "no design in design/ yet": "todavía no hay un diseño en design/",
    // comments and parts
    "page": "página",
    "not sent": "no enviado",
    "resolved": "resuelto",
    "Resolve": "Resolver",
    "Reopen": "Reabrir",
    "Open ({count})": "Abiertos ({count})",
    "Resolved ({count})": "Resueltos ({count})",
    "{count} open": "{count} abiertos",
    "Send all ({count})": "Enviar todo ({count})",
    "Send ({count})": "Enviar ({count})",
    "{open} open · {total} total": "{open} abiertos · {total} en total",
    "No parts yet. In Comment mode click an element in an artboard and choose Implement only this.": "Aún no hay partes. En modo Comentario haz clic en un elemento de una lámina y elige Implementar solo esto.",
    // quality
    "Contrast": "Contraste",
    "Target size": "Tamaño de objetivo",
    "Alt text": "Texto alternativo",
    "Labels": "Etiquetas",
    "Headings": "Encabezados",
    "Running…": "Revisando…",
    "finding": "hallazgo",
    "findings": "hallazgos",
    "unmeasured": "sin medir",
    "checking…": "revisando…",
    "No artboard to check yet.": "Aún no hay láminas para revisar.",
    "An artboard reloaded; run checks again to refresh its findings.": "Una lámina se recargó; ejecuta los chequeos de nuevo para actualizar sus hallazgos.",
    "Run checks to scan contrast, alt text, labels, heading order and target size in every artboard.": "Ejecuta los chequeos para revisar contraste, texto alternativo, etiquetas, orden de encabezados y tamaño de objetivo en todas las láminas.",
    "Checking…": "Revisando…",
    "No answer from the artboard; reload it and run checks again.": "La lámina no respondió; recárgala y ejecuta los chequeos de nuevo.",
    "problem": "problema",
    "problems": "problemas",
    "advice": "aviso",
    "ok": "ok",
    "Contrast could not be measured on 1 text element (a gradient, transparency or an unreadable color is in the way).": "No se pudo medir el contraste en 1 elemento de texto (hay un degradado, transparencia o un color ilegible de por medio).",
    "Contrast could not be measured on {count} text elements (a gradient, transparency or an unreadable color is in the way).": "No se pudo medir el contraste en {count} elementos de texto (hay un degradado, transparencia o un color ilegible de por medio).",
    "Only the first {count} elements were checked (the artboard has more).": "Solo se revisaron los primeros {count} elementos (la lámina tiene más).",
    "Only the first {count} text elements were checked for contrast.": "Solo se revisaron los primeros {count} elementos de texto para contraste.",
    "Show": "Mostrar",
    "Comment": "Comentar",
    "No findings.": "Sin hallazgos.",
    "Showing {shown} of {total} findings; fix these and run checks again.": "Mostrando {shown} de {total} hallazgos; corrige estos y ejecuta los chequeos de nuevo.",
    "that artboard is no longer on the canvas": "esa lámina ya no está en el lienzo",
    "shown on the artboard: {selector}": "mostrado en la lámina: {selector}",
    "element not found on the artboard: {selector}": "elemento no encontrado en la lámina: {selector}",
    "Low contrast": "Contraste bajo",
    "Small touch target": "Objetivo táctil pequeño",
    "Touch target under 44 px": "Objetivo táctil menor de 44 px",
    "Image without alt text": "Imagen sin texto alternativo",
    "Form field without a label": "Campo de formulario sin etiqueta",
    "Heading level skipped": "Nivel de encabezado saltado",
    "\"{text}\" is {ratio} : 1 ({foreground} on {background}); WCAG AA needs {needed} : 1{large}.": "\"{text}\" tiene {ratio} : 1 ({foreground} sobre {background}); WCAG AA pide {needed} : 1{large}.",
    "{subject} is {width} × {height} px; WCAG 2.2 asks for {min} × {min} px, or enough space around it that a {min} px circle on it touches no other target.": "{subject} mide {width} × {height} px; WCAG 2.2 pide {min} × {min} px, o espacio alrededor suficiente para que un círculo de {min} px sobre él no toque otro objetivo.",
    "{subject} is {width} × {height} px; {advised} × {advised} px is recommended for touch.": "{subject} mide {width} × {height} px; se recomiendan {advised} × {advised} px para táctil.",
    "{source} has no alt attribute. Describe it, or use alt=\"\" if it is decorative.": "{source} no tiene atributo alt. Descríbela, o usa alt=\"\" si es decorativa.",
    "The image": "La imagen",
    "The {field}{hint} has no label. Add a <label for>, aria-label or aria-labelledby; a placeholder is not a label.": "El {field}{hint} no tiene etiqueta. Agrega <label for>, aria-label o aria-labelledby; un placeholder no es una etiqueta.",
    "h{level} \"{text}\" follows h{previous}: {missing} {is} missing.": "h{level} \"{text}\" sigue a h{previous}: faltan {missing}.",
    "is": "es",
    "are": "son",
    "select": "select",
    "text area": "área de texto",
    "text field": "campo de texto",
    "email field": "campo de correo",
    "password field": "campo de contraseña",
    "number field": "campo numérico",
    "search field": "campo de búsqueda",
    "tel field": "campo de teléfono",
    "url field": "campo de URL",
    "checkbox field": "casilla de verificación",
    "radio field": "botón de opción",
    "date field": "campo de fecha",
    "{type} field": "campo {type}",
    " for large text": " para texto grande",
    // actions, status and copy
    "copied comment {id}": "comentario copiado {id}",
    "copied part {id}": "parte copiada {id}",
    "copied inspection of {selector}": "inspección copiada de {selector}",
    "could not copy": "no se pudo copiar",
    "no pin visible for comment {id}": "no hay pin visible para el comentario {id}",
    "layout not loaded: {error}": "no se cargó la disposición: {error}",
    "marking {file} for implementation…": "marcando {file} para implementación…",
    "handoff sent: {file}": "handoff enviado: {file}",
    "saved; this canvas has no session to send it to": "guardado; este lienzo no tiene sesión a la que enviarlo",
    "saved; no session to send them to": "guardados; no hay sesión a la que enviarlos",
    "Save & send": "Guardar y enviar",
    "{count} comment(s) sent": "{count} comentario(s) enviado(s)",
    "{count} part(s) sent": "{count} parte(s) enviada(s)",
    "part sent: {selector}": "parte enviada: {selector}",
    "part saved, not queued: {error}": "parte guardada, sin encolar: {error}",
    "comment saved, not queued: {error}": "comentario guardado, sin encolar: {error}",
    "part saved; send it with Send in Parts": "parte guardada; envíala con Enviar en Partes",
    "part saved; this canvas has no session to send it to": "parte guardada; este lienzo no tiene sesión para enviarla",
    "could not read that screenshot": "no se pudo leer esa captura",
    "that screenshot is past 5 MB; the canvas refuses it here": "esa captura supera 5 MB; el lienzo la rechaza aquí",
    "screenshot": "captura",
    "Screenshot attached to the comment": "Captura adjunta al comentario",
    "focused at 100%; Shift+Esc returns": "enfocado al 100%; Shift+Esc vuelve",
    "{slug} - {count} comments": "{slug} - {count} comentarios",
    // hints
    "Navigate: scroll or drag to pan, Ctrl/Cmd + wheel zooms. Click an artboard to focus it at 100%.": "Navegar: desplaza o arrastra para mover, Ctrl/Cmd + rueda hace zoom. Haz clic en una lámina para enfocarla al 100%.",
    "Comment mode: click an element in an artboard. Clicks do not follow links. Esc leaves.": "Modo comentario: haz clic en un elemento de una lámina. Los clics no siguen enlaces. Esc sale.",
    "Inspect mode: click an element to measure it against design/system.md. Esc leaves.": "Modo inspección: haz clic en un elemento para medirlo contra design/system.md. Esc sale.",
    // export and print
    "Tab capture is not available in this browser; use your browser's screenshot tool instead.": "La captura de pestaña no está disponible en este navegador; usa la herramienta de captura del navegador.",
    "The artboard is {width}×{height} px and this window is {winWidth}×{winHeight} px; make the window bigger to capture it at its own size.": "La lámina mide {width}×{height} px y esta ventana mide {winWidth}×{winHeight} px; agranda la ventana para capturarla a su tamaño real.",
    "Choose this canvas tab in the browser's capture selector.": "Elige esta pestaña del lienzo en el selector de captura del navegador.",
    "Exported {name}": "Exportado {name}",
    "Could not export the artboard. {reason} Use your browser's screenshot tool instead.": "No se pudo exportar la lámina. {reason} Usa la herramienta de captura del navegador.",
    "Capture was denied or failed.": "La captura fue denegada o falló.",
    "Could not encode the PNG.": "No se pudo codificar el PNG.",
    "The captured frame has no dimensions.": "El cuadro capturado no tiene dimensiones.",
    "PNG export is not available.": "La exportación a PNG no está disponible.",
    "The capture stopped before the artboard could be read.": "La captura se detuvo antes de poder leer la lámina.",
    "The capture did not start in time.": "La captura no inició a tiempo.",
    "The artboard did not load in time.": "La lámina no cargó a tiempo.",
    "The canvas did not paint in time.": "El lienzo no se dibujó a tiempo.",
    "The capture did not paint a frame in time.": "La captura no dibujó un cuadro a tiempo.",
    "The PNG could not be encoded in time.": "El PNG no se pudo codificar a tiempo.",
    "The artboard answered HTTP {status}.": "La lámina respondió HTTP {status}.",
    "The artboard did not answer in time.": "La lámina no respondió a tiempo.",
    "Preparing PDF for {file}…": "Preparando PDF de {file}…",
    "Choose Save as PDF in the print dialog.": "Elige Guardar como PDF en el diálogo de impresión.",
    "Could not print the artboard ({reason}). Open it from design/ in your project instead.": "No se pudo imprimir la lámina ({reason}). Ábrela desde design/ en tu proyecto.",
    // inspector
    "Measuring {selector}…": "Midiendo {selector}…",
    "The match failed: {error}\nClick the element again to retry.": "La comparación falló: {error}\nHaz clic de nuevo en el elemento para reintentar.",
    "the match failed ({error}); click the element again": "la comparación falló ({error}); haz clic de nuevo en el elemento",
    "the measurement is still being matched; try again in a moment": "la medición todavía se está comparando; intenta de nuevo en un momento",
    "Color": "Color",
    "Background": "Fondo",
    "Font": "Fuente",
    "Font size": "Tamaño de fuente",
    "Line height": "Altura de línea",
    "Letter spacing": "Espaciado entre letras",
    "Padding": "Relleno",
    "Margin": "Margen",
    "Radius": "Radio",
    "Box": "Caja",
    "no token": "sin token",
    "system tokens unavailable": "tokens del sistema no disponibles",
    "exact": "exacto",
    "nearest": "más cercano",
    "WCAG AA pass": "WCAG AA cumple",
    "WCAG AA fail": "WCAG AA no cumple",
    "needs {need}:1{large}": "necesita {need}:1{large}",
    "colors not measurable": "colores no medibles",
    "Color {value} is not a system token; closest is {name} ({token}).": "El color {value} no es un token del sistema; el más cercano es {name} ({token}).",
    "Color {value} has no system token.": "El color {value} no tiene token del sistema.",
    "Background {value} is not a system token; closest is {name} ({token}).": "El fondo {value} no es un token del sistema; el más cercano es {name} ({token}).",
    "Background {value} has no system token.": "El fondo {value} no tiene token del sistema.",
    "Font stack {value} is not in the design system.": "La fuente {value} no está en el sistema de diseño.",
    "{label} {value} has no system token.": "{label} {value} no tiene token del sistema.",
    "Contrast {ratio}:1 ({foreground} on {background}) is below WCAG AA {need}:1{large}.": "El contraste {ratio}:1 ({foreground} sobre {background}) está por debajo de WCAG AA {need}:1{large}.",
    "Use the design system tokens on this element.": "Usa los tokens del sistema de diseño en este elemento.",
    // shortcuts and preferences
    "A shortcut is one character.": "Un atajo es un solo carácter.",
    "That key is reserved; choose another one.": "Esa tecla está reservada; elige otra.",
    "That key is already used by {action}.": "Esa tecla ya la usa {action}.",
    "Shortcut changed: {action} is now {key}": "Atajo cambiado: {action} ahora es {key}",
    "Shortcuts reset to the defaults.": "Atajos restablecidos a los valores por defecto.",
    "Theme: {theme}": "Tema: {theme}",
    "Language: {language}": "Idioma: {language}"
  };

  function t(text, vars) {
    var out = state.lang === "es" && Object.prototype.hasOwnProperty.call(ES, text) ? ES[text] : text;
    if (vars) {
      out = out.replace(/\{(\w+)\}/g, function (_, name) {
        return vars[name] != null ? String(vars[name]) : "{" + name + "}";
      });
    }
    return out;
  }

  var state = { designs: [], slug: "", zoom: 1, comment: false, inspect: false, inspected: null, pending: null, shot: null, sendMode: "now", focus: null, restore: null, drag: null, dragMoved: false, system: "", layout: { version: 1, arrangement: "row", positions: {} }, boardDrag: null, sizeMode: "manifest", sizeCustom: { w: 1440, h: 900 }, autoFit: true, space: false, spaceDragged: false, minimap: false, panelCollapsed: false, commentFilter: "open", systemTokens: null, panelTab: "comments", quality: {}, compare: null, theme: "auto", lang: "en", keys: null };
  // One source of truth for the default bindings (DEFAULT_KEYS above).
  state.keys = copyDefaultKeys();
  var boards = document.getElementById("boards");
  var stage = document.getElementById("stage");
  var designSelect = document.getElementById("design");
  var commentsBox = document.getElementById("comments");
  var qualityBox = document.getElementById("quality");
  var partsBox = document.getElementById("parts");
  var count = document.getElementById("count");
  var stateLine = document.getElementById("state");
  var popover = document.getElementById("popover");
  var target = document.getElementById("target");
  var text = document.getElementById("text");
  var shotName = document.getElementById("shot-name");
  var shotFile = document.getElementById("shot-file");
  var inspectorBox = document.getElementById("inspector");
  var inspTarget = document.getElementById("insp-target");
  var inspBody = document.getElementById("insp-body");
  var compareBox = document.getElementById("compare");
  var minimapBox = document.getElementById("minimap");
  var minimapMap = document.getElementById("minimap-map");
  var minimapTransform = null;

  function clampZoom(value) { return Math.max(ZOOM_MIN, Math.min(ZOOM_MAX, value)); }

  function loadPrefs() {
    try {
      var raw = window.localStorage.getItem(VIEW_KEY);
      var prefs = raw ? JSON.parse(raw) : null;
      return prefs && typeof prefs === "object" ? prefs : null;
    } catch (error) {
      return null;
    }
  }

  var prefsTimer = null;
  function savePrefs() {
    if (prefsTimer) { clearTimeout(prefsTimer); }
    prefsTimer = setTimeout(function () {
      prefsTimer = null;
      try {
        window.localStorage.setItem(VIEW_KEY, JSON.stringify({
          zoom: state.zoom,
          scrollLeft: stage.scrollLeft,
          scrollTop: stage.scrollTop,
          autoFit: state.autoFit,
          sizeMode: state.sizeMode,
          sizeCustom: state.sizeCustom,
          sendMode: state.sendMode,
          inspect: state.inspect,
          minimap: state.minimap,
          panelCollapsed: state.panelCollapsed,
          theme: state.theme,
          lang: state.lang,
          keys: state.keys
        }));
      } catch (error) {
        // A browser that blocks storage keeps the view for this page only.
      }
    }, 120);
  }

  var savedPrefs = loadPrefs();
  if (savedPrefs) {
    if (typeof savedPrefs.zoom === "number" && isFinite(savedPrefs.zoom)) { state.zoom = clampZoom(savedPrefs.zoom); }
    if (["manifest", "phone", "tablet", "desktop", "all", "custom"].indexOf(savedPrefs.sizeMode) >= 0) { state.sizeMode = savedPrefs.sizeMode; }
    if (savedPrefs.sizeCustom && typeof savedPrefs.sizeCustom.w === "number" && typeof savedPrefs.sizeCustom.h === "number") {
      state.sizeCustom = { w: clampSize(savedPrefs.sizeCustom.w, 1440), h: clampSize(savedPrefs.sizeCustom.h, 900) };
    }
    if (savedPrefs.sendMode === "collect") { state.sendMode = "collect"; }
    if (savedPrefs.inspect === true) { state.inspect = true; }
    if (savedPrefs.minimap === true) { state.minimap = true; }
    if (savedPrefs.panelCollapsed === true) { state.panelCollapsed = true; }
    if (["auto", "light", "dark"].indexOf(savedPrefs.theme) >= 0) { state.theme = savedPrefs.theme; }
    if (savedPrefs.lang === "es") { state.lang = "es"; }
    state.keys = loadShortcutKeys(savedPrefs.keys);
    state.autoFit = savedPrefs.autoFit !== false;
  }

  // Static interface text is tagged with data-i18n attributes and its English
  // original is captured once; applyLanguage writes the chosen language back
  // without touching boards or iframes.
  var i18nText = [];
  var i18nTitles = [];
  var i18nAria = [];
  var i18nPlaceholders = [];

  function collectI18n() {
    function collect(selector, attribute, list) {
      Array.prototype.forEach.call(document.querySelectorAll(selector), function (node) {
        list.push({ node: node, en: attribute ? node.getAttribute(attribute) : node.textContent });
      });
    }
    collect("[data-i18n]", "", i18nText);
    collect("[data-i18n-title]", "title", i18nTitles);
    collect("[data-i18n-aria-label]", "aria-label", i18nAria);
    collect("[data-i18n-placeholder]", "placeholder", i18nPlaceholders);
  }

  function applyI18n() {
    i18nText.forEach(function (item) { item.node.textContent = t(item.en); });
    i18nTitles.forEach(function (item) { item.node.setAttribute("title", t(item.en)); });
    i18nAria.forEach(function (item) { item.node.setAttribute("aria-label", t(item.en)); });
    i18nPlaceholders.forEach(function (item) { item.node.setAttribute("placeholder", t(item.en)); });
  }

  function applyLanguage() {
    document.documentElement.lang = state.lang === "es" ? "es" : "en";
    var select = document.getElementById("lang");
    if (select) { select.value = state.lang; }
    applyI18n();
    updateShortcutUI();
    updateHint();
    updateSaveLabel();
    updateSendAllLabel();
    updateBoardHeads();
    updateSystemBoardLabels();
    updateShieldLabels();
    renderComments();
    renderQuality();
    renderParts();
    refreshPins();
    if (state.focus) {
      stateLine.textContent = t("focused at 100%; Shift+Esc returns");
    } else if (!current() && !state.system) {
      stateLine.textContent = t("no design in design/ yet");
    }
    if (state.inspected && state.inspected.report) {
      state.inspected.lines = inspectionLines(state.inspected, state.inspected.report);
      state.inspected.findings = inspectionFindings(state.inspected, state.inspected.report);
      inspBody.textContent = state.inspected.lines.join("\n");
    }
  }

  // Labels shared by render() and the language refresh, so a board built now
  // and a board renamed after switching language say the same thing.
  function systemBoardHead() {
    return el("h2", { textContent: t("Design system") }, [el("small", { textContent: t("the tokens every artboard follows") })]);
  }

  function systemShieldTitle() { return t("Click or press Enter to focus"); }
  function systemShieldLabel() { return t("Focus the Design system artboard"); }
  function artboardShieldTitle() { return t("Click or press Enter to focus; drag to pan; Ctrl/Cmd + wheel to zoom"); }
  function artboardShieldLabel(title) { return t("Focus artboard: {title}", { title: title }); }

  // The Design system board has no data-file, so it is not a design artboard for
  // updateBoardHeads: its heading, subtitle and frame title are renamed here.
  function updateSystemBoardLabels() {
    var board = boards.querySelector('.board[data-layout-key="system"]');
    if (!board) { return; }
    var head = board.querySelector("h2");
    if (head) { head.parentNode.replaceChild(systemBoardHead(), head); }
    var frame = board.querySelector('iframe[data-system="true"]');
    if (frame) { frame.title = t("Design system"); }
  }

  // Shield titles and aria-labels are built at render time, so a language
  // switch renames them in place without rebuilding any frame.
  function updateShieldLabels() {
    var design = current();
    var systemShield = boards.querySelector('.board[data-layout-key="system"] .shield');
    if (systemShield) {
      systemShield.title = systemShieldTitle();
      systemShield.setAttribute("aria-label", systemShieldLabel());
    }
    var all = boards.querySelectorAll(".board");
    for (var i = 0; i < all.length; i++) {
      var board = all[i];
      var file = board.dataset.file;
      if (!file) { continue; }
      var shield = board.querySelector(".shield");
      if (!shield) { continue; }
      shield.title = artboardShieldTitle();
      var title = file;
      if (design) {
        for (var j = 0; j < design.manifest.artboards.length; j++) {
          if (design.manifest.artboards[j].file === file) { title = design.manifest.artboards[j].title; break; }
        }
      }
      shield.setAttribute("aria-label", artboardShieldLabel(title));
    }
  }

  document.getElementById("lang").addEventListener("change", function (event) {
    state.lang = event.target.value === "es" ? "es" : "en";
    savePrefs();
    applyLanguage();
    announce(t("Language: {language}", { language: state.lang === "es" ? "Español" : "English" }));
  });

  // Single-key shortcuts: seven actions are rebindable, each to one printable
  // character that does not collide with a reserved or already-bound key. The
  // English default is kept; a stored binding is read only when it is valid.
  function copyDefaultKeys() {
    var keys = {};
    SHORTCUT_ACTIONS.forEach(function (action) { keys[action.id] = DEFAULT_KEYS[action.id]; });
    return keys;
  }

  function normalizeShortcut(raw) {
    var value = String(raw == null ? "" : raw);
    if (value.length !== 1) { return ""; }
    return value.toLowerCase();
  }

  function shortcutLabel(key) {
    return String(key || "").toUpperCase();
  }

  function actionLabel(id) {
    for (var i = 0; i < SHORTCUT_ACTIONS.length; i++) {
      if (SHORTCUT_ACTIONS[i].id === id) { return t(SHORTCUT_ACTIONS[i].label); }
    }
    return id;
  }

  function validShortcutFor(actionID, raw) {
    var rawText = String(raw == null ? "" : raw);
    var lowered = rawText.toLowerCase();
    if (lowered === " " || RESERVED_KEYS.indexOf(lowered) >= 0) { return { error: t("That key is reserved; choose another one.") }; }
    var key = normalizeShortcut(rawText);
    if (!key) { return { error: t("A shortcut is one character.") }; }
    for (var i = 0; i < SHORTCUT_ACTIONS.length; i++) {
      var action = SHORTCUT_ACTIONS[i];
      if (action.id !== actionID && state.keys[action.id] === key) {
        return { error: t("That key is already used by {action}.", { action: t(action.label) }) };
      }
    }
    return { key: key };
  }

  function loadShortcutKeys(saved) {
    var keys = copyDefaultKeys();
    if (!saved || typeof saved !== "object") { return keys; }
    var used = {};
    SHORTCUT_ACTIONS.forEach(function (action) {
      var key = normalizeShortcut(saved[action.id]);
      if (key && RESERVED_KEYS.indexOf(key) < 0 && !used[key]) {
        keys[action.id] = key;
        used[key] = true;
      }
    });
    // A default that collides with a loaded binding is not a valid set: start over.
    var seen = {};
    for (var i = 0; i < SHORTCUT_ACTIONS.length; i++) {
      var id = SHORTCUT_ACTIONS[i].id;
      if (seen[keys[id]]) { return copyDefaultKeys(); }
      seen[keys[id]] = true;
    }
    return keys;
  }

  // Theme is a view preference: auto follows prefers-color-scheme, light and
  // dark override it through the root data-theme attribute the CSS keys on.
  function applyTheme() {
    if (state.theme === "auto") {
      document.documentElement.removeAttribute("data-theme");
    } else {
      document.documentElement.setAttribute("data-theme", state.theme);
    }
    var select = document.getElementById("theme");
    if (select) { select.value = state.theme; }
  }

  document.getElementById("theme").addEventListener("change", function (event) {
    state.theme = event.target.value;
    applyTheme();
    savePrefs();
    announce(t("Theme: {theme}", { theme: t(state.theme === "auto" ? "Auto" : state.theme === "light" ? "Light" : "Dark") }));
  });
  applyTheme();
  updateShortcutUI();

  // The announcer is the screen-reader channel: visible messages also go to a
  // polite live region, cleared first so the same sentence is announced twice.
  function announce(message) {
    var node = document.getElementById("announcer");
    if (!node || !message) { return; }
    node.textContent = "";
    setTimeout(function () { node.textContent = String(message); }, 30);
  }

  // One visible status line and one announcement: action feedback uses both.
  function say(message) {
    stateLine.textContent = message;
    announce(message);
  }

  function updateShortcutUI() {
    var inputs = document.querySelectorAll(".shortcut-key");
    for (var i = 0; i < inputs.length; i++) {
      var input = inputs[i];
      var id = input.dataset.action;
      input.value = shortcutLabel(state.keys[id]);
      for (var j = 0; j < SHORTCUT_ACTIONS.length; j++) {
        if (SHORTCUT_ACTIONS[j].id === id) { input.setAttribute("aria-label", t(SHORTCUT_ACTIONS[j].aria)); }
      }
    }
    function set(id, value) {
      var node = document.getElementById(id);
      if (node) { node.setAttribute("aria-keyshortcuts", value); }
    }
    set("mode", shortcutLabel(state.keys.comment));
    set("inspect-mode", shortcutLabel(state.keys.inspect));
    set("fit", shortcutLabel(state.keys.fit) + " 0");
    set("minimap-toggle", shortcutLabel(state.keys.minimap));
    set("comments-toggle", shortcutLabel(state.keys.panel));
    set("shortcuts-open", shortcutLabel(state.keys.help));
    document.getElementById("mode").title = t("Click an element in an artboard to leave a comment ({key})", { key: shortcutLabel(state.keys.comment) });
    document.getElementById("inspect-mode").title = t("Click an element to measure it against the design system ({key})", { key: shortcutLabel(state.keys.inspect) });
    document.getElementById("fit").title = t("Fit every artboard to the window ({key} or 0)", { key: shortcutLabel(state.keys.fit) });
    document.getElementById("minimap-toggle").title = t("Show or hide the minimap ({key})", { key: shortcutLabel(state.keys.minimap) });
    document.getElementById("comments-toggle").title = t("Show or hide the comments panel ({key})", { key: shortcutLabel(state.keys.panel) });
    document.getElementById("shortcuts-open").title = t("Keyboard shortcuts ({key})", { key: shortcutLabel(state.keys.help) });
  }

  function rebindShortcut(input) {
    var actionID = input.dataset.action;
    var checked = validShortcutFor(actionID, input.value);
    var errorLine = document.getElementById("shortcuts-error");
    if (checked.error) {
      input.value = shortcutLabel(state.keys[actionID]);
      errorLine.textContent = checked.error;
      announce(checked.error);
      return;
    }
    if (checked.key === state.keys[actionID]) {
      errorLine.textContent = "";
      return;
    }
    state.keys[actionID] = checked.key;
    errorLine.textContent = "";
    savePrefs();
    updateShortcutUI();
    announce(t("Shortcut changed: {action} is now {key}", { action: actionLabel(actionID), key: shortcutLabel(checked.key) }));
  }

  var shortcutInputs = document.querySelectorAll(".shortcut-key");
  for (var si = 0; si < shortcutInputs.length; si++) {
    shortcutInputs[si].addEventListener("keydown", function (event) {
      if (event.ctrlKey || event.metaKey || event.altKey) { return; }
      if (event.key.length === 1) {
        // Rebinding happens on the key itself, not on blur: the old key
        // stops working at once and the new one starts.
        event.preventDefault();
        event.target.value = event.key;
        rebindShortcut(event.target);
        return;
      }
      // Tab is the keyboard's way out: it moves focus between the dialog's
      // controls and never becomes a binding.
      if (event.key === "Tab") { return; }
      // Enter, Escape and the arrows are reserved: they never become a
      // binding, and the dialog says so instead of closing or moving focus.
      if (RESERVED_KEYS.indexOf(event.key.toLowerCase()) >= 0) {
        event.preventDefault();
        event.stopPropagation();
        var reservedMessage = t("That key is reserved; choose another one.");
        document.getElementById("shortcuts-error").textContent = reservedMessage;
        announce(reservedMessage);
      }
    });
    shortcutInputs[si].addEventListener("change", function (event) { rebindShortcut(event.target); });
  }
  document.getElementById("shortcuts-reset").addEventListener("click", function () {
    state.keys = copyDefaultKeys();
    document.getElementById("shortcuts-error").textContent = "";
    savePrefs();
    updateShortcutUI();
    announce(t("Shortcuts reset to the defaults."));
  });

  function api(path, options) {
    return fetch(path, options || {}).then(function (response) {
      if (!response.ok) { return response.json().then(function (body) { throw new Error(body.error || response.statusText); }); }
      return response.json();
    });
  }

  function el(tag, props, children) {
    var node = document.createElement(tag);
    Object.keys(props || {}).forEach(function (key) { node[key] = props[key]; });
    (children || []).forEach(function (child) { node.appendChild(child); });
    return node;
  }

  function current() {
    for (var i = 0; i < state.designs.length; i++) { if (state.designs[i].slug === state.slug) { return state.designs[i]; } }
    return null;
  }

  // The size every artboard is drawn at: the manifest size by default, a
  // device preset, a custom pair, or (all) phone + tablet + manifest side by
  // side. The manifest itself never changes — this is view state only.
  var SIZE_PRESETS = {
    phone: { w: 390, h: 844, label: "Phone" },
    tablet: { w: 820, h: 1180, label: "Tablet" }
  };

  function sizeFor(artboard) {
    switch (state.sizeMode) {
      case "phone": return SIZE_PRESETS.phone;
      case "tablet": return SIZE_PRESETS.tablet;
      case "desktop": return { w: Math.max(320, stage.clientWidth - 16), h: artboard.height, label: "Desktop" };
      case "custom": return { w: state.sizeCustom.w, h: state.sizeCustom.h, label: "Custom" };
      default: return { w: artboard.width, h: artboard.height, label: "Manifest" };
    }
  }

  function sizeLabel(size) {
    return t(size.label) + " " + size.w + "×" + size.h;
  }

  // One label for the All sizes board, built from the presets so the frames,
  // the board header and the Quality headings never drift apart.
  function allSizesLabel(width, height) {
    return t("All sizes") + " (" + sizeLabel(SIZE_PRESETS.phone) + " · " + sizeLabel(SIZE_PRESETS.tablet) + " · " + t("Manifest") + " " + width + "×" + height + ")";
  }

  // The English size label and numbers stay on the frame so a language switch
  // can re-render the label without rebuilding the frame.
  function tagSize(frame, size) {
    frame.dataset.sizeLabel = size.label;
    frame.dataset.sizeW = String(size.w);
    frame.dataset.sizeH = String(size.h);
  }

  function frameSizeLabel(entry) {
    if (entry.sizeLabel === "All sizes") {
      return allSizesLabel(entry.sizeW, entry.sizeH);
    }
    if (entry.sizeLabel) { return t(entry.sizeLabel) + " " + entry.sizeW + "×" + entry.sizeH; }
    return entry.size || "";
  }

  function handoffLabel(status) {
    if (status === "in_progress") { return t("Implementing…"); }
    if (status === "sent") { return t("sent"); }
    if (status === "implemented") { return t("implemented"); }
    return status;
  }

  // The artboard header reads handoff state, so a live handoff change can redraw
  // it without rebuilding the board or its iframe.
  function renderBoardHead(head, design, artboard, handoffs) {
    handoffs = handoffs || { handoffs: {} };
    var entry = handoffs.handoffs && handoffs.handoffs[artboard.file];
    var chosen = handoffs.chosen === artboard.file;
    head.textContent = artboard.title;
    head.appendChild(el("small", { textContent: artboard.tradeoff }));
    if (!artboard.screenshot) {
      head.appendChild(el("small", { className: "gap", textContent: t("no screenshot") }));
    }
    if (chosen) {
      head.appendChild(el("span", { className: "badge", textContent: t("Chosen") }));
    } else if (handoffs.chosen) {
      head.appendChild(el("small", { className: "gap", textContent: t("alternative") }));
    }
    if (entry) {
      head.appendChild(el("span", { className: "badge", textContent: handoffLabel(entry.status) }));
    }
    if (entry && entry.previewUrl) {
      var compare = el("button", { className: "compare", type: "button", textContent: t("Compare") });
      compare.addEventListener("mousedown", function (event) { event.stopPropagation(); });
      compare.addEventListener("click", function () { compareWith(design, artboard, entry.previewUrl); });
      head.appendChild(compare);
    }
    if (!chosen) {
      var implement = el("button", { className: "handoff", type: "button", textContent: t("Implement this"), title: t("Choose this artboard for implementation and mark the handoff sent") });
      implement.addEventListener("mousedown", function (event) { event.stopPropagation(); });
      implement.addEventListener("click", function () { implementThis(design, artboard); });
      head.appendChild(implement);
    }
    var exportPng = el("button", { className: "export-png", type: "button", textContent: t("Export PNG"), title: t("Download {file} as a PNG at its own size (uses the browser's tab capture)", { file: artboard.file }) });
    exportPng.addEventListener("mousedown", function (event) { event.stopPropagation(); });
    exportPng.addEventListener("click", function () { exportArtboardPng(design, artboard); });
    head.appendChild(exportPng);
    var exportPdf = el("button", { className: "export-pdf", type: "button", textContent: t("Export PDF"), title: t("Print {file} at its own size; save it as PDF from the print dialog", { file: artboard.file }) });
    exportPdf.addEventListener("mousedown", function (event) { event.stopPropagation(); });
    exportPdf.addEventListener("click", function () { exportArtboardPdf(design, artboard); });
    head.appendChild(exportPdf);
    var exportLink = el("a", {
      textContent: t("Export HTML"),
      title: t("Download {file} exactly as it is on disk, without the inspector", { file: artboard.file }),
      href: "api/design/" + design.slug + "/export/" + artboard.file,
      download: artboard.file
    });
    exportLink.addEventListener("mousedown", function (event) { event.stopPropagation(); });
    head.appendChild(exportLink);
  }

  function render() {
    // A live update rebuilds every board: keeping a focus on a node that no longer
    // exists would leave the canvas dimmed and inert, so the focus ends first.
    if (state.focus) { exitFocus(true); }
    cancelBoardDrag();
    state.quality = {};
    state.qualityStale = false;
    designSelect.innerHTML = "";
    state.designs.forEach(function (design) {
      var option = el("option", { value: design.slug, textContent: design.slug + " - " + design.manifest.title });
      option.selected = design.slug === state.slug;
      designSelect.appendChild(option);
    });

    boards.innerHTML = "";
    applyLayout();
    if (state.system) {
      var systemFrame = el("iframe", { title: t("Design system") });
      systemFrame.setAttribute("sandbox", "allow-scripts");
      var systemSize = state.sizeMode === "all" ? { w: 1440, h: 900, label: "Manifest" } : sizeFor({ width: 1440, height: 900 });
      systemFrame.width = systemSize.w;
      systemFrame.height = systemSize.h;
      systemFrame.setAttribute("data-size", sizeLabel(systemSize));
      tagSize(systemFrame, systemSize);
      systemFrame.dataset.system = "true";
      systemFrame.src = state.system;
      var systemShield = el("div", { className: "shield", title: systemShieldTitle() });
      var systemBoard = el("div", { className: "board" }, [
        systemBoardHead(),
        el("div", { className: "frame-wrap" }, [systemFrame, systemShield])
      ]);
      bindShield(systemShield, systemBoard, systemShieldLabel());
      systemBoard.dataset.layoutKey = "system";
      boards.appendChild(systemBoard);
    }
    var design = current();
    if (!design) {
      if (!state.system) { say(t("no design in design/ yet")); }
      renderComments();
      renderQuality();
      renderParts();
      applyZoom();
      return;
    }

    design.manifest.artboards.forEach(function (artboard) {
      var handoffs = design.handoffs || { handoffs: {} };
      var chosen = handoffs.chosen === artboard.file;
      var frame = el("iframe", { title: artboard.title });
      // The artboard runs in a sandbox without allow-same-origin: the canvas cannot
      // read it, so the injected picker names the element it was clicked on.
      frame.setAttribute("sandbox", "allow-scripts");
      var drawn = sizeFor(artboard);
      frame.width = drawn.w;
      frame.height = drawn.h;
      frame.setAttribute("data-size", sizeLabel(drawn));
      tagSize(frame, drawn);
      frame.dataset.file = artboard.file;
      frame.dataset.slug = design.slug;
      frame.src = design.urls[artboard.file];

      // In navigation the shield owns the pointer: the wheel zooms, the drag pans
      // and a click focuses. In comment mode it goes away so the page receives the
      // click and its own inspector names the element.
      var shield = el("div", { className: "shield", title: artboardShieldTitle() });
      var pinBox = el("div", { className: "pins" });
      frame.__pins = pinBox;
      var wrapChildren = [el("div", { className: "frame-unit" }, [frame, pinBox])];
      if (state.sizeMode === "all") {
        // All sizes: the same artboard at phone, tablet and manifest widths
        // side by side inside this board. Each frame has its own unit and its
        // own pins box, so a coordinate measured inside one frame lands on it.
        [SIZE_PRESETS.phone, SIZE_PRESETS.tablet].forEach(function (preset) {
          var extra = el("iframe", { title: artboard.title + " (" + t(preset.label) + ")" });
          extra.setAttribute("sandbox", "allow-scripts");
          extra.width = preset.w;
          extra.height = preset.h;
          extra.setAttribute("data-size", sizeLabel(preset));
          tagSize(extra, preset);
          extra.dataset.file = artboard.file;
          extra.dataset.slug = design.slug;
          extra.src = design.urls[artboard.file];
          var extraPins = el("div", { className: "pins" });
          extra.__pins = extraPins;
          extra.addEventListener("load", function () {
            extra.contentWindow.postMessage({ type: "odachi:comment-mode", on: state.comment }, "*");
            extra.contentWindow.postMessage({ type: "odachi:inspect-mode", on: state.inspect }, "*");
            var live = current();
            if (live) { sendPins(live, extra, extraPins); }
          });
          wrapChildren.push(el("div", { className: "frame-unit" }, [extra, extraPins]));
        });
        drawn = { w: artboard.width, h: artboard.height, label: "Manifest" };
        frame.width = drawn.w;
        frame.height = drawn.h;
        frame.setAttribute("data-size", allSizesLabel(artboard.width, artboard.height));
        tagSize(frame, { label: "All sizes", w: artboard.width, h: artboard.height });
      }
      var wrap = el("div", { className: state.sizeMode === "all" ? "frame-wrap all-sizes" : "frame-wrap" }, wrapChildren.concat([shield]));
      frame.addEventListener("load", function () {
        frame.contentWindow.postMessage({ type: "odachi:comment-mode", on: state.comment }, "*");
        frame.contentWindow.postMessage({ type: "odachi:inspect-mode", on: state.inspect }, "*");
        var live = current();
        if (live) { sendPins(live, frame, pinBox); }
      });

      var head = el("h2");
      renderBoardHead(head, design, artboard, handoffs);
      var board = el("div", { className: chosen ? "board chosen" : "board" }, [head, wrap]);
      board.dataset.file = artboard.file;
      board.dataset.slug = design.slug;
      board.dataset.layoutKey = artboard.file;
      bindShield(shield, board, artboardShieldLabel(artboard.title));
      head.addEventListener("mousedown", function (event) { onBoardDragStart(event, board, artboard.file); });
      shield.addEventListener("mousedown", onDragStart);
      boards.appendChild(board);
    });

    // Append every board in flow first, seed free spots from that flow, then
    // position: the seed is the arrangement free mode starts from.
    seedFlowPositions();
    boards.querySelectorAll(".board").forEach(function (board) {
      placeBoard(board, board.dataset.layoutKey);
    });

    renderComments();
    renderQuality();
    renderParts();
    applyZoom();
  }

  // A resolved comment still says whether it was sent: the resolved filter must
  // not hide the delivery state a reviewer needs to know.
  function commentState(comment) {
    var delivery = t(comment.sentAt ? "sent" : "not sent");
    return comment.status === "resolved" ? t("resolved") + " · " + delivery : delivery;
  }

  // One review card for comments and parts: metadata, excerpt, extra nodes
  // (a screenshot), body, status line and actions. Both lists share it so a
  // change to the card contract happens once.
  function reviewCard(item, bodyText, extra, actions, options) {
    options = options || {};
    var children = [];
    children.push(el("div", { className: "meta comment-meta", textContent: item.file + " - " + (item.selector || t("page")) }));
    if (item.excerpt) {
      children.push(el("div", { className: "meta comment-excerpt", textContent: "“" + item.excerpt + "”" }));
    }
    (extra || []).forEach(function (node) { children.push(node); });
    children.push(el("div", { className: "comment-body", textContent: bodyText }));
    children.push(el("div", { className: "meta comment-status", textContent: commentState(item) + (item.createdAt ? " · " + item.createdAt : "") }));
    children.push(actions);
    var card = el("div", { className: "comment" + (options.className ? " " + options.className : ""), title: options.title || "" }, children);
    card.setAttribute("data-status", item.status);
    card.dataset.id = item.id;
    if (options.onClick) { card.addEventListener("click", options.onClick); }
    return card;
  }

  function reviewActions(item, resolve, reopen, copy) {
    var actions = el("div", { className: "actions" });
    if (item.status === "open") {
      var resolveButton = el("button", { type: "button", textContent: t("Resolve") });
      resolveButton.addEventListener("click", function (event) { event.stopPropagation(); resolve(item.id); });
      actions.appendChild(resolveButton);
    } else {
      var reopenButton = el("button", { type: "button", textContent: t("Reopen") });
      reopenButton.addEventListener("click", function (event) { event.stopPropagation(); reopen(item.id); });
      actions.appendChild(reopenButton);
    }
    var copyButton = el("button", { type: "button", textContent: t("Copy") });
    copyButton.addEventListener("click", function (event) { event.stopPropagation(); copy(item); });
    actions.appendChild(copyButton);
    return actions;
  }

  function renderComments() {
    var design = current();
    commentsBox.innerHTML = "";
    var list = design ? (design.comments.comments || []) : [];
    var open = 0, resolved = 0;
    list.forEach(function (comment) {
      if (comment.status === "open") { open++; } else { resolved++; }
    });
    var openFilter = document.getElementById("filter-open");
    var resolvedFilter = document.getElementById("filter-resolved");
    openFilter.textContent = t("Open ({count})", { count: open });
    resolvedFilter.textContent = t("Resolved ({count})", { count: resolved });
    openFilter.setAttribute("aria-pressed", String(state.commentFilter === "open"));
    resolvedFilter.setAttribute("aria-pressed", String(state.commentFilter === "resolved"));
    if (!design) {
      count.textContent = "";
      updateSendAllLabel();
      return;
    }

    list.forEach(function (comment) {
      if (comment.status !== state.commentFilter) { return; }
      var extra = [];
      if (comment.screenshot) {
        var name = String(comment.screenshot).split("/").pop();
        var shot = el("img", {
          className: "comment-shot",
          alt: t("Screenshot attached to the comment"),
          src: "api/design/" + design.slug + "/screenshots/" + encodeURIComponent(name),
          loading: "lazy"
        });
        shot.addEventListener("click", function (event) {
          event.stopPropagation();
          window.open(shot.src, "_blank", "noopener");
        });
        extra.push(shot);
      }
      var actions = reviewActions(comment, resolve_, reopen_, copyComment);
      var card = reviewCard(comment, comment.comment, extra, actions, {
        title: t("Click to show this comment's pin"),
        onClick: function () { jumpToComment(comment); }
      });
      commentsBox.appendChild(card);
    });
    count.textContent = t("{count} open", { count: open });
    if (!state.focus) { stateLine.textContent = t("{slug} - {count} comments", { slug: design.slug, count: list.length }); }
    updateSendAllLabel();
  }

  function updateSendAllLabel() {
    var design = current();
    var unsent = 0;
    if (design && design.comments && design.comments.comments) {
      design.comments.comments.forEach(function (comment) {
        if (comment.status === "open" && !comment.sentAt) { unsent++; }
      });
    }
    var button = document.getElementById("send-all");
    button.textContent = t("Send all ({count})", { count: unsent });
    button.disabled = unsent === 0;
  }

  // The Quality tab asks every artboard's injected inspector to run its
  // deterministic accessibility checks. Results are grouped per frame (All
  // sizes has one frame per size) and survive comment refreshes; a full render
  // clears them because the frames were rebuilt.
  var QUALITY_NAMES = { contrast: "Contrast", target: "Target size", alt: "Alt text", label: "Labels", heading: "Headings" };
  function qualityName(id) { return t(QUALITY_NAMES[id] || id); }

  function qualityKey(frame) {
    return (frame.dataset.file || "") + "|" + (frame.getAttribute("data-size") || "");
  }

  function findQualityFrame(key) {
    var frames = boards.querySelectorAll("iframe[data-file]");
    for (var i = 0; i < frames.length; i++) {
      if (qualityKey(frames[i]) === key) { return frames[i]; }
    }
    return null;
  }

  function runQualityChecks() {
    var frames = boards.querySelectorAll("iframe[data-file]");
    state.quality = {};
    state.qualityStale = false;
    state.qualityRun = (state.qualityRun || 0) + 1;
    var run = state.qualityRun;
    frames.forEach(function (frame) {
      var key = qualityKey(frame);
      state.quality[key] = { key: key, file: frame.dataset.file, size: frame.getAttribute("data-size") || "", sizeLabel: frame.dataset.sizeLabel || "", sizeW: frame.dataset.sizeW || "", sizeH: frame.dataset.sizeH || "", status: "pending", issues: [], checks: [], scanned: 0, capped: false, textScanned: 0, textCapped: false };
      try {
        frame.contentWindow.postMessage({ type: "odachi:quality" }, "*");
      } catch (error) {
        state.quality[key].status = "timeout";
      }
    });
    renderQuality();
    qualitySummaryAnnounce();
    setTimeout(function () {
      if (state.qualityRun !== run) { return; }
      var changed = false;
      Object.keys(state.quality).forEach(function (key) {
        if (state.quality[key].status === "pending") {
          state.quality[key].status = "timeout";
          changed = true;
        }
      });
      if (changed) {
        renderQuality();
        qualitySummaryAnnounce();
      }
    }, 4000);
  }

  // One completion announcement for the answer path and the timeout path: it
  // fires only when no frame is pending any more.
  function qualitySummaryAnnounce() {
    if (!Object.keys(state.quality).length) { return; }
    var pendingLeft = 0, totalFindings = 0, timedOut = 0;
    Object.keys(state.quality).forEach(function (key) {
      var entry = state.quality[key];
      if (entry.status === "pending") {
        pendingLeft++;
      } else if (entry.status === "timeout") {
        timedOut++;
      } else {
        totalFindings += entry.issues.length;
      }
    });
    if (pendingLeft) { return; }
    if (timedOut > 0) {
      announce(timedOut === 1
        ? t("Quality checks finished, but 1 artboard did not answer.")
        : t("Quality checks finished, but {count} artboards did not answer.", { count: timedOut }));
      return;
    }
    announce(totalFindings === 1
      ? t("Quality checks finished: 1 finding.")
      : t("Quality checks finished: {count} findings.", { count: totalFindings }));
  }

  // A frame that reloads in place is a new document: its old quality results
  // name elements that may no longer exist, so they are dropped, never shown
  // as if they still described the page.
  function forgetQuality(frame) {
    var key = qualityKey(frame);
    if (!state.quality[key]) { return; }
    delete state.quality[key];
    state.qualityStale = true;
    if (state.panelTab === "quality") { renderQuality(); }
  }

  // Quality findings arrive from the injected inspector as a kind plus variables;
  // the wording lives here so the same finding reads in English or Spanish.
  var FIELD_KINDS = {
    text: "text field", email: "email field", password: "password field", number: "number field",
    search: "search field", tel: "tel field", url: "url field", checkbox: "checkbox field",
    radio: "radio field", date: "date field"
  };

  function fieldKindLabel(field, type) {
    if (field === "select") { return t("select"); }
    if (field === "textarea") { return t("text area"); }
    var kind = type || "text";
    return FIELD_KINDS[kind] ? t(FIELD_KINDS[kind]) : t("{type} field", { type: kind });
  }

  function qualityIssueTitle(issue) {
    switch (issue.kind) {
      case "contrast": return t("Low contrast");
      case "targetSmall": return t("Small touch target");
      case "targetAdvised": return t("Touch target under 44 px");
      case "alt": return t("Image without alt text");
      case "label": return t("Form field without a label");
      case "heading": return t("Heading level skipped");
      default: return issue.title || issue.kind || "";
    }
  }

  function qualityIssueDetail(issue) {
    var v = issue.vars || {};
    switch (issue.kind) {
      case "contrast":
        return t("\"{text}\" is {ratio} : 1 ({foreground} on {background}); WCAG AA needs {needed} : 1{large}.", {
          text: v.text || "",
          ratio: v.ratio || "",
          foreground: v.foreground || "",
          background: v.background || "",
          needed: v.needed || 4.5,
          large: v.large ? t(" for large text") : ""
        });
      case "targetSmall":
        return t("{subject} is {width} × {height} px; WCAG 2.2 asks for {min} × {min} px, or enough space around it that a {min} px circle on it touches no other target.", v);
      case "targetAdvised":
        return t("{subject} is {width} × {height} px; {advised} × {advised} px is recommended for touch.", v);
      case "alt":
        return t("{source} has no alt attribute. Describe it, or use alt=\"\" if it is decorative.", { source: v.source || t("The image") });
      case "label":
        return t("The {field}{hint} has no label. Add a <label for>, aria-label or aria-labelledby; a placeholder is not a label.", {
          field: fieldKindLabel(v.field, v.type),
          hint: v.hint ? ' "' + v.hint + '"' : ""
        });
      case "heading":
        return t("h{level} \"{text}\" follows h{previous}: {missing} {is} missing.", {
          level: v.level,
          text: v.text || "",
          previous: v.previous,
          missing: v.missing || "",
          is: v.count === 1 ? t("is") : t("are")
        });
      default:
        return issue.detail || "";
    }
  }

  function renderQuality() {
    if (!qualityBox) { return; }
    qualityBox.innerHTML = "";
    var entries = Object.keys(state.quality).map(function (key) { return state.quality[key]; });
    var pending = 0, findings = 0, unmeasuredTotal = 0;
    entries.forEach(function (entry) {
      if (entry.status === "pending") { pending++; }
      if (entry.status === "done") {
        findings += entry.issues.length;
        (entry.checks || []).forEach(function (check) { unmeasuredTotal += check.skipped || 0; });
      }
    });
    var runButton = document.getElementById("quality-run");
    var summary = document.getElementById("quality-summary");
    if (runButton) {
      runButton.textContent = pending ? t("Running…") : t("Run checks");
      runButton.disabled = pending > 0;
    }
    if (summary) {
      summary.textContent = entries.length
        ? findings + " " + t(findings === 1 ? "finding" : "findings")
          + (unmeasuredTotal ? " · " + unmeasuredTotal + " " + t("unmeasured") : "")
          + (pending ? " · " + pending + " " + t("checking…") : "")
        : "";
    }
    if (!boards.querySelectorAll("iframe[data-file]").length) {
      qualityBox.appendChild(el("p", { className: "meta", textContent: t("No artboard to check yet.") }));
      return;
    }
    if (!entries.length) {
      if (state.qualityStale) {
        qualityBox.appendChild(el("p", { className: "meta", textContent: t("An artboard reloaded; run checks again to refresh its findings.") }));
      }
      qualityBox.appendChild(el("p", { className: "meta", textContent: t("Run checks to scan contrast, alt text, labels, heading order and target size in every artboard.") }));
      return;
    }
    if (state.qualityStale) {
      qualityBox.appendChild(el("p", { className: "meta", textContent: t("An artboard reloaded; run checks again to refresh its findings.") }));
    }
    entries.forEach(function (entry) {
      var section = el("section", { className: "quality-board" });
      section.appendChild(el("h4", { textContent: entry.file + " · " + frameSizeLabel(entry) }));
      if (entry.status === "pending") {
        section.appendChild(el("div", { className: "meta", textContent: t("Checking…") }));
        qualityBox.appendChild(section);
        return;
      }
      if (entry.status === "timeout") {
        section.appendChild(el("div", { className: "meta", textContent: t("No answer from the artboard; reload it and run checks again.") }));
        qualityBox.appendChild(section);
        return;
      }
      var chips = el("div", { className: "quality-chips" });
      var declared = 0;
      var unmeasured = 0;
      (entry.checks || []).forEach(function (check) {
        declared += check.count + check.advice;
        unmeasured += check.skipped || 0;
        var chip = el("span");
        if (check.count > 0) {
          chip.className = "quality-chip fail";
          chip.textContent = qualityName(check.id) + ": " + check.count + " " + t(check.count === 1 ? "problem" : "problems");
        } else if (check.advice > 0) {
          chip.className = "quality-chip advice";
          chip.textContent = qualityName(check.id) + ": " + check.advice + " " + t("advice");
        } else if ((check.skipped || 0) > 0) {
          chip.className = "quality-chip advice";
          chip.textContent = qualityName(check.id) + ": " + check.skipped + " " + t("unmeasured");
        } else {
          chip.className = "quality-chip ok";
          chip.textContent = qualityName(check.id) + ": " + t("ok");
        }
        chips.appendChild(chip);
      });
      section.appendChild(chips);
      if (unmeasured > 0) {
        var unmeasuredText = unmeasured === 1
          ? t("Contrast could not be measured on 1 text element (a gradient, transparency or an unreadable color is in the way).")
          : t("Contrast could not be measured on {count} text elements (a gradient, transparency or an unreadable color is in the way).", { count: unmeasured });
        section.appendChild(el("div", { className: "meta", textContent: unmeasuredText }));
      }
      if (entry.capped) {
        section.appendChild(el("div", { className: "meta", textContent: t("Only the first {count} elements were checked (the artboard has more).", { count: entry.scanned }) }));
      }
      if (entry.textCapped) {
        section.appendChild(el("div", { className: "meta", textContent: t("Only the first {count} text elements were checked for contrast.", { count: entry.textScanned }) }));
      }
      entry.issues.forEach(function (issue) {
        var title = qualityIssueTitle(issue);
        var detail = qualityIssueDetail(issue);
        var card = el("div", { className: "quality-issue" });
        card.setAttribute("data-severity", issue.severity);
        card.appendChild(el("div", { className: "quality-title", textContent: title + " · " + issue.selector }));
        if (issue.excerpt) {
          card.appendChild(el("div", { className: "meta", textContent: "“" + issue.excerpt + "”" }));
        }
        card.appendChild(el("div", { className: "quality-detail", textContent: detail }));
        var actions = el("div", { className: "actions" });
        var show = el("button", { type: "button", textContent: t("Show") });
        show.addEventListener("click", function () { showQualityIssue(entry, issue); });
        actions.appendChild(show);
        var ask = el("button", { type: "button", textContent: t("Comment") });
        ask.addEventListener("click", function () { commentOnIssue(entry, issue); });
        actions.appendChild(ask);
        card.appendChild(actions);
        section.appendChild(card);
      });
      if (entry.status === "done" && !entry.issues.length) {
        section.appendChild(el("div", { className: "meta", textContent: t("No findings.") }));
      } else if (declared > entry.issues.length) {
        section.appendChild(el("div", { className: "meta", textContent: t("Showing {shown} of {total} findings; fix these and run checks again.", { shown: entry.issues.length, total: declared }) }));
      }
      qualityBox.appendChild(section);
    });
  }

  function showQualityIssue(entry, issue) {
    var frame = findQualityFrame(entry.key);
    if (!frame) { say(t("that artboard is no longer on the canvas")); return; }
    frame.contentWindow.postMessage({ type: "odachi:quality-show", selector: issue.selector }, "*");
  }

  function commentOnIssue(entry, issue) {
    state.pending = { file: entry.file, selector: issue.selector, excerpt: (issue.excerpt || "").slice(0, 80) };
    target.textContent = entry.file + " - " + issue.selector;
    text.value = qualityIssueTitle(issue) + ": " + qualityIssueDetail(issue);
    clearShot();
    popover.style.display = "block";
    popover.style.left = "24px";
    popover.style.top = "96px";
    text.focus();
  }

  // Parts are partial implementation requests: one element of an artboard,
  // saved in design/<slug>/parts.json and sent through the same design queue
  // as a comment when a session is open.
  function renderParts() {
    if (!partsBox) { return; }
    partsBox.innerHTML = "";
    var design = current();
    var countLine = document.getElementById("parts-count");
    var sendButton = document.getElementById("parts-send");
    if (!design) {
      if (countLine) { countLine.textContent = ""; }
      if (sendButton) { sendButton.textContent = t("Send ({count})", { count: 0 }); sendButton.disabled = true; }
      return;
    }
    var list = (design.parts && design.parts.parts) || [];
    var open = 0, unsent = 0;
    list.forEach(function (part) {
      if (part.status === "open") { open++; }
      if (part.status === "open" && !part.sentAt) { unsent++; }
    });
    if (countLine) { countLine.textContent = list.length ? t("{open} open · {total} total", { open: open, total: list.length }) : ""; }
    if (sendButton) {
      sendButton.textContent = t("Send ({count})", { count: unsent });
      sendButton.disabled = unsent === 0;
    }
    if (!list.length) {
      partsBox.appendChild(el("p", { className: "meta", textContent: t("No parts yet. In Comment mode click an element in an artboard and choose Implement only this.") }));
      return;
    }
    list.forEach(function (part) {
      var actions = reviewActions(part, resolvePart_, reopenPart_, copyPart);
      partsBox.appendChild(reviewCard(part, part.note, [], actions, {
        className: "part",
        title: t("Partial implementation request")
      }));
    });
  }

  function newPartID() {
    var bytes = new Uint8Array(4);
    if (window.crypto && window.crypto.getRandomValues) {
      window.crypto.getRandomValues(bytes);
    } else {
      for (var i = 0; i < bytes.length; i++) { bytes[i] = Math.floor(Math.random() * 256); }
    }
    return Array.prototype.map.call(bytes, function (b) { return ("0" + b.toString(16)).slice(-2); }).join("");
  }

  function savePart() {
    if (!state.pending || state.partPending) { return; }
    state.partPending = true;
    var button = document.getElementById("part");
    button.disabled = true;
    if (!state.pending.partId) { state.pending.partId = newPartID(); }
    var note = text.value.trim() || t("Implement only this element.");
    api("api/design/" + state.slug + "/parts", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        id: state.pending.partId,
        file: state.pending.file,
        selector: state.pending.selector,
        excerpt: state.pending.excerpt,
        note: note,
        send: true
      })
    }).then(function (reply) {
      var part = reply && reply.part ? reply.part : {};
      popover.style.display = "none";
      state.pending = null;
      clearShot();
      var message;
      if (part.sentAt) {
        message = t("part sent: {selector}", { selector: part.selector });
      } else if (reply && reply.queueError) {
        message = t("part saved, not queued: {error}", { error: reply.queueError });
      } else if (reply && reply.session) {
        message = t("part saved; send it with Send in Parts");
      } else {
        message = t("part saved; this canvas has no session to send it to");
      }
      return refreshPanels().then(function () {
        setPanelTab("parts");
        say(message);
      });
    }).catch(function (error) {
      say(error.message);
    }).then(function () {
      state.partPending = false;
      button.disabled = false;
    });
  }

  function sendParts() {
    api("api/design/" + state.slug + "/parts/send", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: "{}"
    }).then(function (result) {
      var message = result.session ? t("{count} part(s) sent", { count: result.queued }) : t("saved; no session to send them to");
      return refreshPanels().then(function () { say(message); });
    }).catch(function (error) { say(error.message); });
  }

  function resolvePart_(id) {
    api("api/design/" + state.slug + "/parts/" + id, { method: "POST", headers: { "Content-Type": "application/json" }, body: "{}" })
      .then(refreshPanels)
      .catch(function (error) { say(error.message); });
  }

  function reopenPart_(id) {
    api("api/design/" + state.slug + "/parts/" + id + "/reopen", { method: "POST", headers: { "Content-Type": "application/json" }, body: "{}" })
      .then(refreshPanels)
      .catch(function (error) { say(error.message); });
  }

  function copyPart(part) {
    copyToClipboard(part.file + " - " + part.selector + "\n" + part.note, t("copied part {id}", { id: part.id }));
  }

  function setPanelTab(tab) {
    state.panelTab = tab === "quality" || tab === "parts" ? tab : "comments";
    var tabs = { comments: "tab-comments", quality: "tab-quality", parts: "tab-parts" };
    var panels = { comments: "comments-panel", quality: "quality-panel", parts: "parts-panel" };
    Object.keys(tabs).forEach(function (name) {
      document.getElementById(tabs[name]).setAttribute("aria-selected", String(state.panelTab === name));
      document.getElementById(panels[name]).hidden = state.panelTab !== name;
    });
    if (state.panelTab === "quality") {
      if (!Object.keys(state.quality).length) {
        runQualityChecks();
      } else {
        renderQuality();
      }
    }
    if (state.panelTab === "parts") { renderParts(); }
  }

  function jumpToComment(comment) {
    var pin = boards.querySelector('.pin[data-id="' + comment.id + '"]');
    if (pin) {
      var board = pin.closest(".board");
      if (board) { board.scrollIntoView({ block: "center", inline: "center" }); }
      pin.classList.add("flash");
      setTimeout(function () { pin.classList.remove("flash"); }, 1200);
      return;
    }
    var frames = boards.querySelectorAll("iframe[data-file]");
    for (var i = 0; i < frames.length; i++) {
      if (frames[i].dataset.file === comment.file) {
        frames[i].scrollIntoView({ block: "center", inline: "center" });
        break;
      }
    }
    say(t("no pin visible for comment {id}", { id: comment.id }));
  }

  function copyToClipboard(text, okMessage) {
    function fallback() {
      var area = el("textarea", { value: text });
      area.style.position = "fixed";
      area.style.opacity = "0";
      document.body.appendChild(area);
      area.select();
      var ok = false;
      try { ok = document.execCommand("copy"); } catch (error) { ok = false; }
      document.body.removeChild(area);
      say(ok ? okMessage : t("could not copy"));
    }
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(function () {
        say(okMessage);
      }, fallback);
    } else {
      fallback();
    }
  }

  function copyComment(comment) {
    var text = comment.file + (comment.selector ? " - " + comment.selector : "") + "\n" + comment.comment;
    copyToClipboard(text, t("copied comment {id}", { id: comment.id }));
  }

  // The layout is view state the server keeps: row/column/grid are classes on
  // #boards, free positions each board absolutely. A saved position the
  // manifest no longer lists is ignored, never thrown.
  function applyLayout() {
    var mode = (state.layout && state.layout.arrangement) || "row";
    boards.classList.remove("layout-row", "layout-column", "layout-grid", "layout-free");
    boards.classList.add("layout-" + mode);
    var select = document.getElementById("layout-mode");
    if (select) { select.value = mode; }
  }

  // In free mode every board is absolute from its first render. A board with
  // no saved position takes its flow spot measured BEFORE any board leaves
  // the flow (seedFlowPositions runs on the appended, still-in-flow boards),
  // so left/top always mean one space: the one placeBoard restores and the
  // drag persists. Measuring after the first board goes absolute would stack
  // the rest on the origin.
  function placeBoard(board, key) {
    if (!state.layout || state.layout.arrangement !== "free") { return; }
    board.style.position = "absolute";
    var pos = state.layout.positions && state.layout.positions[key];
    if (pos) {
      board.style.left = pos.x + "px";
      board.style.top = pos.y + "px";
      return;
    }
    if (state.flowSpots && state.flowSpots[key]) {
      board.style.left = state.flowSpots[key].x + "px";
      board.style.top = state.flowSpots[key].y + "px";
    }
  }

  function seedFlowPositions() {
    state.flowSpots = {};
    boards.querySelectorAll(".board").forEach(function (board) {
      var key = board.dataset.layoutKey;
      if (key) { state.flowSpots[key] = { x: board.offsetLeft, y: board.offsetTop }; }
    });
  }

  function loadLayout(slug) {
    state.layout = { version: 1, arrangement: "row", positions: {} };
    state.layoutLoaded = false;
    if (!slug) { applyLayout(); return Promise.resolve(); }
    return api("api/design/" + slug + "/layout").then(function (layout) {
      if (state.slug !== slug) { return; }
      state.layout = layout || state.layout;
      state.layoutLoaded = true;
      applyLayout();
    }).catch(function (error) {
      // A failed read is not "no layout": saveLayout refuses to overwrite
      // what it could not read, so one transport error cannot erase it.
      say(t("layout not loaded: {error}", { error: error.message }));
      applyLayout();
    });
  }

  function saveLayout() {
    if (!state.slug || !state.layoutLoaded) { return; }
    api("api/design/" + state.slug + "/layout", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(state.layout)
    }).catch(function (error) { say(error.message); });
  }

  function blurControl() {
    var active = document.activeElement;
    if (active && active !== document.body && typeof active.blur === "function") { active.blur(); }
  }

  // In free mode the board header drags the board: on release the new spot is
  // the layout the server keeps. Dragging never starts in another mode, and
  // comments/inspect keep their clicks.
  function onBoardDragStart(event, board, key) {
    if (!state.layout || state.layout.arrangement !== "free" || state.focus || state.comment || state.inspect || event.button !== 0) { return; }
    blurControl();
    event.preventDefault();
    event.stopPropagation();
    state.boardDrag = {
      board: board, key: key,
      startX: event.clientX, startY: event.clientY,
      left: board.offsetLeft,
      top: board.offsetTop,
      scale: state.zoom || 1
    };
    board.classList.add("dragging");
    document.body.classList.add("layout-drag");
    document.addEventListener("mousemove", onBoardDragMove);
    document.addEventListener("mouseup", onBoardDragEnd);
  }

  // A render mid-drag destroys the dragged node: end the drag without
  // saving, so a refresh can never persist a position nobody saw.
  function cancelBoardDrag() {
    if (!state.boardDrag) { return; }
    document.removeEventListener("mousemove", onBoardDragMove);
    document.removeEventListener("mouseup", onBoardDragEnd);
    if (state.boardDrag.board) { state.boardDrag.board.classList.remove("dragging"); }
    state.boardDrag = null;
    document.body.classList.remove("layout-drag");
  }

  function onBoardDragMove(event) {
    var drag = state.boardDrag;
    if (!drag) { return; }
    var dx = (event.clientX - drag.startX) / drag.scale;
    var dy = (event.clientY - drag.startY) / drag.scale;
    drag.board.style.left = Math.round(drag.left + dx) + "px";
    drag.board.style.top = Math.round(drag.top + dy) + "px";
  }

  function onBoardDragEnd() {
    document.removeEventListener("mousemove", onBoardDragMove);
    document.removeEventListener("mouseup", onBoardDragEnd);
    var drag = state.boardDrag;
    state.boardDrag = null;
    document.body.classList.remove("layout-drag");
    if (!drag) { return; }
    drag.board.classList.remove("dragging");
    if (!state.layout.positions) { state.layout.positions = {}; }
    state.layout.positions[drag.key] = {
      x: parseInt(drag.board.style.left || "0", 10) || 0,
      y: parseInt(drag.board.style.top || "0", 10) || 0
    };
    saveLayout();
  }

  // Leaving free freezes every board where it sits (offset space, the same
  // one placeBoard restores), so re-entering free puts each board back.
  function snapshotPositions() {
    if (!state.layout.positions) { state.layout.positions = {}; }
    boards.querySelectorAll(".board").forEach(function (board) {
      var key = board.dataset.layoutKey;
      if (!key) { return; }
      state.layout.positions[key] = { x: board.offsetLeft, y: board.offsetTop };
    });
  }

  document.getElementById("size-mode").addEventListener("change", function (event) {
    state.sizeMode = event.target.value;
    document.getElementById("size-custom").style.display = state.sizeMode === "custom" ? "inline-flex" : "none";
    render();
    if (state.autoFit) { fitAll(); } else { savePrefs(); }
  });

  function clampSize(value, fallback) {
    var n = parseInt(value, 10);
    if (isNaN(n)) { return fallback; }
    return Math.max(240, Math.min(2560, n));
  }

  ["size-custom-w", "size-custom-h"].forEach(function (id) {
    document.getElementById(id).addEventListener("change", function (event) {
      state.sizeCustom = {
        w: clampSize(document.getElementById("size-custom-w").value, state.sizeCustom.w),
        h: clampSize(document.getElementById("size-custom-h").value, state.sizeCustom.h)
      };
      event.target.value = id === "size-custom-w" ? state.sizeCustom.w : state.sizeCustom.h;
      if (state.sizeMode === "custom") {
        render();
        if (state.autoFit) { fitAll(); } else { savePrefs(); }
      } else {
        savePrefs();
      }
    });
  });

  document.getElementById("layout-mode").addEventListener("change", function (event) {
    if (state.layout.arrangement === "free" && event.target.value !== "free") {
      snapshotPositions();
    }
    if (event.target.value === "free" && state.layout.arrangement !== "free") {
      // Entering free snapshots the flow the boards sit in right now, so the
      // first free render starts from the arrangement the person already
      // sees instead of the origin.
      snapshotPositions();
    }
    state.layout.arrangement = event.target.value;
    saveLayout();
    render();
    if (state.autoFit) { fitAll(); } else { savePrefs(); }
  });

  // The minimap is a map, not a second editor: every board is drawn in its
  // layout position, the visible viewport is outlined, and a click or drag there
  // only moves the view.
  function updateMinimap() {
    if (!minimapBox || !minimapMap) { return; }
    if (!state.minimap || state.focus || compareOpen()) {
      minimapBox.hidden = true;
      return;
    }
    var boardsRect = boards.getBoundingClientRect();
    var zoom = state.zoom || 1;
    var design = current();
    var chosen = design && design.handoffs ? (design.handoffs.chosen || "") : "";
    var items = [];
    var minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
    var all = boards.querySelectorAll(".board");
    for (var i = 0; i < all.length; i++) {
      var board = all[i];
      var rect = board.getBoundingClientRect();
      var x = (rect.left - boardsRect.left) / zoom;
      var y = (rect.top - boardsRect.top) / zoom;
      var w = rect.width / zoom;
      var h = rect.height / zoom;
      if (w <= 0 || h <= 0) { continue; }
      var h2 = board.querySelector("h2");
      var title = h2 && h2.firstChild ? h2.firstChild.textContent : "";
      var key = board.dataset.layoutKey || board.dataset.file || "";
      items.push({ x: x, y: y, w: w, h: h, title: title, chosen: key === chosen });
      minX = Math.min(minX, x);
      minY = Math.min(minY, y);
      maxX = Math.max(maxX, x + w);
      maxY = Math.max(maxY, y + h);
    }
    if (!items.length) {
      minimapBox.hidden = true;
      return;
    }
    var mapRect = minimapMap.getBoundingClientRect();
    var mw = mapRect.width || 184;
    var mh = mapRect.height || 110;
    var worldW = Math.max(1, maxX - minX);
    var worldH = Math.max(1, maxY - minY);
    var scale = Math.min(mw / worldW, mh / worldH);
    var offX = (mw - worldW * scale) / 2 - minX * scale;
    var offY = (mh - worldH * scale) / 2 - minY * scale;
    minimapTransform = { scale: scale, offX: offX, offY: offY };

    minimapMap.innerHTML = "";
    items.forEach(function (item) {
      var node = document.createElement("span");
      node.className = item.chosen ? "minimap-board chosen" : "minimap-board";
      node.style.left = Math.round(item.x * scale + offX) + "px";
      node.style.top = Math.round(item.y * scale + offY) + "px";
      node.style.width = Math.max(2, Math.round(item.w * scale)) + "px";
      node.style.height = Math.max(2, Math.round(item.h * scale)) + "px";
      if (item.title) { node.title = item.title; }
      minimapMap.appendChild(node);
    });

    var view = document.createElement("b");
    view.className = "minimap-view";
    var vx = stage.scrollLeft / zoom;
    var vy = stage.scrollTop / zoom;
    var vw = stage.clientWidth / zoom;
    var vh = stage.clientHeight / zoom;
    view.style.left = Math.round(vx * scale + offX) + "px";
    view.style.top = Math.round(vy * scale + offY) + "px";
    view.style.width = Math.max(4, Math.round(vw * scale)) + "px";
    view.style.height = Math.max(4, Math.round(vh * scale)) + "px";
    minimapMap.appendChild(view);
    minimapBox.hidden = false;
  }

  function setMinimap(on) {
    state.minimap = on;
    document.getElementById("minimap-toggle").setAttribute("aria-pressed", String(on));
    updateMinimap();
    savePrefs();
  }

  function setPanelCollapsed(collapsed) {
    state.panelCollapsed = collapsed;
    document.body.classList.toggle("panel-collapsed", collapsed);
    document.getElementById("comments-toggle").setAttribute("aria-pressed", String(!collapsed));
    if (state.autoFit && !state.focus) {
      fitAll();
    } else {
      updateMinimap();
      savePrefs();
    }
  }

  document.getElementById("minimap-toggle").addEventListener("click", function () { setMinimap(!state.minimap); });
  document.getElementById("comments-toggle").addEventListener("click", function () { setPanelCollapsed(!state.panelCollapsed); });
  document.getElementById("tab-comments").addEventListener("click", function () { setPanelTab("comments"); });
  document.getElementById("tab-quality").addEventListener("click", function () { setPanelTab("quality"); });
  document.getElementById("tab-parts").addEventListener("click", function () { setPanelTab("parts"); });
  document.getElementById("quality-run").addEventListener("click", runQualityChecks);

  function moveViewToMinimap(event) {
    if (!minimapTransform || state.focus) { return; }
    var rect = minimapMap.getBoundingClientRect();
    var worldX = (event.clientX - rect.left - minimapTransform.offX) / minimapTransform.scale;
    var worldY = (event.clientY - rect.top - minimapTransform.offY) / minimapTransform.scale;
    stage.scrollLeft = worldX * state.zoom - stage.clientWidth / 2;
    stage.scrollTop = worldY * state.zoom - stage.clientHeight / 2;
    state.autoFit = false;
    updateMinimap();
    savePrefs();
  }

  function onMinimapUp() {
    document.removeEventListener("mousemove", moveViewToMinimap);
    document.removeEventListener("mouseup", onMinimapUp);
  }

  minimapMap.addEventListener("mousedown", function (event) {
    if (event.button !== 0 || !minimapTransform) { return; }
    event.preventDefault();
    moveViewToMinimap(event);
    document.addEventListener("mousemove", moveViewToMinimap);
    document.addEventListener("mouseup", onMinimapUp);
  });

  function applyZoom() {
    boards.style.transform = "scale(" + state.zoom + ")";
    document.getElementById("zoom").textContent = Math.round(state.zoom * 100) + "%";
    updateMinimap();
  }

  // Zooms around one screen point: the world point under the pointer stays
  // where it is, instead of sliding away from the top-left corner.
  function zoomAt(clientX, clientY, nextZoom) {
    if (state.focus) { return; }
    nextZoom = clampZoom(nextZoom);
    if (Math.abs(nextZoom - state.zoom) < 0.0001) { return; }
    var rect = stage.getBoundingClientRect();
    var px = clientX - rect.left;
    var py = clientY - rect.top;
    var worldX = (stage.scrollLeft + px) / state.zoom;
    var worldY = (stage.scrollTop + py) / state.zoom;
    state.zoom = nextZoom;
    applyZoom();
    stage.scrollLeft = worldX * state.zoom - px;
    stage.scrollTop = worldY * state.zoom - py;
    state.autoFit = false;
    savePrefs();
  }

  function zoomCenter(factor) {
    var rect = stage.getBoundingClientRect();
    zoomAt(rect.left + stage.clientWidth / 2, rect.top + stage.clientHeight / 2, state.zoom * factor);
  }

  // Fit reads the real bounding box of every board, so a column, grid or free
  // arrangement fits on both axes instead of only the widest artboard.
  function fitAll() {
    if (state.focus || !boards.firstChild) { return; }
    var width = boards.scrollWidth;
    var height = boards.scrollHeight;
    if (!width || !height) { return; }
    state.zoom = clampZoom(Math.min(1, stage.clientWidth / width, stage.clientHeight / height));
    applyZoom();
    stage.scrollLeft = 0;
    stage.scrollTop = 0;
    state.autoFit = true;
    savePrefs();
  }

  // Compare shows the direction beside what it became: the artboard on the left,
  // the running app on the right, both at the artboard's own size. When the pair
  // is wider than the window, Scale to fit shrinks both together. The app may
  // refuse to be framed, so the open-in-a-tab link is always there.
  function compareWith(design, artboard, previewUrl) {
    var artboardFrame = document.getElementById("compare-artboard");
    var appFrame = document.getElementById("compare-app");
    state.compare = { width: artboard.width, height: artboard.height, restore: document.activeElement };
    artboardFrame.width = artboard.width;
    artboardFrame.height = artboard.height;
    appFrame.width = artboard.width;
    appFrame.height = artboard.height;
    artboardFrame.src = design.urls[artboard.file];
    appFrame.src = previewUrl;
    document.getElementById("compare-open").href = previewUrl;
    document.getElementById("compare-fit").checked = false;
    compareBox.style.display = "flex";
    layoutCompare();
    updateMinimap();
    document.getElementById("compare-back").focus();
  }

  function closeCompare() {
    var restore = state.compare && state.compare.restore;
    compareBox.style.display = "none";
    state.compare = null;
    updateMinimap();
    if (restore && document.contains(restore) && typeof restore.focus === "function") { restore.focus(); }
  }

  // Keeps Tab and Shift+Tab inside the modal Compare dialog: focus leaves the
  // last control to the first and comes back from the first to the last.
  function trapFocus(container, event) {
    var nodes = container.querySelectorAll('a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), iframe, [tabindex]:not([tabindex="-1"])');
    var focusable = [];
    for (var i = 0; i < nodes.length; i++) {
      if (nodes[i].getClientRects().length > 0) { focusable.push(nodes[i]); }
    }
    if (!focusable.length) { return; }
    var first = focusable[0];
    var last = focusable[focusable.length - 1];
    var active = document.activeElement;
    if (event.shiftKey) {
      if (active === first || !container.contains(active)) {
        event.preventDefault();
        last.focus();
      }
    } else if (active === last) {
      event.preventDefault();
      first.focus();
    }
  }

  // The keydown trap cannot see Tab pressed inside a cross-origin iframe, so a
  // focus that lands outside Compare while it is open is brought back in.
  document.addEventListener("focusin", function (event) {
    if (!compareOpen() || compareBox.contains(event.target)) { return; }
    var first = compareBox.querySelector('button:not([disabled]), a[href], input:not([disabled]), iframe');
    if (first) { first.focus(); }
  });

  function layoutCompare() {
    var compare = state.compare;
    if (!compare) { return; }
    var scroll = document.getElementById("compare-scroll");
    var sizer = document.getElementById("compare-sizer");
    var panes = document.getElementById("compare-panes");
    var field = document.getElementById("compare-fit-field");
    var fit = document.getElementById("compare-fit");
    var gap = 12;
    var padding = 24;
    var neededWidth = compare.width * 2 + gap;
    var available = Math.max(1, scroll.clientWidth - padding);
    var wide = neededWidth > available;
    field.style.display = wide ? "inline-flex" : "none";
    if (!wide) { fit.checked = false; }
    var scale = wide && fit.checked ? Math.max(0.05, available / neededWidth) : 1;
    panes.style.transform = scale === 1 ? "none" : "scale(" + scale.toFixed(3) + ")";
    sizer.style.width = scale === 1 ? "" : Math.ceil(neededWidth * scale) + "px";
    sizer.style.height = scale === 1 ? "" : Math.ceil(panes.offsetHeight * scale) + "px";
  }

  // Export: the sandboxed artboard cannot be read as pixels, so PNG uses the
  // browser's own tab capture (getDisplayMedia) and PDF uses its print dialog.
  // Neither uploads anything: the artboard is prepared in this page at its own
  // size and the browser does the rest.
  var exportingPng = false;
  var exportingPdf = false;
  var printCleanup = null;

  // withTimeout makes one browser wait settle: a stopped screen share or a frame
  // that never paints must not leave the canvas hidden forever.
  function withTimeout(promise, ms, message) {
    return new Promise(function (resolve, reject) {
      var timer = setTimeout(function () { reject(new Error(message)); }, ms);
      promise.then(function (value) {
        clearTimeout(timer);
        resolve(value);
      }, function (error) {
        clearTimeout(timer);
        reject(error);
      });
    });
  }

  function waitForPaint() {
    return new Promise(function (resolve) {
      if (window.requestAnimationFrame) {
        window.requestAnimationFrame(function () {
          window.requestAnimationFrame(function () { resolve(); });
        });
      } else {
        setTimeout(resolve, 50);
      }
    });
  }

  function nextVideoFrame(video) {
    var frame = new Promise(function (resolve) {
      if (video.requestVideoFrameCallback) {
        video.requestVideoFrameCallback(function () { resolve(); });
      } else {
        setTimeout(resolve, 100);
      }
    });
    return withTimeout(frame, 1500, t("The capture did not paint a frame in time."));
  }

  function downloadBlob(blob, name) {
    var url = window.URL.createObjectURL(blob);
    var link = el("a", { href: url, download: name });
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    setTimeout(function () { window.URL.revokeObjectURL(url); }, 1000);
  }

  // PNG export has three stages, each with one owner for its browser
  // dependency and its cleanup obligation:
  //   1. stageExportFrame: an offscreen sandboxed copy of the artboard at its
  //      own size, plus a served check (a frame's load event also fires for an
  //      error page).
  //   2. captureExportFrame: negotiate the tab capture and wait until it has
  //      painted the staged frame, racing the track's ended event.
  //   3. cropExportFrame: crop the captured frame to the artboard rectangle and
  //      encode it as PNG.
  function stageExportFrame(design, artboard) {
    var stage = document.getElementById("export-stage");
    stage.innerHTML = "";
    var frame = el("iframe", { title: "Export " + artboard.title });
    frame.setAttribute("sandbox", "allow-scripts");
    frame.width = artboard.width;
    frame.height = artboard.height;
    frame.style.width = artboard.width + "px";
    frame.style.height = artboard.height + "px";
    var loaded = new Promise(function (resolve) {
      frame.addEventListener("load", resolve, { once: true });
    });
    stage.appendChild(frame);
    frame.src = design.urls[artboard.file];
    var served = fetch(design.urls[artboard.file], { cache: "no-store" }).then(function (response) {
      if (!response.ok) {
        return { error: t("The artboard answered HTTP {status}.", { status: response.status }) };
      }
      return {};
    }, function (error) {
      return { error: (error && error.message) || t("the artboard could not be read") };
    });
    return { frame: frame, loaded: loaded, served: served };
  }

  function captureExportFrame(stream, staged) {
    var track = stream.getVideoTracks()[0];
    if (!track || track.readyState === "ended") {
      return Promise.reject(new Error(t("The capture stopped before the artboard could be read.")));
    }
    var stopped = new Promise(function (_, reject) {
      track.addEventListener("ended", function () {
        reject(new Error(t("The capture stopped before the artboard could be read.")));
      }, { once: true });
    });
    stopped.catch(function () {});
    function live(promise) {
      return Promise.race([promise, stopped]);
    }
    var surface = track.getSettings ? track.getSettings().displaySurface : "";
    if (surface && surface !== "browser") {
      return Promise.reject(new Error(t("Choose this canvas tab in the browser's capture selector.")));
    }
    var video = el("video");
    video.muted = true;
    video.srcObject = stream;
    return live(withTimeout(video.play(), 3000, t("The capture did not start in time."))).then(function () {
      return live(Promise.all([
        withTimeout(staged.loaded, 5000, t("The artboard did not load in time.")),
        withTimeout(staged.served, 5000, t("The artboard did not answer in time."))
      ]));
    }).then(function (results) {
      if (results[1] && results[1].error) {
        throw new Error(results[1].error);
      }
    }).then(function () {
      return live(withTimeout(waitForPaint(), 2000, t("The canvas did not paint in time.")));
    }).then(function () {
      return live(nextVideoFrame(video));
    }).then(function () {
      return live(nextVideoFrame(video));
    }).then(function () {
      return video;
    });
  }

  function cropExportFrame(video, frame) {
    if (!video.videoWidth || !video.videoHeight) {
      return Promise.reject(new Error(t("The captured frame has no dimensions.")));
    }
    var rect = frame.getBoundingClientRect();
    var sx = video.videoWidth / window.innerWidth;
    var sy = video.videoHeight / window.innerHeight;
    var canvas = el("canvas");
    canvas.width = Math.round(rect.width);
    canvas.height = Math.round(rect.height);
    var context = canvas.getContext("2d");
    if (!context) {
      return Promise.reject(new Error(t("PNG export is not available.")));
    }
    context.drawImage(video, rect.left * sx, rect.top * sy, rect.width * sx, rect.height * sy, 0, 0, canvas.width, canvas.height);
    return withTimeout(new Promise(function (resolve) {
      canvas.toBlob(resolve, "image/png");
    }), 5000, t("The PNG could not be encoded in time."));
  }

  function exportArtboardPng(design, artboard) {
    if (exportingPng) { return; }
    if (!navigator.mediaDevices || !navigator.mediaDevices.getDisplayMedia) {
      say(t("Tab capture is not available in this browser; use your browser's screenshot tool instead."));
      return;
    }
    if (artboard.width > window.innerWidth || artboard.height > window.innerHeight) {
      say(t("The artboard is {width}×{height} px and this window is {winWidth}×{winHeight} px; make the window bigger to capture it at its own size.", { width: artboard.width, height: artboard.height, winWidth: window.innerWidth, winHeight: window.innerHeight }));
      return;
    }
    exportingPng = true;
    var stage = document.getElementById("export-stage");
    var staged = stageExportFrame(design, artboard);
    document.body.classList.add("exporting");
    say(t("Choose this canvas tab in the browser's capture selector."));
    var stream = null;
    function cleanup() {
      document.body.classList.remove("exporting");
      stage.innerHTML = "";
      if (stream) {
        stream.getTracks().forEach(function (track) { track.stop(); });
        stream = null;
      }
      exportingPng = false;
    }
    // getDisplayMedia runs first, directly from the click, so the browser sees
    // the user's gesture; the artboard loads while the capture chooser is open.
    navigator.mediaDevices.getDisplayMedia({ video: { displaySurface: "browser" }, audio: false, preferCurrentTab: true }).then(function (media) {
      stream = media;
      return captureExportFrame(stream, staged).then(function (video) {
        return cropExportFrame(video, staged.frame);
      });
    }).then(function (blob) {
      if (!blob) {
        throw new Error(t("Could not encode the PNG."));
      }
      var name = artboard.file.replace(/\.[^.]+$/, "") + ".png";
      downloadBlob(blob, name);
      say(t("Exported {name}", { name: name }));
    }).catch(function (error) {
      say(t("Could not export the artboard. {reason} Use your browser's screenshot tool instead.", { reason: (error && error.message) || t("Capture was denied or failed.") }));
    }).then(cleanup, cleanup);
  }

  // The PDF export's @page size is one rule inside the canvas's own stylesheet:
  // CSP style-src 'self' refuses a dynamically created <style> element, while
  // CSSOM edits to a same-origin stylesheet are allowed. Both helpers fail soft.
  function insertPageRule(sheet, width, height) {
    if (!sheet) { return -1; }
    try {
      return sheet.insertRule("@page { size: " + width + "px " + height + "px; margin: 0; }", sheet.cssRules.length);
    } catch (error) {
      return -1;
    }
  }

  function removePageRule(sheet, index) {
    if (!sheet || index < 0) { return; }
    try {
      sheet.deleteRule(index);
    } catch (error) {
      // A rule that is already gone is nothing to report.
    }
  }

  function exportArtboardPdf(design, artboard) {
    if (exportingPdf) { return; }
    if (printCleanup) { printCleanup(); }
    exportingPdf = true;
    var url = design.urls[artboard.file];
    say(t("Preparing PDF for {file}…", { file: artboard.file }));
    withTimeout(fetch(url, { cache: "no-store" }), 5000, t("The artboard did not answer in time.")).then(function (response) {
      if (!response.ok) {
        throw new Error("HTTP " + response.status);
      }
      var holder = el("div");
      holder.id = "print-holder";
      var frame = el("iframe", { title: "Print " + artboard.title });
      frame.setAttribute("sandbox", "allow-scripts");
      frame.width = artboard.width;
      frame.height = artboard.height;
      frame.style.width = artboard.width + "px";
      frame.style.height = artboard.height + "px";
      holder.appendChild(frame);
      var styleLink = document.getElementById("canvas-style");
      var sheet = styleLink && styleLink.sheet;
      var pageRule = insertPageRule(sheet, artboard.width, artboard.height);
      document.body.appendChild(holder);
      document.body.classList.add("printing");
      function done() {
        if (printCleanup !== done) { return; }
        printCleanup = null;
        exportingPdf = false;
        window.removeEventListener("afterprint", done);
        removePageRule(sheet, pageRule);
        if (holder.parentNode) { holder.parentNode.removeChild(holder); }
        document.body.classList.remove("printing");
        stateLine.textContent = "";
      }
      printCleanup = done;
      window.addEventListener("afterprint", done);
      var loaded = new Promise(function (resolve) {
        frame.addEventListener("load", resolve, { once: true });
      });
      frame.src = url;
      withTimeout(loaded, 5000, t("The artboard did not load in time.")).then(function () {
        try {
          window.print();
        } catch (error) {
          done();
          say(t("Could not print the artboard ({reason}). Open it from design/ in your project instead.", { reason: (error && error.message) || error }));
          return;
        }
        say(t("Choose Save as PDF in the print dialog."));
        setTimeout(done, 120000);
      }).catch(function (error) {
        done();
        say(t("Could not print the artboard ({reason}). Open it from design/ in your project instead.", { reason: (error && error.message) || error }));
      });
    }).catch(function (error) {
      exportingPdf = false;
      say(t("Could not print the artboard ({reason}). Open it from design/ in your project instead.", { reason: (error && error.message) || error }));
    });
  }

  // Navigation: the wheel pans, Ctrl/Cmd + wheel zooms at the pointer (a
  // trackpad pinch arrives as Ctrl + wheel), and a drag pans the stage. A click
  // on a shield focuses that artboard instead of interacting with it.
  function onWheel(event) {
    if (state.focus) { return; }
    if (event.ctrlKey || event.metaKey) {
      event.preventDefault();
      zoomAt(event.clientX, event.clientY, state.zoom * (event.deltaY < 0 ? 1.1 : 0.9));
      return;
    }
    state.autoFit = false;
    savePrefs();
  }

  function onDragStart(event) {
    if (state.focus || (event.button !== 0 && event.button !== 1)) { return; }
    // Clicking or dragging the canvas is leaving the controls: clear their focus
    // first, then stop the artboard shield from taking it, so Space and the
    // single-key shortcuts keep working from the canvas.
    blurControl();
    event.preventDefault();
    state.drag = { x: event.clientX, y: event.clientY, left: stage.scrollLeft, top: stage.scrollTop };
    state.dragMoved = false;
    document.body.classList.add("dragging");
    document.addEventListener("mousemove", onDragMove);
    document.addEventListener("mouseup", onDragEnd);
  }

  function onDragMove(event) {
    if (!state.drag) { return; }
    var dx = event.clientX - state.drag.x;
    var dy = event.clientY - state.drag.y;
    if (Math.abs(dx) + Math.abs(dy) > 3) {
      state.dragMoved = true;
      state.autoFit = false;
      if (state.space) { state.spaceDragged = true; }
    }
    stage.scrollLeft = state.drag.left - dx;
    stage.scrollTop = state.drag.top - dy;
  }

  function onDragEnd() {
    document.removeEventListener("mousemove", onDragMove);
    document.removeEventListener("mouseup", onDragEnd);
    document.body.classList.remove("dragging");
    state.drag = null;
    savePrefs();
    setTimeout(function () { state.dragMoved = false; }, 0);
  }

  function bindShield(shield, board, label) {
    shield.setAttribute("role", "button");
    shield.setAttribute("tabindex", "0");
    shield.setAttribute("aria-label", label);
    shield.addEventListener("click", function () {
      if (!state.comment && !state.inspect && !state.dragMoved && !state.space) { enterFocus(board); }
    });
    shield.addEventListener("keydown", function (event) {
      if (event.key !== "Enter") { return; }
      event.preventDefault();
      enterFocus(board);
    });
    // Space on a focused shield enters focus on release, unless it was held to
    // pan; Enter above is the immediate activation.
    shield.addEventListener("keyup", function (event) {
      if (event.key !== " " || state.spaceDragged) { return; }
      event.preventDefault();
      enterFocus(board);
    });
  }

  function panBy(dx, dy) {
    if (state.focus) { return; }
    stage.scrollLeft += dx;
    stage.scrollTop += dy;
    state.autoFit = false;
    savePrefs();
  }

  // Focus is the artboard at exactly 100% with the pointer and the keyboard: the
  // shield goes away, the rest dims, and the previous zoom and scroll come back.
  function enterFocus(board) {
    if (!board || state.focus) { return; }
    state.restore = { zoom: state.zoom, left: stage.scrollLeft, top: stage.scrollTop };
    state.focus = board;
    state.zoom = 1;
    applyZoom();
    boards.classList.add("has-focus");
    document.body.classList.add("has-focus");
    var all = boards.querySelectorAll(".board");
    for (var i = 0; i < all.length; i++) { all[i].classList.remove("focused"); }
    board.classList.add("focused");
    board.scrollIntoView({ block: "center", inline: "center" });
    say(t("focused at 100%; Shift+Esc returns"));
    updateMinimap();
  }

  function exitFocus(silent) {
    if (!state.focus) { return; }
    var quiet = silent === true;
    state.focus = null;
    boards.classList.remove("has-focus");
    document.body.classList.remove("has-focus");
    var all = boards.querySelectorAll(".board");
    for (var i = 0; i < all.length; i++) { all[i].classList.remove("focused"); }
    if (state.restore) {
      state.zoom = state.restore.zoom;
      applyZoom();
      stage.scrollLeft = state.restore.left;
      stage.scrollTop = state.restore.top;
    }
    state.restore = null;
    if (quiet) {
      stateLine.textContent = "";
    } else {
      say(t("Back to canvas"));
    }
    updateMinimap();
  }

  // Pins: the canvas asks the page where each commented element is; the page
  // answers with its own coordinates, because the sandbox hides its DOM.
  function sendPins(design, frame, pinBox) {
    var pins = [];
    design.comments.comments.forEach(function (comment) {
      if (comment.file === frame.dataset.file && comment.selector) {
        pins.push({ id: comment.id, selector: comment.selector, status: comment.status });
      }
    });
    pinBox.innerHTML = "";
    frame.contentWindow.postMessage({ type: "odachi:pins", pins: pins }, "*");
  }

  function drawPins(frame, pins) {
    var box = frame.__pins || frame.parentElement.querySelector(".pins");
    if (!box) { return; }
    box.innerHTML = "";
    pins.forEach(function (pin) {
      var node = el("button", { type: "button", className: "pin", title: t("Comment on {selector}", { selector: pin.selector }) });
      node.dataset.id = pin.id;
      node.dataset.status = pin.status;
      node.style.left = pin.x + "px";
      node.style.top = pin.y + "px";
      node.addEventListener("click", function () { flashComment(pin.id); });
      box.appendChild(node);
    });
  }

  function flashComment(id) {
    var cards = commentsBox.querySelectorAll(".comment");
    for (var i = 0; i < cards.length; i++) {
      if (cards[i].dataset.id === id) {
        cards[i].scrollIntoView({ block: "center" });
        cards[i].classList.add("flash");
        setTimeout(function () { cards[i].classList.remove("flash"); }, 1200);
        return;
      }
    }
    var design = current();
    if (!design) { return; }
    for (var j = 0; j < design.comments.comments.length; j++) {
      var comment = design.comments.comments[j];
      if (comment.id === id && state.commentFilter !== comment.status) {
        state.commentFilter = comment.status;
        renderComments();
        flashComment(id);
        return;
      }
    }
  }

  // A sandboxed artboard cannot be read by this page: it sends the element it was
  // clicked on, and the canvas turns that into the same pending comment as before.
  window.addEventListener("message", function (event) {
    var data = event.data || {};
    if (data.type === "odachi:pins") {
      var frames = boards.querySelectorAll("iframe");
      for (var i = 0; i < frames.length; i++) {
        if (frames[i].contentWindow === event.source) { drawPins(frames[i], data.pins || []); return; }
      }
      return;
    }
    if (data.type === "odachi:quality") {
      var qualityFrames = boards.querySelectorAll("iframe[data-file]");
      for (var qi = 0; qi < qualityFrames.length; qi++) {
        if (qualityFrames[qi].contentWindow !== event.source) { continue; }
        var qk = qualityKey(qualityFrames[qi]);
        if (!state.quality[qk] || state.quality[qk].status !== "pending") { return; }
        state.quality[qk].status = "done";
        state.quality[qk].issues = data.issues || [];
        state.quality[qk].checks = data.checks || [];
        state.quality[qk].scanned = data.scanned || 0;
        state.quality[qk].capped = data.capped === true;
        state.quality[qk].textScanned = data.textScanned || 0;
        state.quality[qk].textCapped = data.textCapped === true;
        renderQuality();
        qualitySummaryAnnounce();
        return;
      }
      return;
    }
    if (data.type === "odachi:located") {
      say(data.found
        ? t("shown on the artboard: {selector}", { selector: data.selector })
        : t("element not found on the artboard: {selector}", { selector: data.selector }));
      return;
    }
    if (data.type === "odachi:blur") {
      if (compareOpen()) {
        closeCompare();
      } else {
        exitFocus();
      }
      return;
    }
    if (data.type === "odachi:measured" && state.inspect) {
      var measuredFrames = boards.querySelectorAll("iframe");
      for (var mi = 0; mi < measuredFrames.length; mi++) {
        if (measuredFrames[mi].contentWindow !== event.source) { continue; }
        inspectElement({
          file: measuredFrames[mi].dataset.file,
          selector: data.selector,
          color: data.color,
          background: data.background,
          fontFamily: data.fontFamily,
          fontSize: data.fontSize,
          fontWeight: data.fontWeight,
          lineHeight: data.lineHeight,
          letterSpacing: data.letterSpacing,
          padding: data.padding,
          margin: data.margin,
          borderRadius: data.borderRadius,
          width: data.width,
          height: data.height,
          rootFontSize: data.rootFontSize,
          largeText: data.largeText,
          contrast: data.contrast
        });
        return;
      }
      return;
    }
    if (data.type !== "odachi:pick" || !state.comment) { return; }
    var frames = boards.querySelectorAll("iframe");
    for (var i = 0; i < frames.length; i++) {
      var frame = frames[i];
      if (frame.contentWindow !== event.source) { continue; }
      state.pending = {
        file: frame.dataset.file,
        selector: data.selector,
        excerpt: data.excerpt
      };
      target.textContent = frame.dataset.file + " - " + data.selector;
      text.value = "";
      clearShot();
      var rect = frame.getBoundingClientRect();
      popover.style.display = "block";
      popover.style.left = Math.min(window.innerWidth - 300, rect.left + data.x * state.zoom) + "px";
      popover.style.top = Math.min(window.innerHeight - 190, rect.top + data.y * state.zoom) + "px";
      text.focus();
      return;
    }
  });

  // A screenshot shows what the person saw, often a transient state the static
  // artboard lacks: attach it by file or by paste and it travels with the
  // comment. The 5 MB bound is the server's; refusing it here says so before
  // the trip instead of after.
  function setShot(file) {
    if (!file) { return; }
    if (file.size > 5 * 1024 * 1024) {
      say(t("that screenshot is past 5 MB; the canvas refuses it here"));
      return;
    }
    state.shot = file;
    shotName.textContent = file.name || t("screenshot");
  }

  function clearShot() {
    state.shot = null;
    shotName.textContent = "";
    shotFile.value = "";
  }

  // The inspector shows what was measured and which token owns it: an exact
  // token, the nearest one (named as nearest, never exact), or no token at
  // all when the system holds nothing for that value.
  function tokenLine(label, measured, match) {
    var line = t(label) + ": " + (measured || "—") + " → ";
    if (!match) { return line + t("no token"); }
    return line + match.name + " (" + t(match.match) + ")"
      + (match.value ? " " + match.value : "")
      + (match.source ? " · " + match.source : "");
  }

  // Numeric tokens (size, spacing, radius) come from the token table the
  // canvas already serves: GET api/system/tokens. Read fresh on every inspection
  // so a sync between clicks is seen, and marked unavailable on a failed read
  // instead of pretending the system has no tokens.
  function loadSystemTokens() {
    return api("api/system/tokens").then(function (body) {
      state.systemTokens = { tokens: body.tokens || [] };
      return state.systemTokens;
    }).catch(function () {
      state.systemTokens = { tokens: [], unavailable: true };
      return state.systemTokens;
    });
  }

  // CSS lengths arrive in different units: a token may be `1rem`, `150%` or a
  // unitless line-height while getComputedStyle answers px. Both sides are
  // normalized to px before comparing, using the element's font size for
  // em/%/unitless values and the page root size for rem.
  function normalizeLength(value, measured) {
    var text = String(value || "").trim().toLowerCase();
    var match = /^(-?[\d.]+)(px|rem|em|%)?$/.exec(text);
    if (!match) { return text; }
    var number = parseFloat(match[1]);
    if (!isFinite(number)) { return text; }
    var unit = match[2] || "";
    var fontSize = measured ? parseFloat(measured.fontSize) : 0;
    var rootSize = measured ? (parseFloat(measured.rootFontSize) || 16) : 16;
    var px;
    if (unit === "px") {
      px = number;
    } else if (unit === "rem") {
      px = number * rootSize;
    } else if (unit === "%") {
      px = fontSize ? number * fontSize / 100 : NaN;
    } else {
      // em and a unitless line-height are multiples of the element's font size.
      px = fontSize ? number * fontSize : NaN;
    }
    if (!isFinite(px)) { return text; }
    return String(Math.round(px * 1000) / 1000) + "px";
  }

  // A token value can repeat across categories (8px is both a radius and a gap):
  // the label's kind prefers a token named for it, and falls back to the first
  // token with the same value.
  var TOKEN_KINDS = {
    "font-size": ["font", "text", "type", "size"],
    "line-height": ["leading", "line-height", "lineheight", "line"],
    "letter-spacing": ["tracking", "letter", "spacing"],
    "radius": ["radius", "round"],
    "spacing": ["space", "gap", "padding", "margin", "inset"]
  };

  function tokenKind(label) {
    var text = String(label || "").toLowerCase();
    if (text.indexOf("font size") >= 0) { return "font-size"; }
    if (text.indexOf("line height") >= 0) { return "line-height"; }
    if (text.indexOf("letter spacing") >= 0) { return "letter-spacing"; }
    if (text.indexOf("radius") >= 0) { return "radius"; }
    if (text.indexOf("padding") >= 0 || text.indexOf("margin") >= 0) { return "spacing"; }
    return "";
  }

  function tokenKindMatches(token, kind) {
    var words = TOKEN_KINDS[kind];
    if (!words) { return true; }
    var name = String(token.name || "").toLowerCase();
    for (var i = 0; i < words.length; i++) { if (name.indexOf(words[i]) >= 0) { return true; } }
    return false;
  }

  function matchTokenValue(value, measured, label) {
    if (!state.systemTokens || !state.systemTokens.tokens) { return null; }
    var wanted = String(value || "").trim().toLowerCase();
    if (!wanted || wanted === "normal" || wanted === "auto") { return null; }
    var normalized = normalizeLength(value, measured);
    var kind = tokenKind(label);
    var fallback = null;
    for (var i = 0; i < state.systemTokens.tokens.length; i++) {
      var token = state.systemTokens.tokens[i];
      var tokenValue = String(token.value || "").trim().toLowerCase();
      if (tokenValue === wanted || normalizeLength(tokenValue, measured) === normalized) {
        if (tokenKindMatches(token, kind)) { return token; }
        if (!fallback) { fallback = token; }
      }
    }
    return fallback;
  }

  function tokenValueLine(label, value, measured) {
    var shown = value || "—";
    if (state.systemTokens && state.systemTokens.unavailable) { return t(label) + ": " + shown + " → " + t("system tokens unavailable"); }
    var token = matchTokenValue(value, measured, label);
    return t(label) + ": " + shown + " → " + (token ? token.name + " (" + token.value + ")" + (token.source ? " · " + token.source : "") : t("no token"));
  }

  function spacingLine(label, sides, measured) {
    if (!sides || !sides.length) { return t(label) + ": —"; }
    if (state.systemTokens && state.systemTokens.unavailable) { return t(label) + ": " + sides.join(" ") + " → " + t("system tokens unavailable"); }
    var unique = [];
    sides.forEach(function (side) { if (unique.indexOf(side) < 0) { unique.push(side); } });
    var parts = unique.map(function (side) {
      var token = matchTokenValue(side, measured, label);
      return side + " → " + (token ? token.name : t("no token"));
    });
    return t(label) + ": " + sides.join(" ") + " (" + parts.join("; ") + ")";
  }

  function contrastLine(contrast, largeText) {
    if (!contrast) { return t("Contrast") + ": — (" + t("colors not measurable") + ")"; }
    var need = contrast.need;
    var passes = contrast.ratio >= need;
    return t("Contrast") + ": " + contrast.text + ":1 (" + contrast.foreground + " " + t("on") + " " + contrast.background + ") → "
      + t(passes ? "WCAG AA pass" : "WCAG AA fail") + " (" + t("needs {need}:1{large}", { need: need, large: largeText ? t(" for large text") : "" }) + ")";
  }

  function inspectionLines(measured, report) {
    return [
      tokenLine("Color", measured.color, report.color),
      tokenLine("Background", measured.background, report.background),
      t("Font") + ": " + (measured.fontFamily || "—") + " → "
        + (report.fontFamily ? report.fontFamily.family + " · " + report.fontFamily.source : t("no token")),
      tokenValueLine("Font size", measured.fontSize, measured),
      tokenValueLine("Line height", measured.lineHeight, measured),
      tokenValueLine("Letter spacing", measured.letterSpacing, measured),
      spacingLine("Padding", measured.padding, measured),
      spacingLine("Margin", measured.margin, measured),
      tokenValueLine("Radius", measured.borderRadius, measured),
      t("Box") + ": " + (measured.width || 0) + "×" + (measured.height || 0) + " px",
      contrastLine(measured.contrast, measured.largeText)
    ];
  }

  function isUnmatchedLength(label, value, measured) {
    var text = String(value || "").trim().toLowerCase();
    if (!text || text === "normal" || text === "auto" || text === "0px" || text === "0") { return false; }
    return !matchTokenValue(value, measured, label);
  }

  function inspectionFindings(measured, report) {
    var lines = [];
    if (report.color && report.color.match !== "exact") { lines.push(t("Color {value} is not a system token; closest is {name} ({token}).", { value: measured.color, name: report.color.name, token: report.color.value })); }
    if (!report.color && measured.color && !isTransparent(measured.color)) { lines.push(t("Color {value} has no system token.", { value: measured.color })); }
    if (report.background && report.background.match !== "exact") { lines.push(t("Background {value} is not a system token; closest is {name} ({token}).", { value: measured.background, name: report.background.name, token: report.background.value })); }
    if (!report.background && measured.background && !isTransparent(measured.background)) { lines.push(t("Background {value} has no system token.", { value: measured.background })); }
    if (!report.fontFamily && measured.fontFamily) { lines.push(t("Font stack {value} is not in the design system.", { value: measured.fontFamily })); }
    if (!(state.systemTokens && state.systemTokens.unavailable)) {
      [["Font size", measured.fontSize], ["Line height", measured.lineHeight], ["Letter spacing", measured.letterSpacing], ["Radius", measured.borderRadius]].forEach(function (pair) {
        if (isUnmatchedLength(pair[0], pair[1], measured)) {
          lines.push(t("{label} {value} has no system token.", { label: t(pair[0]), value: pair[1] }));
        }
      });
      [["Padding", measured.padding], ["Margin", measured.margin]].forEach(function (pair) {
        var seen = [];
        (pair[1] || []).forEach(function (side) {
          if (seen.indexOf(side) < 0 && isUnmatchedLength(pair[0], side, measured)) {
            seen.push(side);
            lines.push(t("{label} {value} has no system token.", { label: t(pair[0]), value: side }));
          }
        });
      });
    }
    if (measured.contrast && measured.contrast.ratio < measured.contrast.need) {
      lines.push(t("Contrast {ratio}:1 ({foreground} on {background}) is below WCAG AA {need}:1{large}.", {
        ratio: measured.contrast.text,
        foreground: measured.contrast.foreground,
        background: measured.contrast.background,
        need: measured.contrast.need,
        large: measured.largeText ? t(" for large text") : ""
      }));
    }
    return lines;
  }

  function inspectElement(measured) {
    state.inspected = measured;
    inspTarget.textContent = measured.file + " - " + measured.selector;
    inspBody.textContent = t("Measuring {selector}…", { selector: measured.selector });
    inspectorBox.style.display = "block";
    var match = api("api/system/match", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ color: measured.color, background: measured.background, fontFamily: measured.fontFamily })
    }).then(function (report) { return { report: report }; }, function (error) { return { error: error }; });
    Promise.all([match, loadSystemTokens()]).then(function (results) {
      if (state.inspected !== measured) { return; }
      var outcome = results[0];
      if (outcome.error) {
        // A failed match is named as failed, never as pending: the panel says
        // it and asks for a new click instead of dead-ending on "try again".
        measured.reportError = outcome.error.message;
        inspBody.textContent = t("The match failed: {error}\nClick the element again to retry.", { error: outcome.error.message });
        say(outcome.error.message);
        return;
      }
      measured.report = outcome.report;
      measured.lines = inspectionLines(measured, outcome.report);
      measured.findings = inspectionFindings(measured, outcome.report);
      inspBody.textContent = measured.lines.join("\n");
    });
  }

  function copyInspection() {
    var m = state.inspected;
    if (!m) { return; }
    copyToClipboard(m.file + " - " + m.selector + "\n" + (m.lines || []).join("\n"), t("copied inspection of {selector}", { selector: m.selector }));
  }

  // Ask agent to fix turns the mismatch into the comment a person would
  // write: the measured value, the token it should use, and where. Saving
  // follows the same path every comment takes.
  function isTransparent(value) {
    return !value || value === "transparent" || value === "rgba(0, 0, 0, 0)";
  }

  document.getElementById("insp-fix").addEventListener("click", function () {
    var m = state.inspected;
    if (!m) { return; }
    // Untouched until the match answered: an early or failed answer must not
    // become "has no system token" instructions for values that may match.
    if (m.reportError) { say(t("the match failed ({error}); click the element again", { error: m.reportError })); return; }
    if (!m.report) { say(t("the measurement is still being matched; try again in a moment")); return; }
    var lines = m.findings || [];
    state.pending = { file: m.file, selector: m.selector, excerpt: (m.selector || "").slice(0, 80) };
    target.textContent = m.file + " - " + m.selector;
    text.value = lines.length ? lines.join(" ") : t("Use the design system tokens on this element.");
    clearShot();
    inspectorBox.style.display = "none";
    popover.style.display = "block";
    popover.style.left = "24px";
    popover.style.top = "96px";
    text.focus();
  });
  document.getElementById("insp-copy").addEventListener("click", copyInspection);
  document.getElementById("insp-close").addEventListener("click", function () {
    inspectorBox.style.display = "none";
    state.inspected = null;
  });

  // The mode hint is both the visible hint line and what a mode change
  // announces, so the two never drift apart.
  function modeHint() {
    if (state.inspect) { return t("Inspect mode: click an element to measure it against design/system.md. Esc leaves."); }
    if (state.comment) { return t("Comment mode: click an element in an artboard. Clicks do not follow links. Esc leaves."); }
    return t("Navigate: scroll or drag to pan, Ctrl/Cmd + wheel zooms. Click an artboard to focus it at 100%.");
  }

  function updateHint() {
    var hint = document.getElementById("hint");
    if (hint) { hint.textContent = modeHint(); }
  }

  function setCommentMode(on) {
    if (on && state.inspect) { setInspectMode(false); }
    state.comment = on;
    document.getElementById("mode").setAttribute("aria-pressed", String(on));
    document.body.classList.toggle("commenting", on);
    updateHint();
    var frames = boards.querySelectorAll("iframe");
    for (var i = 0; i < frames.length; i++) {
      frames[i].contentWindow.postMessage({ type: "odachi:comment-mode", on: on }, "*");
    }
    savePrefs();
    announce(modeHint());
  }

  function setInspectMode(on) {
    state.inspect = on;
    if (on && state.comment) { setCommentMode(false); }
    document.getElementById("inspect-mode").setAttribute("aria-pressed", String(on));
    document.body.classList.toggle("inspecting", on);
    updateHint();
    var frames = boards.querySelectorAll("iframe");
    for (var i = 0; i < frames.length; i++) {
      frames[i].contentWindow.postMessage({ type: "odachi:inspect-mode", on: on }, "*");
      frames[i].contentWindow.postMessage({ type: "odachi:comment-mode", on: state.comment }, "*");
    }
    if (!on) { inspectorBox.style.display = "none"; state.inspected = null; }
    savePrefs();
    announce(modeHint());
  }
  document.getElementById("inspect-mode").addEventListener("click", function () { setInspectMode(!state.inspect); });

  function save() {
    if (!state.pending || !text.value.trim()) { return; }
    if (!state.shot) { sendComment(""); return; }
    var reader = new FileReader();
    reader.onerror = function () { say(t("could not read that screenshot")); };
    reader.onload = function () { sendComment(String(reader.result).split(",", 2)[1] || ""); };
    reader.readAsDataURL(state.shot);
  }

  function sendComment(screenshotData) {
    var payload = {
      file: state.pending.file,
      selector: state.pending.selector,
      excerpt: state.pending.excerpt,
      comment: text.value.trim(),
      send: state.sendMode === "now"
    };
    if (screenshotData) { payload.screenshotData = screenshotData; }
    api("api/design/" + state.slug + "/comments", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload)
    }).then(function (comment) {
      popover.style.display = "none";
      state.pending = null;
      clearShot();
      var message = "";
      if (state.sendMode === "now" && comment && comment.queueError) {
        message = t("comment saved, not queued: {error}", { error: comment.queueError });
      } else if (state.sendMode === "now" && (!comment || !comment.sentAt)) {
        message = t("saved; this canvas has no session to send it to");
      }
      return refreshPanels().then(function () {
        // After the refresh: renderComments rewrites the passive summary line
        // and must not hide what happened to this comment.
        if (message) { say(message); }
      });
    }).catch(function (error) { say(error.message); });
  }

  function resolve_(id) {
    api("api/design/" + state.slug + "/comments/" + id, { method: "POST" })
      .then(refreshPanels)
      .catch(function (error) { say(error.message); });
  }

  function reopen_(id) {
    api("api/design/" + state.slug + "/comments/" + id + "/reopen", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: "{}"
    })
      .then(refreshPanels)
      .catch(function (error) { say(error.message); });
  }

  function reloadDesigns() {
    return api("api/designs").then(function (body) {
      state.designs = body.designs || [];
      state.system = body.system || "";
      if (!current() && state.designs.length) { state.slug = state.designs[0].slug; }
    });
  }

  // A comment or handoff change updates the panel, the pins and the board
  // headers in place: the focused artboard stays focused and its frames are not
  // rebuilt. Only a manifest or system change falls back to a full render.
  function updateBoardHeads() {
    var design = current();
    if (!design) { return; }
    var handoffs = design.handoffs || { handoffs: {} };
    var all = boards.querySelectorAll(".board");
    for (var i = 0; i < all.length; i++) {
      var board = all[i];
      var file = board.dataset.file;
      if (!file) { continue; }
      var artboard = null;
      for (var j = 0; j < design.manifest.artboards.length; j++) {
        if (design.manifest.artboards[j].file === file) { artboard = design.manifest.artboards[j]; break; }
      }
      if (!artboard) { continue; }
      board.classList.toggle("chosen", handoffs.chosen === file);
      var head = board.querySelector("h2");
      if (head) { renderBoardHead(head, design, artboard, handoffs); }
    }
  }

  function refreshPins() {
    var design = current();
    if (!design) { return; }
    var frames = boards.querySelectorAll("iframe");
    for (var i = 0; i < frames.length; i++) {
      if (frames[i].__pins) { sendPins(design, frames[i], frames[i].__pins); }
    }
  }

  // The canvas records the human's decision: the same handoff state the
  // `odachi design handoff` command writes. Progress states and the preview
  // URL stay with the agent through the command.
  function implementThis(design, artboard) {
    if (state.handoffPending) { return; }
    state.handoffPending = true;
    var button = boards.querySelector('.board[data-file="' + artboard.file + '"] button.handoff');
    if (button) { button.disabled = true; }
    say(t("marking {file} for implementation…", { file: artboard.file }));
    api("api/design/" + design.slug + "/handoff", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ file: artboard.file, note: "" })
    }).then(function () {
      return refreshPanels().then(function () {
        say(t("handoff sent: {file}", { file: artboard.file }));
      });
    }).catch(function (error) {
      say(error.message);
    }).then(function () {
      state.handoffPending = false;
      if (button && button.parentNode) { button.disabled = false; }
    });
  }

  function refreshPanels() {
    var hadSystem = state.system;
    return reloadDesigns().then(function () {
      if (hadSystem !== state.system) {
        return loadLayout(state.slug).then(function () {
          render();
          if (state.autoFit) { fitAll(); }
        });
      }
      updateBoardHeads();
      renderComments();
      renderParts();
      refreshPins();
      updateMinimap();
    }).catch(function (error) { say(error.message); });
  }

  function refresh() {
    return reloadDesigns().then(function () {
      return loadLayout(state.slug).then(render);
    }).catch(function (error) { say(error.message); });
  }

  designSelect.addEventListener("change", function () {
    state.slug = designSelect.value;
    var url = new URL(window.location.href);
    url.searchParams.set("design", state.slug);
    window.history.replaceState(null, "", url);
    refresh().then(function () {
      if (state.autoFit) { fitAll(); }
    });
  });

  document.getElementById("mode").addEventListener("click", function () {
    setCommentMode(!state.comment);
  });

  var sendModes = document.querySelectorAll('input[name="send"]');
  for (var m = 0; m < sendModes.length; m++) {
    sendModes[m].addEventListener("change", function (event) {
      state.sendMode = event.target.value;
      updateSaveLabel();
      savePrefs();
    });
  }
  function updateSaveLabel() {
    document.getElementById("save").textContent = state.sendMode === "now" ? t("Save & send") : t("Collect");
  }
  document.getElementById("send-all").addEventListener("click", function () {
    api("api/design/" + state.slug + "/send", { method: "POST", headers: { "Content-Type": "application/json" }, body: "{}" })
      .then(function (result) {
        var message = result.session ? t("{count} comment(s) sent", { count: result.queued }) : t("saved; no session to send them to");
        return refreshPanels().then(function () { say(message); });
      })
      .catch(function (error) { say(error.message); });
  });
  document.getElementById("filter-open").addEventListener("click", function () {
    state.commentFilter = "open";
    renderComments();
  });
  document.getElementById("filter-resolved").addEventListener("click", function () {
    state.commentFilter = "resolved";
    renderComments();
  });
  document.getElementById("back").addEventListener("click", function () { exitFocus(); });
  stage.addEventListener("wheel", onWheel, { passive: false });
  stage.addEventListener("mousedown", onDragStart);

  // Touch: one finger pans, two fingers pinch to zoom around their midpoint,
  // and a tap (no movement) on an artboard still focuses it. The stage owns the
  // gestures through touch-action: none, so the browser neither scrolls nor
  // zooms the page under the canvas.
  var touchGesture = null;
  function touchDistance(a, b) { return Math.max(1, Math.sqrt(Math.pow(a.clientX - b.clientX, 2) + Math.pow(a.clientY - b.clientY, 2))); }

  function onTouchStart(event) {
    if (state.focus) { return; }
    if (event.touches.length === 1) {
      var touch = event.touches[0];
      var node = event.target;
      var shield = node && node.closest ? node.closest(".shield") : null;
      // Controls inside the stage (board header buttons and links, comment pins)
      // need the browser's own tap click: only the artboard shield and empty
      // canvas start a gesture, so cancelling touchstart never swallows them.
      var control = node && node.closest ? node.closest("button, a[href], input, select, textarea, label, summary") : null;
      if (!shield && control) { return; }
      touchGesture = {
        mode: "pan",
        x: touch.clientX,
        y: touch.clientY,
        left: stage.scrollLeft,
        top: stage.scrollTop,
        moved: false,
        shield: shield
      };
      event.preventDefault();
    } else if (event.touches.length === 2) {
      var a = event.touches[0];
      var b = event.touches[1];
      touchGesture = {
        mode: "pinch",
        distance: touchDistance(a, b),
        zoom: state.zoom
      };
      event.preventDefault();
    }
  }

  function onTouchMove(event) {
    if (!touchGesture || state.focus) { return; }
    if (touchGesture.mode === "pan" && event.touches.length === 1) {
      var touch = event.touches[0];
      var dx = touch.clientX - touchGesture.x;
      var dy = touch.clientY - touchGesture.y;
      if (Math.abs(dx) + Math.abs(dy) > 4) { touchGesture.moved = true; }
      stage.scrollLeft = touchGesture.left - dx;
      stage.scrollTop = touchGesture.top - dy;
      state.autoFit = false;
      event.preventDefault();
    } else if (touchGesture.mode === "pinch" && event.touches.length === 2) {
      var a = event.touches[0];
      var b = event.touches[1];
      var midX = (a.clientX + b.clientX) / 2;
      var midY = (a.clientY + b.clientY) / 2;
      zoomAt(midX, midY, touchGesture.zoom * (touchDistance(a, b) / touchGesture.distance));
      event.preventDefault();
    }
  }

  function onTouchEnd(event) {
    if (!touchGesture) { return; }
    if (event.touches.length === 0) {
      var gesture = touchGesture;
      touchGesture = null;
      savePrefs();
      if (gesture.mode === "pan" && !gesture.moved && gesture.shield && !state.comment && !state.inspect) {
        var board = gesture.shield.closest(".board");
        if (board) { enterFocus(board); }
      }
    } else if (touchGesture.mode === "pinch" && event.touches.length === 1) {
      var touch = event.touches[0];
      touchGesture = { mode: "pan", x: touch.clientX, y: touch.clientY, left: stage.scrollLeft, top: stage.scrollTop, moved: true, shield: null };
    }
  }

  // A cancelled touch is not a tap: discard the gesture without focusing.
  function onTouchCancel() { touchGesture = null; }

  stage.addEventListener("touchstart", onTouchStart, { passive: false });
  stage.addEventListener("touchmove", onTouchMove, { passive: false });
  stage.addEventListener("touchend", onTouchEnd);
  stage.addEventListener("touchcancel", onTouchCancel);
  stage.addEventListener("scroll", function () { updateMinimap(); savePrefs(); });

  collectI18n();
  applyI18n();
  document.documentElement.lang = state.lang === "es" ? "es" : "en";
  document.getElementById("lang").value = state.lang;
  document.getElementById("size-mode").value = state.sizeMode;
  document.getElementById("size-custom").style.display = state.sizeMode === "custom" ? "inline-flex" : "none";
  document.getElementById("size-custom-w").value = state.sizeCustom.w;
  document.getElementById("size-custom-h").value = state.sizeCustom.h;
  document.body.classList.toggle("panel-collapsed", state.panelCollapsed);
  document.getElementById("comments-toggle").setAttribute("aria-pressed", String(!state.panelCollapsed));
  document.getElementById("minimap-toggle").setAttribute("aria-pressed", String(state.minimap));
  var savedSend = document.querySelector('input[name="send"][value="' + state.sendMode + '"]');
  if (savedSend) { savedSend.checked = true; }
  updateSaveLabel();
  updateHint();
  setInspectMode(state.inspect);

  document.getElementById("fit").addEventListener("click", fitAll);
  document.getElementById("zoom-in").addEventListener("click", function () { zoomCenter(1.25); });
  document.getElementById("zoom-out").addEventListener("click", function () { zoomCenter(0.8); });
  window.addEventListener("resize", function () {
    if (compareOpen()) { layoutCompare(); }
    updateMinimap();
    if (state.autoFit) { fitAll(); } else { savePrefs(); }
  });
  document.getElementById("save").addEventListener("click", save);
  document.getElementById("cancel").addEventListener("click", function () { popover.style.display = "none"; state.pending = null; clearShot(); });
  document.getElementById("part").addEventListener("click", savePart);
  document.getElementById("parts-send").addEventListener("click", sendParts);
  document.getElementById("attach").addEventListener("click", function () { shotFile.click(); });
  shotFile.addEventListener("change", function () { setShot(shotFile.files && shotFile.files[0]); });
  text.addEventListener("paste", function (event) {
    var items = (event.clipboardData || {}).items || [];
    for (var i = 0; i < items.length; i++) {
      if (items[i].type.indexOf("image/") === 0) { setShot(items[i].getAsFile()); return; }
    }
  });
  function isTyping(event) {
    var node = event.target;
    if (!node) { return false; }
    var tag = (node.tagName || "").toLowerCase();
    return tag === "input" || tag === "textarea" || tag === "select" || node.isContentEditable;
  }

  function isControl(event) {
    var node = event.target;
    if (!node) { return false; }
    var tag = (node.tagName || "").toLowerCase();
    return isTyping(event) || tag === "button" || tag === "a";
  }

  var shortcutsDialog = document.getElementById("shortcuts");
  function openShortcuts() {
    if (shortcutsOpen()) { return; }
    if (typeof shortcutsDialog.showModal === "function") {
      shortcutsDialog.showModal();
    } else {
      shortcutsDialog.setAttribute("open", "");
    }
  }
  function closeShortcuts() {
    if (!shortcutsOpen()) { return; }
    if (typeof shortcutsDialog.close === "function" && shortcutsDialog.open) {
      shortcutsDialog.close();
    } else {
      shortcutsDialog.removeAttribute("open");
      document.getElementById("shortcuts-open").focus();
    }
  }
  document.getElementById("shortcuts-open").addEventListener("click", openShortcuts);
  document.getElementById("shortcuts-close").addEventListener("click", closeShortcuts);
  shortcutsDialog.addEventListener("close", function () {
    setTimeout(function () { document.getElementById("shortcuts-open").focus(); }, 0);
  });
  shortcutsDialog.addEventListener("click", function (event) {
    if (event.target === shortcutsDialog) { closeShortcuts(); }
  });
  // While a shortcut input is focused, Escape is a reserved key to refuse, not
  // a request to close the dialog: the input's keydown says so.
  shortcutsDialog.addEventListener("cancel", function (event) {
    if (document.activeElement && document.activeElement.classList.contains("shortcut-key")) {
      event.preventDefault();
    }
  });

  function shortcutsOpen() {
    return shortcutsDialog.hasAttribute("open");
  }

  function compareOpen() {
    return compareBox.style.display === "flex";
  }

  function popoverOpen() {
    return popover.style.display === "block";
  }

  document.addEventListener("keydown", function (event) {
    if (event.key === " " && !event.ctrlKey && !event.metaKey && !event.altKey && !isControl(event)) {
      if (!state.focus && !compareOpen() && !shortcutsOpen() && !popoverOpen()) {
        // OS key-repeat must not reset the drag mark while Space is held.
        if (!state.space) {
          state.space = true;
          state.spaceDragged = false;
        }
        document.body.classList.add("space-pan");
        event.preventDefault();
      }
    }
    if (event.key === "Tab" && compareOpen()) {
      trapFocus(compareBox, event);
      return;
    }
    if (event.shiftKey && event.key === "Escape") {
      if (compareOpen()) {
        closeCompare();
      } else {
        exitFocus();
      }
      return;
    }
    if (event.key === "Escape") {
      if (shortcutsOpen()) { closeShortcuts(); return; }
      if (popoverOpen()) {
        popover.style.display = "none";
        state.pending = null;
        clearShot();
        return;
      }
      if (compareOpen()) {
        closeCompare();
        return;
      }
      if (state.comment) { setCommentMode(false); return; }
      if (state.inspect) { setInspectMode(false); return; }
      return;
    }
    if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey || event.repeat) { return; }
    if (state.focus || shortcutsOpen() || compareOpen() || popoverOpen() || isTyping(event)) { return; }

    var key = event.key.length === 1 ? event.key.toLowerCase() : event.key;
    if (key === state.keys.navigate) {
      setCommentMode(false);
      setInspectMode(false);
    } else if (key === state.keys.comment) {
      setCommentMode(!state.comment);
    } else if (key === state.keys.inspect) {
      setInspectMode(!state.inspect);
    } else if (key === state.keys.fit || key === "0") {
      fitAll();
    } else if (key === "+" || key === "=") {
      zoomCenter(1.25);
    } else if (key === "-" || key === "_") {
      zoomCenter(0.8);
    } else if (key === state.keys.minimap) {
      setMinimap(!state.minimap);
    } else if (key === state.keys.panel) {
      setPanelCollapsed(!state.panelCollapsed);
    } else if (key === state.keys.help) {
      openShortcuts();
    } else if (key === "ArrowLeft" || key === "ArrowRight" || key === "ArrowUp" || key === "ArrowDown") {
      var step = event.shiftKey ? 200 : 50;
      if (key === "ArrowLeft") { panBy(-step, 0); }
      else if (key === "ArrowRight") { panBy(step, 0); }
      else if (key === "ArrowUp") { panBy(0, -step); }
      else { panBy(0, step); }
      event.preventDefault();
    }
  });
  document.addEventListener("keyup", function (event) {
    if (event.key === " ") {
      state.space = false;
      state.spaceDragged = false;
      document.body.classList.remove("space-pan");
    }
  });
  window.addEventListener("blur", function () {
    state.space = false;
    state.spaceDragged = false;
    document.body.classList.remove("space-pan");
  });
  document.getElementById("compare-back").addEventListener("click", closeCompare);
  document.getElementById("compare-fit").addEventListener("change", layoutCompare);

  // The stream tells the page what moved: comments reload the panel, an artboard
  // reloads its frame. A canvas that is already open is refreshed instead of a new
  // tab, which is why the URL is stable.
  if (window.EventSource) {
    var stream = new EventSource("api/events");
    stream.onmessage = function (message) {
      // A second `odachi design open <slug>` asks the server to show that design
      // on this tab: the page moves, the URL stays, and no second tab is opened.
      if (message.data.indexOf("show:") === 0) {
        var wanted = message.data.slice(5);
        if (wanted) {
          state.slug = wanted;
          var url = new URL(window.location.href);
          url.searchParams.set("design", wanted);
          window.history.replaceState(null, "", url);
          refresh().then(function () {
            if (state.autoFit) { fitAll(); }
          });
        }
        return;
      }
      var names = message.data.split(",");
      if (names.indexOf("comments") >= 0 || names.indexOf("handoffs") >= 0 || names.indexOf("parts") >= 0) { refreshPanels(); }
      if (names.indexOf("system.html") >= 0) {
        var systemFrame = boards.querySelector('iframe[data-system="true"]');
        if (systemFrame) {
          // A sandboxed frame is cross-origin: assigning its own src reloads it,
          // while contentWindow.location.reload() throws SecurityError.
          systemFrame.src = systemFrame.src;
        } else {
          refresh();
        }
      }
      var frames = boards.querySelectorAll("iframe");
      var manifestChanged = false;
      for (var i = 0; i < frames.length; i++) {
        var frame = frames[i];
        if (frame.dataset.slug && names.indexOf(frame.dataset.slug + "/design.json") >= 0) {
          manifestChanged = true;
          break;
        }
      }
      if (manifestChanged) {
        refresh().then(function () {
          if (state.autoFit) { fitAll(); }
        });
      } else {
        for (var j = 0; j < frames.length; j++) {
          var target = frames[j];
          if (!target.dataset.slug || !target.dataset.file) { continue; }
          var key = target.dataset.slug + "/" + target.dataset.file;
          if (names.indexOf(key) >= 0) {
            target.src = target.src;
            forgetQuality(target);
          }
        }
      }
    };
  }

  var wanted = new URL(window.location.href).searchParams.get("design");
  api("api/designs").then(function (body) {
    state.designs = body.designs || [];
    state.system = body.system || "";
    state.slug = wanted && state.designs.some(function (d) { return d.slug === wanted; }) ? wanted : (state.designs[0] ? state.designs[0].slug : "");
    return loadLayout(state.slug).then(render);
  }).then(function () {
    if (state.autoFit) {
      fitAll();
    } else if (savedPrefs && typeof savedPrefs.scrollLeft === "number" && typeof savedPrefs.scrollTop === "number") {
      stage.scrollLeft = savedPrefs.scrollLeft;
      stage.scrollTop = savedPrefs.scrollTop;
    }
  }).catch(function (error) { say(error.message); });
})();
