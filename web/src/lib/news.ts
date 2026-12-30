import { ref } from 'vue'
import { api } from './api'
import type { News } from './types'

/** Whether others reacted to or commented on my entries since I last looked. */
export const hasNews = ref(false)
let latest = 0 // an older answer must not bring the hint back
let reading: Promise<unknown> = Promise.resolve()

export async function checkNews() {
  const turn = ++latest
  await reading // or the server would still answer with the news from before
  const result = await api<{ unseen: boolean }>('GET', '/news').catch(() => undefined) // only a hint, not worth an error
  if (result && turn === latest) hasNews.value = result.unseen
}

export async function readNews() {
  const turn = ++latest
  const request = api<News[]>('POST', '/news/read')
  reading = request.catch(() => undefined)
  const news = await request
  if (turn === latest) hasNews.value = false
  return news
}
