import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vitest/config'

// The port must match VITE_PORT in Taskfile.yml: `wails3 dev` proxies to it.
const devServerPort = 9245

export default defineConfig({
  plugins: [vue()],
  server: { host: '127.0.0.1', port: devServerPort, strictPort: true },
  // The window is the system WebKitGTK, so there are no older browsers to support.
  build: { target: 'es2023' },
  test: {
    environment: 'happy-dom',
    include: ['src/**/__tests__/*.test.ts'],
    // Styles are empty in the tests, but for those that a test reads as text.
    css: { include: [/\.css\?raw$/] },
  },
})
