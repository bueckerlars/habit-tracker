import { useEventListener, useLocalStorage } from '@vueuse/core'
import { computed, ref } from 'vue'
import { api, ApiError } from './api'
import { locale } from './i18n'
import { session } from './session'

/** Who switched notifications on in this browser, so that nobody else who logs in here gets them. */
const subscriber = useLocalStorage('push', 0)

const supported = 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window
const permission = ref(supported && Notification.permission)
useEventListener(document, 'visibilitychange', () => {
  permission.value = supported && Notification.permission // may have changed in the settings of the browser
})

// An iPad claims to be a Mac.
const isIOS =
  /iPhone|iPad/.test(navigator.userAgent) || (/Macintosh/.test(navigator.userAgent) && navigator.maxTouchPoints > 1)

/** Why notifications are impossible on this device, as a key for t(). */
export const pushProblem = computed(() => {
  if (!isSecureContext) return 'pushNeedsHttps'
  if (!supported)
    return isIOS && !matchMedia('(display-mode: standalone)').matches ? 'pushNeedsHomeScreen' : 'pushUnsupported'
  return permission.value === 'denied' ? 'pushBlocked' : undefined
})
export const pushOn = computed(
  () => !!session.user && subscriber.value === session.user.id && permission.value === 'granted',
)

async function subscribe() {
  const { pushManager } = await navigator.serviceWorker.ready
  const { key } = await api<{ key: string }>('GET', '/me/push')
  const create = () => pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: key })
  const subscription = await create().catch(async () => {
    await (await pushManager.getSubscription())?.unsubscribe() // one for an earlier key of the server is in the way
    return create()
  })
  await api('PUT', '/me/push', { ...subscription.toJSON(), locale: locale.value })
}

/** Must be called right after a tap, otherwise some browsers do not ask for the permission. */
export async function enablePush() {
  permission.value = await Notification.requestPermission()
  if (permission.value !== 'granted') return
  if (!(await navigator.serviceWorker.getRegistration())) throw new ApiError('push_unavailable')
  try {
    await subscribe()
  } catch (error) {
    if (error instanceof ApiError) throw error
    console.error(error)
    throw new ApiError('push_unavailable')
  }
  subscriber.value = session.user!.id
}

export async function disablePush() {
  await api('DELETE', '/me/push')
  subscriber.value = 0
  await dropSubscription()
}

async function dropSubscription() {
  const { pushManager } = await navigator.serviceWorker.ready
  await (await pushManager.getSubscription())?.unsubscribe()
}

/** Brings the server up to date, for example after a new login, or ends what the last user left behind. */
export async function syncPush() {
  if (!supported || !session.user) return
  try {
    if (pushOn.value) await subscribe()
    else if (subscriber.value !== session.user.id) await dropSubscription()
  } catch (error) {
    console.error(error) // the next start tries again
  }
}
