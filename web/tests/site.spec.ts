import { test, expect } from '@playwright/test';

const command = 'curl -fsSL https://poliharness.dev/install.sh | sh';
for (const lang of ['es', 'en']) {
  test(lang + ' responsive layout and local resources', async ({ page }) => {
    const external: string[] = [];
    page.on('request', (request) => {
      if (new URL(request.url()).hostname !== '127.0.0.1') external.push(request.url());
    });
    await page.goto(lang === 'es' ? '/' : '/en/');
    await expect(page.locator('html')).toHaveAttribute('lang', lang);
    await expect(page.locator('.command code')).toHaveText([command, command, 'poli demo']);
    const content = await page.locator('body').textContent();
    await expect(page.locator('main')).not.toContainText(/PoliHarness\s+dev\b/);
    expect(content).not.toMatch(
      /\b(?:demostración|fake\d*|beta|borrador|draft(?!\.md)|pruebas?)\b|example\.invalid/i,
    );
    await expect(page.locator('#privacy')).toContainText(lang === 'es' ? 'tu token' : 'your token');
    await expect(page.locator('a[href^="https://github.com"][target="_blank"][rel~="noopener"]')).toHaveCount(await page.locator("body[data-release]").count() ? 11 : 10);
    await expect(page.locator('a[href^="#"][target]')).toHaveCount(0);
    await expect(page.locator(".hero")).not.toContainText("poli demo");
    for (const detail of await page.locator("#install details").all()) {
      await detail.locator("summary").click();
      await expect(detail.locator("code")).toBeVisible();
    }
    await expect(page.locator("#install details code")).toHaveText(['poli demo', '~/.local/bin/poli']);
    await page.evaluate(() => window.scrollTo({ top: 0, behavior: "instant" }));
    const screenshots = page.locator('.screen img');
    await expect(screenshots).toHaveCount(7);
    await screenshots.evaluateAll(images => Promise.all(images.map(image => (image as HTMLImageElement).decode())));
    await expect(page.locator('#privacy .screen img')).toHaveAttribute('src', /permission.*png/);
    await expect(page.locator('#report .screen img')).toHaveAttribute('src', /report.*png/);
    await expect(page.locator('footer a[href$="/privacy.md"]')).toHaveCount(1);
    await expect(page.locator('#install > div > p code').last()).toHaveText('poli');
    for (const colorScheme of ['light', 'dark'] as const) {
      await page.emulateMedia({ colorScheme });
      for (const width of [320, 390, 430, 768, 899, 900, 901, 1366, 1440, 1920]) {
        await page.setViewportSize({ width, height: 800 });
        await expect(page.locator(".cta")).toBeVisible();
        await expect(page.locator('header')).toHaveCSS('height', width <= 640 ? '61px' : '73px');
        await expect(page.locator('.hero .command')).toBeInViewport({ ratio: 1 });
        expect(await page.evaluate(() => document.documentElement.scrollWidth), String(width)).toBe(
          width,
        );
      }
    }
    expect(external).toEqual([]);
    await expect(page.locator('[data-copy]').first()).toBeVisible();
  });
}

test('copy, fallback, themes and language', async ({ page, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write']);
  await page.goto('/#install');
  await page.locator('#install [data-copy]').first().click();
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(command);
  await page.locator('#install summary').first().click();
  await page.locator('#install details [data-copy]').click();
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('poli demo');
  await page.evaluate(() => Object.defineProperty(navigator, 'clipboard', { value: undefined }));
  await page.locator('#install [data-copy]').first().click();
  expect(await page.evaluate(() => getSelection()?.toString())).toBe(command);
  await page.waitForTimeout(2700);
  await expect(page.locator('#install output').first()).toHaveText("Copia el texto seleccionado");
  const system = page.getByRole('radio', { name: 'Automático' });
  await expect(system).toBeChecked();
  await system.press('ArrowRight');
  await expect(page.getByRole('radio', { name: 'Oscuro' })).toBeChecked();
  await page.locator('[data-language]').click();
  await expect(page).toHaveURL(/en\/#install$/);
  await expect(page.locator('html')).toHaveCSS('color-scheme', 'dark');
  await expect(page.getByRole('radio', { name: 'Dark' })).toBeChecked();
  await page.getByRole('radio', { name: 'Light' }).check();
  await expect(page.locator('html')).toHaveCSS('color-scheme', 'light');
  await page.emulateMedia({ colorScheme: 'dark' });
  await page.locator('.theme input[value=auto]').check();
  await expect(page.locator('html')).toHaveCSS('color-scheme', 'dark');
});

test('keyboard navigation, scenes and zoom', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto('/');
  const menu = page.locator("#menu");
  await menu.press("Enter");
  await page.keyboard.press("Tab");
  await expect(page.locator("nav a").first()).toBeFocused();
  await page.keyboard.press("Shift+Tab");
  await expect(menu).toBeFocused();
  await page.keyboard.press("Escape");
  await menu.press("Space");
  await page.keyboard.press("Escape");
  await expect(menu).toBeFocused();
  await page.locator('#menu').click();
  await page.locator('nav a').first().click();
  await expect(page.locator('nav')).toBeHidden();
  for (const button of await page.locator('.switcher button').all()) {
    await button.press('Enter');
    await expect(page.locator('.scene:visible')).toHaveCount(1);
    await expect(page.locator('.scene:visible')).toHaveAttribute(
      'id',
      (await button.getAttribute('aria-controls'))!,
    );
  }
  const expand = page.locator('.scene:visible [data-expand]');
  await expand.click();
  await expect(page.locator('dialog')).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(expand).toBeFocused();
});

test('static experience without scripts', async ({ browser }) => {
  const page = await browser.newPage({
    javaScriptEnabled: false,
    viewport: { width: 320, height: 720 },
  });
  await page.goto('/');
  await expect(page.locator('.scene:visible')).toHaveCount(4);
  await expect(page.locator('.hero code')).toHaveText(command);
  await expect(page.locator('nav')).toBeVisible();
  await page.close();
});

test('each terminal ends at the screenshot edge', async ({ page }) => {
  await page.goto('/');
  for (const width of [390, 900, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    for (const button of await page.locator('.switcher button').all()) {
      await button.click();
      const gap = await page.locator('.scene:visible .terminal').evaluate(terminal =>
        terminal.getBoundingClientRect().bottom -
        terminal.querySelector('.screen img')!.getBoundingClientRect().bottom,
      );
      expect(Math.abs(gap)).toBeLessThanOrEqual(2);
    }
  }
});
