import { defineConfig } from '@playwright/test'
import { API_PORT, WEB_PORT } from './e2e/ports.ts'

export default defineConfig({
  testDir: 'e2e',
  globalTeardown: './e2e/teardown.ts',
  use: {
    baseURL: `http://localhost:${WEB_PORT}`,
    // An installed browser: msedge by default, or for example E2E_CHANNEL=chrome.
    channel: process.env.E2E_CHANNEL || 'msedge',
    trace: 'retain-on-failure',
  },
  webServer: [
    {
      command: 'node e2e/start-api.ts',
      url: `http://localhost:${API_PORT}/healthz`,
      timeout: 300_000,
      stdout: 'pipe',
    },
    {
      // --bypass-lock lets this run next to your own dev server.
      command: `npm run dev -- --port ${WEB_PORT} --strictPort --bypass-lock`,
      url: `http://localhost:${WEB_PORT}`,
      env: { VITE_API_TARGET: `http://localhost:${API_PORT}` },
    },
  ],
})
