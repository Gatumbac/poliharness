import { z } from 'astro/zod';

// Schemas for the site data files. They are plain Zod objects with no Astro
// runtime dependency so that `npm test` can exercise every gate directly.
//
// The gates exist because a placeholder can ship as a real instruction. A
// planned item carries no command, link or checksum. An available item must
// carry everything the page needs, and every link must stay inside this
// repository's releases.

const RELEASES_PATH = '/Gatumbac/poliharness/releases/';

/**
 * True only for an https URL on github.com under this repository's releases.
 * The URL is parsed, not matched as text, so path traversal, user info and
 * look-alike hosts are judged by what they resolve to.
 */
export function isReleaseUrl(value: string): boolean {
  let url: URL;
  try {
    url = new URL(value);
  } catch {
    return false;
  }
  return (
    url.protocol === 'https:' &&
    url.hostname === 'github.com' &&
    url.port === '' &&
    url.username === '' &&
    url.password === '' &&
    url.pathname.startsWith(RELEASES_PATH)
  );
}

const slug = z.string().regex(/^[a-z0-9]+(-[a-z0-9]+)*$/, 'Use lowercase words joined by hyphens');

const requiredText = z.string().trim().min(1, 'Text must not be empty');

/** Every visible string exists in both languages. A missing one fails the build. */
export const bilingual = z.strictObject({
  es: requiredText,
  en: requiredText,
});

const isoDate = z
  .string()
  .regex(/^\d{4}-\d{2}-\d{2}$/, 'Use YYYY-MM-DD')
  .refine((value) => {
    const parsed = new Date(`${value}T00:00:00Z`);
    return !Number.isNaN(parsed.getTime()) && parsed.toISOString().startsWith(value);
  }, 'Not a real calendar date');

const releaseUrl = z
  .string()
  .refine(isReleaseUrl, `Must be an https://github.com${RELEASES_PATH} URL`);

const sha256 = z.string().regex(/^[a-f0-9]{64}$/, 'Use 64 lowercase hexadecimal characters');

/** What works today and what is planned. */
export const capabilitySchema = z.discriminatedUnion('state', [
  z.strictObject({
    id: slug,
    state: z.literal('planned'),
    title: bilingual,
    summary: bilingual,
  }),
  z.strictObject({
    id: slug,
    state: z.literal('available'),
    title: bilingual,
    summary: bilingual,
    // Date a maintainer last confirmed the entry against the product.
    confirmedOn: isoDate,
  }),
]);

/** One signed binary per platform. */
export const releaseSchema = z
  .discriminatedUnion('state', [
    z.strictObject({
      id: slug,
      state: z.literal('planned'),
      platform: z.enum(['linux', 'macos']),
      arch: z.enum(['amd64', 'arm64']),
    }),
    z.strictObject({
      id: slug,
      state: z.literal('available'),
      platform: z.enum(['linux', 'macos']),
      arch: z.enum(['amd64', 'arm64']),
      url: releaseUrl,
      sha256,
      signatureUrl: releaseUrl,
    }),
  ])
  .refine((release) => release.id === `${release.platform}-${release.arch}`, {
    message: 'The id must be the platform and architecture, for example linux-amd64',
    path: ['id'],
  });

// A command is one line of printable ASCII with no leading or trailing space.
// Several lines could hide a second command and non-ASCII characters could
// hide a look-alike host or option. The value is rejected, never trimmed, so
// the stored text is exactly what the reader copies.
const commandText = z
  .string()
  .regex(
    /^[\x21-\x7E]([\x20-\x7E]*[\x21-\x7E])?$/,
    'A command must be one line of printable ASCII without leading or trailing space',
  )
  .refine(
    (command) => (command.match(/https?:\/\/[^\s'"]+/gi) ?? []).every(isReleaseUrl),
    `Every URL in a command must be an https://github.com${RELEASES_PATH} URL`,
  );

// The installer shape is provisional. The final one comes from the
// distribution work, so only the rules that must hold for any shape are fixed.
const installerStep = z.strictObject({
  label: bilingual,
  command: commandText,
  note: bilingual.optional(),
});

const verification = z
  .strictObject({
    instructions: bilingual,
    checksumsUrl: releaseUrl.optional(),
    signatureUrl: releaseUrl.optional(),
  })
  .refine((value) => value.checksumsUrl !== undefined || value.signatureUrl !== undefined, {
    message: 'Provide a checksums URL, a signature URL or both',
  });

export const installerSchema = z.discriminatedUnion('state', [
  z.strictObject({
    id: z.literal('installer'),
    state: z.literal('planned'),
  }),
  z.strictObject({
    id: z.literal('installer'),
    state: z.literal('available'),
    steps: z.array(installerStep).min(1),
    verification,
  }),
]);
