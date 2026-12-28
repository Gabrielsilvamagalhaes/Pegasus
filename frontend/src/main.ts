import { createPinia } from 'pinia'
import { createApp } from 'vue'
import App from './App.vue'
import { createTranslations } from './locales/createTranslations'
import { provideServices } from './services/provideServices'
import { loadTerminalFont } from './services/terminal/loadTerminalFont'
import '@fontsource-variable/schibsted-grotesk/wght.css'
import '@fontsource/jetbrains-mono/400.css'
import '@fontsource/jetbrains-mono/700.css'
import './styles/base.css'
import './styles/controls.css'

const app = createApp(App)
app.use(createPinia())
app.use(createTranslations())
provideServices(app)
await loadTerminalFont(document.fonts)
app.mount('#app')
