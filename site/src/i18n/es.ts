// Interface strings in Spanish, the default language. The English file must
// have exactly the same keys: the Dictionary type enforces it at check time.
// Product facts come from the repository docs (README.md, docs/product.md,
// docs/review.md). Add no claim that they lack.

export const es = {
  meta: {
    title: 'PoliHarness: tus materias, tus archivos y tu IA en una sola terminal',
    description:
      'Poli compara tu trabajo con la rúbrica y te muestra qué falta, con las líneas que lo respaldan. Funciona en la terminal y solo lee tus archivos.',
  },
  skip: 'Saltar al contenido',
  nav: {
    label: 'Principal',
    example: 'Ejemplo',
    today: 'Qué funciona hoy',
    install: 'Instalación',
    privacy: 'Privacidad',
  },
  lang: { label: 'Idioma', es: 'Español', en: 'English' },
  hero: {
    headline: 'Tus materias, tus archivos y tu IA en una sola terminal.',
    lead: 'Poli compara tu trabajo con la rúbrica y te muestra qué falta, con las líneas que lo respaldan. Solo lee: no edita tus archivos.',
    install: 'Instalar Poli',
    today: 'Ver qué funciona hoy',
  },
  what: {
    title: 'Qué hace Poli',
    coursework: {
      title: 'Tus materias',
      body: 'Reúne cursos, tareas, fechas de entrega y rúbricas en un solo lugar. Hoy funciona con datos de demostración. La conexión con Aula Virtual Espol (Canvas) está planeada.',
    },
    files: {
      title: 'Tus archivos',
      body: 'Lee la carpeta que autorices para cada tarea y la compara con lo que pide la rúbrica. Solo lee: no edita nada.',
    },
    ai: {
      title: 'Tu IA',
      body: 'Usa el proveedor que elijas, con tu propia clave: Gemini, OpenRouter o DeepSeek. Poli te pide permiso antes de compartir material con él.',
    },
  },
  example: {
    title: 'Ejemplo',
    intro:
      'Así responde Poli a una pregunta sobre una propuesta de investigación. Es la salida real de poli demo, con datos simulados y sin conexión a una IA externa.',
    sampleLabel: 'Salida de poli demo',
    caption: 'Salida real de poli demo, sin cambios. Puedes reproducirla con el mismo comando.',
    legendTitle: 'Los cinco estados de una revisión',
    legendIntro:
      'El ejemplo muestra tres. El informe completo de una revisión usa estos cinco, siempre con palabras además de los símbolos.',
    statuses: {
      satisfied: 'La evidencia revisada respalda todo el criterio dentro del alcance indicado.',
      partial: 'La evidencia respalda una parte y señala lo que falta.',
      missing: 'Tras revisar por completo el alcance relevante, se comprueba que falta.',
      unverified:
        'Existe una afirmación o un archivo relacionado, pero no hay forma de confirmarlo de manera independiente.',
      unknown: 'El requisito o la información disponible está demasiado incompleto para evaluarlo.',
    },
  },
  today: {
    title: 'Qué funciona hoy',
    intro: 'Cada elemento indica si ya puedes usarlo o si sigue en planificación.',
    confirmed: 'Confirmado el',
  },
  install: {
    title: 'Instalación',
    plannedTitle: 'El instalador todavía no está disponible',
    plannedBody:
      'El instalador de un comando y los binarios firmados no están listos. Cuando lo estén, aparecerán aquí con su suma de verificación.',
    sourceTitle: 'Compila desde el código',
    sourceBody: 'Necesitas Go 1.26 o superior. Estos comandos funcionan hoy.',
    sourceReadme: 'Más detalles en el README',
    platformsTitle: 'Descargas por plataforma',
    verifyTitle: 'Verifica la descarga',
    download: 'Descargar',
    checksum: 'SHA-256',
    signature: 'Firma',
  },
  firstSteps: {
    title: 'Primeros pasos',
    intro: 'Estos comandos no necesitan cuenta, clave ni conexión a una IA.',
    demo: 'Ejecuta un ejemplo guiado con datos simulados.',
    menu: 'Abre el menú interactivo, desde donde puedes explorar los cursos, las tareas y la semana de demostración.',
    tasks: 'Lista las tareas de demostración.',
    week: 'Muestra las entregas de la semana.',
    note: 'Si compilaste desde el código, usa ./bin/poli en lugar de poli.',
  },
  privacy: {
    title: 'Privacidad y seguridad',
    readOnly: 'Poli solo lee. No edita tus archivos.',
    consent:
      'Antes de compartir material con un proveedor de IA, Poli te muestra el destino y el alcance y te pide permiso una vez por sesión.',
    offline: 'Consultar cursos y tareas, la demostración y el ejemplo guiado no usan IA ni hacen peticiones a un modelo.',
    keys: 'Tu clave de API se guarda solo en memoria de forma predeterminada. Guardarla en un archivo exige una confirmación aparte y queda sin cifrar.',
    charges:
      'Si usas un proveedor externo, tus conversaciones pueden generar cargos en tu cuenta, incluso con datos de ejemplo. Revisa los límites y las condiciones de tu proveedor.',
  },
  state: { available: 'Disponible', planned: 'Próximamente' },
  footer: {
    license: 'Licencia MIT',
    repo: 'Código en GitHub',
    security: 'Modelo de seguridad (en inglés)',
    roadmap: 'Hoja de ruta (en inglés)',
    notice:
      'PoliHarness es un proyecto independiente. No está afiliado ni respaldado por ESPOL ni por Instructure.',
  },
};

type DeepStrings<T> = { [K in keyof T]: T[K] extends string ? string : DeepStrings<T[K]> };
export type Dictionary = DeepStrings<typeof es>;
