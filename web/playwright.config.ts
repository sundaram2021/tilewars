import { defineConfig } from "@playwright/test"

export default defineConfig({
  testDir: "tests",
  workers: 1,
  use: {
    baseURL: "http://127.0.0.1:8080",
    launchOptions: { executablePath: process.env.CHROMIUM_PATH, args: ["--disable-gpu"] },
    viewport: { width: 1366, height: 860 },
  },
})
