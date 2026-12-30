import { shareDays } from '@/features/habits/format'
import { amountText, formatDay, t } from '@/lib/i18n'
import type { Review } from '@/lib/types'
import type { Highlight } from './highlights'
import { cleanDays, highlights } from './highlights'

const WIDTH = 1080
const HEIGHT = 1350
const MARGIN = 80
const INNER = WIDTH - 2 * MARGIN
const opacity = [0, 0.3, 0.52, 0.76, 1] // as in YearGrid.vue

function rows(review: Review, names: boolean): Highlight[] {
  const clean = [...review.clean].sort((a, b) => b.days - a.days)
  // Without other habits the clean days are on top already.
  if (!review.active_days)
    return names ? clean.slice(0, 5).map((h) => ({ label: `${h.emoji} ${h.name}`, value: t('cleanDays', h.days) })) : []
  // Only the best one: a sum over several habits could be more than the days of the year.
  const out = [...highlights(review), ...cleanDays({ ...review, clean: clean.slice(0, 1) })]
  return names ? out : out.map((row) => ({ ...row, habit: undefined }))
}

let latest = 0

/**
 * Draws the picture to share and tells whether it did: a newer call may have taken over while
 * this one waited, and drawing it late could show names that were switched off since.
 * Colors come from the theme of the page, so the canvas must be part of it.
 */
export async function drawReview(
  canvas: HTMLCanvasElement,
  review: Review,
  year: number,
  today: string,
  names: boolean,
) {
  const lines = rows(review, names)
  const days = shareDays(review.days)
  const title = t('reviewOfMine', year, today > `${year}-12-31`)
  // The font comes in parts for different scripts. Without it, or if that takes long, the picture still works.
  const call = ++latest
  const font = document.fonts.load('600 32px "Geist Variable"', title + JSON.stringify(lines)).catch(() => {})
  await Promise.race([font, new Promise((resolve) => setTimeout(resolve, 2000))])
  if (call !== latest) return false

  canvas.width = WIDTH
  canvas.height = HEIGHT
  const c = canvas.getContext('2d')!
  const style = getComputedStyle(canvas)
  const color = (name: string) => style.getPropertyValue(name)
  const text = (value: string, x: number, y: number, size: number, muted = false, weight = 600) => {
    c.font = `${weight} ${size}px "Geist Variable", sans-serif`
    c.fillStyle = color(muted ? '--muted-foreground' : '--foreground')
    c.fillText(value, x, y)
    return c.measureText(value).width
  }

  c.fillStyle = color('--background')
  c.fillRect(0, 0, WIDTH, HEIGHT)
  text(title, MARGIN, 116, 60)

  // Both halves of the year are as wide as the lines below. The second one can reach into a 28th week.
  const weekdayOf = (day: string) => (new Date(day).getUTCDay() + 6) % 7
  const step = (INNER + 5) / (weekdayOf(`${year}-07-01`) === 6 ? 28 : 27)
  const cell = step - 5
  const half = 34 + 7 * step // with the names of the months

  // What is left of the height is spread evenly between the parts.
  const lineHeight = Math.min(72, 280 / lines.length)
  const gap = (HEIGHT - 116 - 136 - 2 * half - 20 - lines.length * lineHeight - 88) / (lines.length ? 4 : 3)
  let y = 116 + gap

  const numbers: [number, string][] = review.active_days
    ? [
        [review.active_days, t('activeDays', review.active_days)],
        [review.done, t('timesDone', review.done)],
      ]
    : [[Math.max(...review.clean.map((h) => h.days)), t('cleanTotal')]] // of the best one, like below
  numbers.forEach(([n, label], i) => {
    const x = MARGIN + (i * INNER) / 2
    text(amountText(n), x, y + 88, 112)
    text(label, x, y + 134, 32, true, 400)
  })
  y += 136 + gap

  for (const [first, last] of [
    ['01-01', '06-30'],
    ['07-01', '12-31'],
  ]) {
    const start = new Date(`${year}-${first}`)
    const offset = weekdayOf(`${year}-${first}`)
    for (let i = 0; ; i++) {
      const day = new Date(start.getTime() + i * 86_400_000).toISOString().slice(0, 10)
      if (day > `${year}-${last}`) break
      const cellX = MARGIN + Math.floor((i + offset) / 7) * step
      const cellY = y + 34 + ((i + offset) % 7) * step
      if (day.endsWith('-01')) text(formatDay(day, { month: 'short' }), cellX, y + 20, 26, true, 400)
      const square = (fill: string, alpha: number) => {
        c.fillStyle = color(fill)
        c.globalAlpha = alpha
        c.beginPath()
        c.roundRect(cellX, cellY, cell, cell, 6)
        c.fill()
        c.globalAlpha = 1
      }
      square('--foreground', day > today ? 0.03 : 0.08)
      square('--habit', opacity[days[day]?.level ?? 0]!)
    }
    y += half + 20
  }
  y += gap - 20

  for (const { label, value, habit } of lines) {
    c.fillStyle = color('--foreground')
    c.globalAlpha = 0.1
    c.fillRect(MARGIN, y, INNER, 2)
    c.globalAlpha = 1
    const base = y + lineHeight / 2 + 12
    c.font = '600 32px "Geist Variable", sans-serif'
    const valueX = WIDTH - MARGIN - c.measureText(value).width
    text(value, valueX, base, 32)
    c.font = '400 32px "Geist Variable", sans-serif'
    const labelWidth = text(shorten(c, label, valueX - MARGIN - 32), MARGIN, base, 32, true, 400)
    if (habit) {
      const name = shorten(c, habit, valueX - MARGIN - labelWidth - 56)
      text(name, valueX - 24 - c.measureText(name).width, base, 32, false, 400)
    }
    y += lineHeight
  }

  text('Habit Tracker', MARGIN, HEIGHT - 64, 28, true, 400)
  return true
}

function shorten(c: CanvasRenderingContext2D, value: string, width: number) {
  if (c.measureText(value).width <= width) return value
  const letters = [...new Intl.Segmenter().segment(value)].map((s) => s.segment) // keeps emoji in one piece
  while (letters.length && c.measureText(`${letters.join('').trimEnd()}…`).width > width) letters.pop()
  return `${letters.join('').trimEnd()}…`
}
