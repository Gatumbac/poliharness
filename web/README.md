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

The Azure workflow currently stages only v0.1.0-rc.1 for first installs.
It verifies the signed manifest and pinned script before every upload,
passes POLI_RC_TAG and POLI_RC_SHA256 to Astro and checks the public
digest after production deployment. Remove this exception when switching
to stable releases. Do not combine the two channels.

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

The SVGs under src/assets illustrate the Spanish terminal at cb0e557.
Home, compact home, conversation and consent use offline TUI model views.
Tasks and detail use panel goldens. Both report excerpts use chat review
goldens. The examples replace fixture identifiers, assignment names and
provider labels with illustrative data. No live provider was contacted.
Preserve cell positions, results and theme colors when refreshing these
views. Never include credentials, private coursework or local paths.

Astro generates static HTML. Astro Check and TypeScript validate components,
and Playwright exercises browser behavior. Geist and Geist Mono are bundled
from Fontsource with local OFL notices. The SVGO overrides keep css-what
and domutils on patched versions. Recheck them when upgrading Astro.
