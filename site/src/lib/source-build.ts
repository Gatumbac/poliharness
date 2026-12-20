// Commands to build Poli from source, as documented in the README. They are
// plain constants reviewed in pull requests. The installer data file has its own
// stricter gates because its commands arrive through data.
export const REPOSITORY = 'https://github.com/Gatumbac/poliharness';

export const sourceBuildCommands = [
  `git clone ${REPOSITORY}.git`,
  'cd poliharness',
  'go build -o bin/poli ./cmd/poli',
  './bin/poli demo',
] as const;
