const { defineConfig, devices } = require('@playwright/test')

module.exports = defineConfig({
  testDir: './e2e',
  workers: 1,
  use: {
    ignoreHTTPSErrors: true,
    trace: 'retain-on-failure',
    ...(process.env.PLAYWRIGHT_CHROME_PATH ? {
      launchOptions: { executablePath: process.env.PLAYWRIGHT_CHROME_PATH },
    } : {}),
  },
  projects: [
    { name: 'desktop', use: { ...devices['Desktop Chrome'] } },
    { name: 'mobile', use: { ...devices['Pixel 7'] } },
  ],
})
