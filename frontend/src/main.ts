import { createPinia } from 'pinia'
import { createApp } from 'vue'
import * as windowEdgeBindings from '../bindings/github.com/Gabrielsilvamagalhaes/Pegasus/internal/app/windowedgeservice'
import App from './App.vue'
import { useFontPainting } from './composables/fonts/useFontPainting'
import { useThemePainting } from './composables/themes/useThemePainting'
import { useWindowEdge } from './composables/window/useWindowEdge'
import { createTranslations } from './locales/createTranslations'
import { createLocalFontStorage } from './services/fonts/fontStorage'
import { rememberLook } from './services/opening/rememberLook'
import { provideServices } from './services/provideServices'
import { createLocalThemeStorage } from './services/themes/themeStorage'
import { createWailsWindowEdgeService } from './services/window/windowEdgeService'
import { narrowWindow } from './stores/window/useSidebarStore'
import '@fontsource-variable/schibsted-grotesk/wght.css'
import './styles/fonts.css'
import './styles/base.css'
import './styles/controls.css'
import './styles/glass.css'

const app = createApp(App)
app.use(createPinia())
app.use(createTranslations())
provideServices(app)
// Before the wait for the font, so that the window opens in its own colors.
useThemePainting(createLocalThemeStorage(window.localStorage), document.documentElement)
useWindowEdge(createWailsWindowEdgeService(windowEdgeBindings), window.matchMedia(narrowWindow))
rememberLook(document.documentElement, window.localStorage)
const fontStorage = createLocalFontStorage(window.localStorage)
await useFontPainting(fontStorage, document.documentElement, document.fonts).ready
app.mount('#app')
