import { defineConfig } from '@playwright/test';

const baseURL = process.env.TEST_URL ?? 'http://127.0.0.1:4399';
export default defineConfig({
  testDir: 'tests',
  workers: 1,
  webServer: process.env.TEST_URL
    ? undefined
    : {
        command: 'python3 -m http.server 4399 --bind 127.0.0.1 --directory dist',
        url: baseURL,
      },
  use: {
    baseURL,
    launchOptions: { executablePath: process.env.CHROMIUM },
    reducedMotion: 'reduce',
  },
});
