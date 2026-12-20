import { defineCollection } from 'astro:content';
import { file } from 'astro/loaders';
import { capabilitySchema, installerSchema, releaseSchema } from './schemas.ts';

// Each data file is validated at build time. See schemas.ts for the rules.
const availability = defineCollection({
  loader: file('src/data/availability.json'),
  schema: capabilitySchema,
});

const releases = defineCollection({
  loader: file('src/data/releases.json'),
  schema: releaseSchema,
});

const installer = defineCollection({
  loader: file('src/data/installer.json'),
  schema: installerSchema,
});

export const collections = { availability, releases, installer };
