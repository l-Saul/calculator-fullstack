import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

/**
 * Ports come from "make dev", with the same defaults for "npm run dev".
 * strictPort makes Vite fail instead of moving to another port, so the
 * printed link is always right. The /api proxy keeps the browser on one
 * origin, so the app uses the same relative URLs in development and in
 * Docker, and the API needs no CORS setup.
 */
const webPort = Number(process.env.WEB_PORT ?? 7340)
const apiPort = Number(process.env.API_PORT ?? 7341)

export default defineConfig({
  plugins: [react()],
  server: {
    port: webPort,
    strictPort: true,
    proxy: {
      '/api': `http://localhost:${apiPort}`,
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    coverage: {
      provider: 'v8',
      reporter: ['text', 'html'],
      include: ['src/**/*.{ts,tsx}'],
      exclude: ['src/main.tsx', 'src/test/**', 'src/**/*.test.{ts,tsx}'],
    },
  },
})
