import { createPinia } from 'pinia'
import { createApp } from 'vue'
import App from './App.vue'
import { useThemePainting } from './composables/themes/useThemePainting'
import { createTranslations } from './locales/createTranslations'
import { provideServices } from './services/provideServices'
import { loadTerminalFont } from './services/terminal/loadTerminalFont'
import { createLocalThemeStorage } from './services/themes/themeStorage'
import '@fontsource-variable/schibsted-grotesk/wght.css'
import '@fontsource/jetbrains-mono/400.css'
import '@fontsource/jetbrains-mono/700.css'
import './styles/base.css'
import './styles/controls.css'
import './styles/glass.css'

const app = createApp(App)
app.use(createPinia())
app.use(createTranslations())
provideServices(app)
// Before the wait for the font, so that the window opens in its own colors.
useThemePainting(createLocalThemeStorage(window.localStorage), document.documentElement)
await loadTerminalFont(document.fonts)
app.mount('#app')
