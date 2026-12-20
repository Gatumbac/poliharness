// Interface strings in Spanish, the default language. The English file must
// have exactly the same keys: the Dictionary type enforces it at check time.
// Product facts come from the repository docs. Add no claim that they lack.

export const es = {
  meta: {
    title: 'PoliHarness: tus materias, tus archivos y tu IA en una sola terminal',
    description:
      'Poli compara tu trabajo con la rúbrica y te muestra qué falta, con las líneas que lo respaldan. Funciona en la terminal y solo lee tus archivos.',
  },
  skip: 'Saltar al contenido',
  nav: { label: 'Principal', today: 'Qué funciona hoy', install: 'Instalación' },
  lang: { label: 'Idioma', es: 'Español', en: 'English' },
  hero: {
    headline: 'Tus materias, tus archivos y tu IA en una sola terminal.',
    lead: 'Poli compara tu trabajo con la rúbrica y te muestra qué falta, con las líneas que lo respaldan. Solo lee: no edita tus archivos.',
    install: 'Instalar Poli',
    today: 'Ver qué funciona hoy',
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
    sourceNote: 'Mientras tanto, puedes compilar Poli desde el código con Go 1.26 o superior.',
    sourceLink: 'Instrucciones en el repositorio',
    platformsTitle: 'Descargas por plataforma',
    verifyTitle: 'Verifica la descarga',
    download: 'Descargar',
    checksum: 'SHA-256',
    signature: 'Firma',
  },
  state: { available: 'Disponible', planned: 'Próximamente' },
  footer: {
    license: 'Licencia MIT',
    repo: 'Código en GitHub',
    notice:
      'PoliHarness es un proyecto independiente. No está afiliado ni respaldado por ESPOL ni por Instructure.',
  },
};

type DeepStrings<T> = { [K in keyof T]: T[K] extends string ? string : DeepStrings<T[K]> };
export type Dictionary = DeepStrings<typeof es>;
