import { createPinia } from 'pinia'
import { createApp } from 'vue'
import App from './App.vue'
import { createTranslations } from './locales/createTranslations'
import { provideServices } from './services/provideServices'
import './styles/base.css'

const app = createApp(App)
app.use(createPinia())
app.use(createTranslations())
provideServices(app)
app.mount('#app')
