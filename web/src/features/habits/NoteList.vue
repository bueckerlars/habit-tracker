<script setup lang="ts">
import { computed, ref } from 'vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { today } from '@/lib/clock'
import { relativeDay, t } from '@/lib/i18n'

const props = defineProps<{ notes: Record<string, string> }>()
defineEmits<{ select: [day: string] }>()

const SHORT = 10
const all = ref(false)
const days = computed(() => Object.keys(props.notes).sort().reverse())
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle
        ><h2>{{ t('notes') }}</h2></CardTitle
      >
    </CardHeader>
    <CardContent class="grid grid-cols-[minmax(0,1fr)] gap-2">
      <ul class="grid grid-cols-[minmax(0,1fr)]">
        <li v-for="d in all ? days : days.slice(0, SHORT)" :key="d">
          <button
            type="button"
            class="-mx-2 block w-[calc(100%+1rem)] rounded-lg p-2 text-left text-sm outline-none hover:bg-muted/50 focus-visible:ring-2 focus-visible:ring-ring"
            @click="$emit('select', d)"
          >
            <span class="block text-xs text-muted-foreground">{{ relativeDay(d, today) }}</span>
            <span class="line-clamp-2 wrap-break-word whitespace-pre-line">{{ notes[d] }}</span>
          </button>
        </li>
      </ul>
      <Button v-if="!all && days.length > SHORT" variant="outline" class="justify-self-start" @click="all = true">{{
        t('allNotes', days.length)
      }}</Button>
    </CardContent>
  </Card>
</template>
