import { createApp } from 'vue'
import 'normalize.css/normalize.css' // A modern alternative to CSS resets
import '@/styles/index.scss' // global css
import pinia from '@/store'
import router from '@/router'
import '@/entrypoint'
import i18n from '@/lang' // internationalization
import SvgIcon from '@/components/SvgIcon/index.vue' // svg component
// import 'element-plus/dist/index.css'
import 'element-plus/theme-chalk/dark/css-vars.css'
import 'virtual:svg-icons-register' // register svg sprite map
import App from './App.vue'

async function bootstrap() {
  if (import.meta.env.VITE_APP_DEMO === 'true') {
    const { setupDemo } = await import('@/demo')
    setupDemo()
  }
  const app = createApp(App)
  app.use(pinia)
  app.use(router)
  app.use(i18n)
  app.component('SvgIcon', SvgIcon)
  app.mount('#app')
}

void bootstrap()
