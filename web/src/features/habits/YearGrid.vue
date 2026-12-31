<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { today } from '@/lib/clock'
import { amountText, formatDay, t, weekdayName } from '@/lib/i18n'
import type { DayRange, Days } from '@/lib/types'
import { cleanOn, pausedOn } from './format'

const props = defineProps<{
  days: Days
  /** Paused days without an entry are drawn as outlines. */
  breaks: DayRange[]
  color: string
  /** Of the counts, without one they are shown as “3×”. */
  unit?: string
  /** Only for a habit to quit: days from here on are clean unless they have an entry. */
  since?: string
  /** Text per day, the tooltip mentions that there is one. */
  notes?: Record<string, string>
  /** Says something else about a day than its count. */
  text?: (day: string) => string
  /** What the grid shows, if not the days with entries. */
  label?: string
  /** Calendar year; without it the grid ends today. */
  year?: number
  /** Length of the rolling view; short grids keep their natural size. */
  weeks?: number
  /** Which days can be selected. */
  interactive?: 'all' | 'entries'
}>()
const emit = defineEmits<{ select: [day: string] }>()
const selectable = (day: string) =>
  props.interactive === 'all' || (props.interactive === 'entries' && !!props.days[day])

// Fingers miss the 12px squares, so where days can be tapped a coarse pointer gets a larger grid that still scrolls sideways.
const touch = !!props.interactive && window.matchMedia('(pointer: coarse)').matches
const CELL = touch ? 24 : 12
const STEP = touch ? 28 : 15
const LEFT = 30
const TOP = 18
const opacity = [0, 0.3, 0.52, 0.76, 1]

const isPaused = (day: string) => pausedOn(props.breaks, day)
const isClean = (day: string) => cleanOn(props, day, today.value)
const status = (day: string) => {
  if (props.text) return props.text(day)
  const count = props.days[day]?.count
  if (count) return props.since ? t('relapse') : amountText(count, props.unit) + (props.unit ? '' : '×')
  return isPaused(day) ? t('paused') : isClean(day) ? t('clean') : t('nothing')
}

const shift = (day: string, n: number) => new Date(Date.parse(day) + n * 86_400_000).toISOString().slice(0, 10)
const monday = (day: string) => shift(day, -((new Date(day).getUTCDay() + 6) % 7))

const cells = computed(() => {
  const first = props.year ? `${props.year}-01-01` : shift(monday(today.value), -7 * ((props.weeks ?? 53) - 1))
  const last = props.year ? `${props.year}-12-31` : today.value
  const origin = Date.parse(monday(first))
  const out = []
  for (let day = first; day <= last; day = shift(day, 1)) {
    const index = (Date.parse(day) - origin) / 86_400_000
    out.push({
      day,
      x: LEFT + Math.floor(index / 7) * STEP,
      y: TOP + (index % 7) * STEP,
      level: isClean(day) ? 4 : (props.days[day]?.level ?? 0),
      relapse: !!props.since && !!props.days[day],
      future: day > today.value,
      paused: !props.days[day] && isPaused(day),
    })
  }
  return out
})
const width = computed(() => cells.value.at(-1)!.x + CELL + 1)
const height = TOP + 7 * STEP

const months = computed(() => {
  const labels: { x: number; text: string }[] = []
  let month = ''
  for (const c of cells.value) {
    if (c.day.slice(0, 7) === month) continue
    month = c.day.slice(0, 7)
    // drop a label that would touch the previous one
    if (labels.length && c.x - labels.at(-1)!.x < 2 * STEP) labels.pop()
    labels.push({ x: c.x, text: formatDay(c.day, { month: 'short' }) })
  }
  return labels.filter((l) => l.x < width.value - STEP)
})

const labelText = computed(() => {
  const filled = cells.value.filter((c) => c.level).length
  if (props.label) return `${props.label}: ${filled}`
  return props.since ? t('quitGridLabel', filled, cells.value.filter((c) => c.relapse).length) : t('gridLabel', filled)
})

