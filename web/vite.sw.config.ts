import { readdirSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'

const path = (name: string) => fileURLToPath(new URL(name, import.meta.url))

// Runs after the build of the app, because the service worker lists its files.
export default defineConfig({
  publicDir: false,
  resolve: { alias: { '@': path('./src') } },
  define: {
    FILES: JSON.stringify(
      readdirSync(path('./dist'), { recursive: true, withFileTypes: true })
        .filter((f) => f.isFile() && !f.name.startsWith('.'))
        .map((f) => `${f.parentPath}/${f.name}`.slice(path('./dist').length)),
    ),
  },
  build: {
    emptyOutDir: false,
    lib: { entry: path('./sw/sw.ts'), formats: ['iife'], name: 'sw', fileName: () => 'sw.js' },
  },
})
