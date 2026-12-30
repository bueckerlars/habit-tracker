import { createHash } from 'node:crypto'
import { readdirSync, readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'

const path = (name: string) => fileURLToPath(new URL(name, import.meta.url))

// Runs after the build of the app, because the service worker lists its files.
const files = readdirSync(path('./dist'), { recursive: true, withFileTypes: true })
  .filter((f) => f.isFile() && !f.name.startsWith('.') && f.name !== 'sw.js')
  .map((f) => `${f.parentPath}/${f.name}`.slice(path('./dist').length))
  .sort()
const hash = createHash('sha256')
for (const f of files) hash.update(f).update(readFileSync(path(`./dist${f}`)))

export default defineConfig({
  publicDir: false,
  resolve: { alias: { '@': path('./src') } },
  define: { FILES: JSON.stringify(files), BUILD: JSON.stringify(hash.digest('hex').slice(0, 16)) },
  build: {
    emptyOutDir: false,
    lib: { entry: path('./sw/sw.ts'), formats: ['iife'], name: 'sw', fileName: () => 'sw.js' },
  },
})