const scroller = ref<HTMLElement>()
async function scrollToEnd() {
  await nextTick()
  if (scroller.value) scroller.value.scrollLeft = props.year ? 0 : scroller.value.scrollWidth
}
onMounted(scrollToEnd)
watch(() => props.year, scrollToEnd)

const relapseMark = (x: number, y: number) => {
  const inset = CELL * 0.0625
  const box = CELL * 0.875
  const arm = CELL * 0.2917
  const cross = CELL * 0.4167
  return `M${x + inset} ${y + inset}h${box}v${box}h${-box}zM${x + arm} ${y + arm}l${cross} ${cross}m0-${cross}l-${cross} ${cross}`
}

const hover = ref<{ x: number; y: number; day: string }>()
function onMove(event: PointerEvent) {
  const day = (event.target as Element).getAttribute('data-day')
  const box = (event.target as Element).getBoundingClientRect()
  hover.value = day && event.pointerType === 'mouse' ? { day, x: box.x + box.width / 2, y: box.y } : undefined
}
function onClick(event: MouseEvent) {
  const day = (event.target as Element).getAttribute('data-day')
  if (day && selectable(day)) emit('select', day)
}
</script>

<template>
  <div
    ref="scroller"
    class="[scrollbar-width:none] overflow-x-auto"
    :class="`habit-${color}`"
    @scroll="hover = undefined"
  >
    <svg
      :viewBox="`0 0 ${width} ${height}`"
      role="img"
      :aria-label="labelText"
      class="block"
      :class="!weeks && 'w-full'"
      :style="{ minWidth: `${width}px`, width: weeks ? `${width}px` : undefined }"
      @pointermove="onMove"
      @pointerleave="hover = undefined"
      @click="onClick"
    >
      <text v-for="m in months" :key="m.x" :x="m.x" y="10" class="fill-muted-foreground text-[10px]">{{ m.text }}</text>
      <text
        v-for="i in [0, 2, 4]"
        :key="i"
        x="0"
        :y="TOP + i * STEP + CELL / 2 + 4"
        class="fill-muted-foreground text-[10px]"
      >
        {{ weekdayName(i) }}
      </text>
      <g v-for="c in cells" :key="c.day">
        <rect
          :x="c.x"
          :y="c.y"
          :width="CELL"
          :height="CELL"
          rx="2.5"
          class="fill-foreground"
          :fill-opacity="c.future ? 0.03 : c.paused ? 0 : 0.08"
        />
        <rect
          v-if="c.paused"
          :x="c.x + 0.5"
          :y="c.y + 0.5"
          :width="CELL - 1"
          :height="CELL - 1"
          rx="2"
          fill="none"
          class="stroke-foreground/25"
        />
        <path
          v-if="c.relapse"
          :d="relapseMark(c.x, c.y)"
          fill="none"
          stroke-width="1.5"
          stroke-linejoin="round"
          class="stroke-foreground"
        />
        <rect
          v-if="!c.future"
          :data-day="c.day"
          :x="c.x"
          :y="c.y"
          :width="CELL"
          :height="CELL"
          rx="2.5"
          fill="var(--habit)"
          :fill-opacity="opacity[c.level]"
          class="transition-[fill-opacity] hover:stroke-foreground/60"
          :class="selectable(c.day) && 'cursor-pointer'"
        />
      </g>
    </svg>
    <Teleport to="body">
      <div
        v-if="hover"
        class="pointer-events-none fixed z-50 -translate-x-1/2 -translate-y-[calc(100%+6px)] rounded-md bg-foreground px-2 py-1 text-xs whitespace-nowrap text-background"
        :style="{ left: `clamp(9rem, ${hover.x}px, 100vw - 9rem)`, top: `${hover.y}px` }"
      >
        <b class="font-medium">{{ status(hover.day) }}</b>
        · {{ formatDay(hover.day, { weekday: 'short', day: 'numeric', month: 'short', year: 'numeric' }) }}
        <template v-if="notes?.[hover.day]"> · {{ t('note') }}</template>
      </div>
    </Teleport>
  </div>
</template>
