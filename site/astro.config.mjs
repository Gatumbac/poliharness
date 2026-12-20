import { defineConfig } from 'astro/config';

// Deployment values come from the environment so a later deployment can set
// them without editing code. Locally the site is served from the root.
const site = process.env.SITE_URL || undefined;
const base = process.env.SITE_BASE || '/';

export default defineConfig({
  site,
  base,
  output: 'static',
});
