import { readFileSync } from 'node:fs'
import vue from '@vitejs/plugin-vue'
import type { Plugin } from 'vite'
import { defineConfig } from 'vitest/config'
import { openingPage } from './build/openingPage'
import { dependencies } from './package.json' with { type: 'json' }

// The port must match VITE_PORT in Taskfile.yml: `wails3 dev` proxies to it.
const devServerPort = 9245

/** The licence of the fonts asks for its text beside them, and their files do not have it. */
function fontLicences(): Plugin {
  const fonts = Object.keys(dependencies).filter((name) => name.startsWith('@fontsource'))
  return {
    name: 'font-licences',
    apply: 'build',
    generateBundle() {
      const texts = fonts.map((name) => readFileSync(`node_modules/${name}/LICENSE`, 'utf8'))
      const source = texts.join('\n\n')
      this.emitFile({ type: 'asset', fileName: 'licenses/fonts.txt', source })
    },
  }
}

export default defineConfig({
  plugins: [vue(), openingPage(), fontLicences()],
  server: { host: '127.0.0.1', port: devServerPort, strictPort: true },
  // The window is the system WebKitGTK, so there are no older browsers to support.
  build: { target: 'es2023' },
  test: {
    environment: 'happy-dom',
    include: ['{src,build}/**/__tests__/*.test.ts'],
    // Styles are empty in the tests, but for those that a test reads as text.
    css: { include: [/\.css\?raw$/] },
  },
})
