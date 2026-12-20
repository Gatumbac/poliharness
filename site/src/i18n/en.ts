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
  nav: {
    label: 'Main',
    example: 'Example',
    today: 'What works today',
    install: 'Install',
    privacy: 'Privacy',
  },
  lang: { label: 'Language', es: 'Español', en: 'English' },
  hero: {
    headline: 'Bring your coursework, files, and AI together in one terminal.',
    lead: 'Poli compares your work with the rubric and shows what is missing, with the lines that back it up. It only reads: it never edits your files.',
    install: 'Install Poli',
    today: 'See what works today',
  },
  what: {
    title: 'What Poli does',
    coursework: {
      title: 'Your coursework',
      body: 'It gathers courses, tasks, due dates and rubrics in one place. Today it works with demo data. The connection to Aula Virtual Espol (Canvas) is planned.',
    },
    files: {
      title: 'Your files',
      body: 'It reads the folder you authorize for each task and compares it with what the rubric asks. It only reads: it never edits anything.',
    },
    ai: {
      title: 'Your AI',
      body: 'It uses the provider you choose, with your own key: Gemini, OpenRouter or DeepSeek. Poli asks for your permission before sharing material with it.',
    },
  },
  example: {
    title: 'Example',
    intro:
      'This is how Poli answers a question about a research proposal. It is the real output of poli demo, with simulated data and no connection to an external AI.',
    sampleLabel: 'Output of poli demo',
    caption:
      'Real output of poli demo, unchanged. You can reproduce it with the same command. Poli speaks Spanish only. In short: the research question is defined, the sample is described but recruitment is missing, and the timeline is missing.',
    legendTitle: 'The five states of a review',
    legendIntro:
      'The example shows three. A full review report uses these five, always with words as well as symbols.',
    statuses: {
      satisfied: 'The inspected evidence supports the whole criterion within the stated scope.',
      partial: 'The evidence supports one part and points out what is still missing.',
      missing: 'After a complete inspection of the relevant scope, the omission is confirmed.',
      unverified:
        'A related claim or file exists, but there is no way to confirm it independently.',
      unknown: 'The requirement or the available information is too incomplete to assess.',
    },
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
    sourceTitle: 'Build from source',
    sourceBody: 'You need Go 1.26 or newer. These commands work today.',
    sourceReadme: 'More details in the README',
    platformsTitle: 'Downloads by platform',
    verifyTitle: 'Verify the download',
    download: 'Download',
    checksum: 'SHA-256',
    signature: 'Signature',
  },
  firstSteps: {
    title: 'First steps',
    intro: 'These commands need no account, key or connection to an AI.',
    demo: 'Runs a guided example with simulated data.',
    menu: 'Opens the interactive menu, where you can explore the demo courses, tasks and week.',
    tasks: 'Lists the demo tasks.',
    week: 'Shows the deadlines for the week.',
    note: 'If you built from source, use ./bin/poli instead of poli.',
  },
  privacy: {
    title: 'Privacy and security',
    readOnly: 'Poli only reads. It never edits your files.',
    consent:
      'Before sharing material with an AI provider, Poli shows you the destination and the scope and asks for your permission once per session.',
    offline: 'Browsing courses and tasks, the demo and the guided example use no AI and make no requests to a model.',
    keys: 'Your API key is kept in memory only by default. Saving it to a file needs a separate confirmation and is stored unencrypted.',
    charges:
      'If you use an external provider, your conversations can generate charges on your account, even with sample data. Check the limits and terms of your provider.',
  },
  state: { available: 'Available', planned: 'Planned' },
  footer: {
    license: 'MIT license',
    repo: 'Code on GitHub',
    security: 'Security model',
    roadmap: 'Roadmap',
    notice:
      'PoliHarness is an independent project. It is not affiliated with or endorsed by ESPOL or Instructure.',
  },
};
