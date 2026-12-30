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
const sha256 = (data: string | Buffer) => createHash('sha256').update(data).digest('base64')
const hashes = Object.fromEntries(files.map((f) => [f, `sha256-${sha256(readFileSync(path(`./dist${f}`)))}`]))
const build = createHash('sha256').update(JSON.stringify(hashes)).digest('hex').slice(0, 16)

export default defineConfig({
  publicDir: false,
  resolve: { alias: { '@': path('./src') } },
  define: { FILES: JSON.stringify(hashes), BUILD: JSON.stringify(build) },
  build: {
    emptyOutDir: false,
    lib: { entry: path('./sw/sw.ts'), formats: ['iife'], name: 'sw', fileName: () => 'sw.js' },
  },
})
