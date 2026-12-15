import { defineConfig, devices } from '@playwright/test'

// A dedicated, configurable port keeps the suite from reusing an unrelated dev
// server. When the port is taken the run fails instead of testing another app.
const port = process.env.E2E_WEB_PORT ?? '5183'
const baseURL = `http://127.0.0.1:${port}`

export default defineConfig({
  testDir: './tests',
  use: { baseURL, ...devices['Desktop Chrome'] },
  webServer: {
    command: `pnpm --dir ../web dev --host 127.0.0.1 --port ${port} --strictPort`,
    url: baseURL,
    reuseExistingServer: false,
  },
})
