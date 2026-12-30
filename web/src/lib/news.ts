import { ref } from 'vue'
import { api } from './api'
import type { News } from './types'

/** Whether others reacted to or commented on my entries since I last looked. */
export const hasNews = ref(false)
let latest = 0 // an older answer must not bring the hint back

export async function checkNews() {
  const turn = ++latest
  const result = await api<{ unseen: boolean }>('GET', '/news').catch(() => undefined) // only a hint, not worth an error
  if (result && turn === latest) hasNews.value = result.unseen
}

export async function readNews() {
  const turn = ++latest
  const news = await api<News[]>('POST', '/news/read')
  if (turn === latest) hasNews.value = false
  return news
}
