import { createApp } from 'vue'
import { toast } from 'vue-sonner'
import App from './App.vue'
import { ApiError, openSession } from './lib/api'
import { errorText } from './lib/i18n'
import { router } from './router'
import StartupError from './StartupError.vue'
import './style.css'
import 'vue-sonner/style.css'

const app = createApp(App)
const errorCode = (error: unknown) => (error instanceof ApiError ? error.message : 'server_error')

// Every failed API call ends up here, so callers only handle errors they treat specially.
function report(error: unknown) {
  console.error(error)
  toast.error(errorText(errorCode(error)))
}
app.config.errorHandler = report

// Service workers need HTTPS or localhost. The app works without one, but neither offline nor with reminders.
if (import.meta.env.PROD) navigator.serviceWorker?.register('/sw.js').catch(console.error)

openSession().then(
  () => app.use(router).mount('#app'),
  // Without the session or a copy of it we cannot tell whether someone is signed in, so do not show a login page.
  (error) => createApp(StartupError, { code: errorCode(error) }).mount('#app'),
)
