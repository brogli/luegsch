import { fileURLToPath, URL } from 'node:url'

import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [vue(), tailwindcss()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  // The Go binary embeds this dir; public/.gitkeep keeps it in git after emptyOutDir.
  build: { outDir: '../backend/web/dist', emptyOutDir: true },
  // changeOrigin: the backend rejects requests not addressed to its own host (SEC-1).
  server: { proxy: { '/api': { target: 'http://127.0.0.1:8484', changeOrigin: true } } },
})
