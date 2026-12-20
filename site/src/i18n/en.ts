import type { Dictionary } from './es.ts';

// English strings. Typed as Dictionary so a missing or extra key fails the
// check. The product itself speaks Spanish only, so copy here must not
// suggest English support in Poli.

export const en: Dictionary = {
  meta: {
    title: 'PoliHarness: bring your coursework, files, and AI together in one terminal',
    description:
      'Poli compares your work with the rubric and shows what is missing, with the lines that back it up. It runs in the terminal and only reads your files.',
  },
  skip: 'Skip to content',
  nav: { label: 'Main', today: 'What works today', install: 'Install' },
  lang: { label: 'Language', es: 'Español', en: 'English' },
  hero: {
    headline: 'Bring your coursework, files, and AI together in one terminal.',
    lead: 'Poli compares your work with the rubric and shows what is missing, with the lines that back it up. It only reads: it never edits your files.',
    install: 'Install Poli',
    today: 'See what works today',
  },
  today: {
    title: 'What works today',
    intro: 'Each item says whether you can use it now or whether it is still planned.',
    confirmed: 'Confirmed on',
  },
  install: {
    title: 'Install',
    plannedTitle: 'The installer is not available yet',
    plannedBody:
      'The one-command installer and the signed binaries are not ready. When they are, they will appear here with their checksums.',
    sourceNote: 'Meanwhile, you can build Poli from source with Go 1.26 or newer.',
    sourceLink: 'Instructions in the repository',
    platformsTitle: 'Downloads by platform',
    verifyTitle: 'Verify the download',
    download: 'Download',
    checksum: 'SHA-256',
    signature: 'Signature',
  },
  state: { available: 'Available', planned: 'Planned' },
  footer: {
    license: 'MIT license',
    repo: 'Code on GitHub',
    notice:
      'PoliHarness is an independent project. It is not affiliated with or endorsed by ESPOL or Instructure.',
  },
};
