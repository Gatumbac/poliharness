# PoliHarness website

Static Astro site for poliharness.dev. Spanish lives at / and English at /en/.
Run from this directory with Node 22.23.4 or later and npm.

```sh
npm ci
npm run dev
npm run check
npm run build
npx playwright install chromium
npm test
npm run preview
```

Tests use Python 3 to serve dist on loopback. Set CHROMIUM to use an existing
Chromium executable. TEST_URL may point to a running local preview instead.
Run npm audit and check both themes at 320, 390, 430, 768, 1366, 1440 and
1920 pixels before publishing.

## Publishing

The Azure workflow resolves the latest stable GitHub Release once per build.
It requires an exact match with the approved repository variables below,
verifies the signed manifest and stages the script before upload. Production
checks the public digest after deployment. Never set candidate variables.

The static output is dist. Distribution owns release selection, Sigstore
verification, approval, staging and deployment. For a stable build stage
the verified script unchanged at public/install.sh and set POLI_STABLE_TAG
to the approved vMAJOR.MINOR.PATCH tag and POLI_INSTALLER_SHA256 to its
approved lowercase hex digest. The build rejects incomplete inputs,
candidate tags and mismatched bytes. Do not commit the installer.

Without these inputs the site can be reviewed locally. Only loopback previews
enable copying without a verified release. Never deploy a preview over an
existing installation endpoint. Validate the public HTTPS digest after deployment.

## Assets and dependencies

The navigation uses a local copy of the [GitHub mark](https://github.githubassets.com/images/modules/logos_page/GitHub-Mark.png). The offline example runs as a standalone shell command after installation.

The site imports the original PNGs from `../docs/screenshots/`. They show
the installed v0.1.0 binary in xterm.js with approved coursework and a
fictional file reviewed by DeepSeek. Preserve terminal colors and layout.
Check every replacement for credentials, personal details and disclosure
permission before publishing. Update the corresponding guide and translations.

Astro generates static HTML. Astro Check and TypeScript validate components,
and Playwright exercises browser behavior. Geist and Geist Mono are bundled
from Fontsource with local OFL notices. The SVGO overrides keep css-what
and domutils on patched versions. Recheck them when upgrading Astro.
