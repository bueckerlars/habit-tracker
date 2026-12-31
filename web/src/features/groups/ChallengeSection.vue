<script setup lang="ts">
import { Plus } from '@lucide/vue'
import { computed, ref } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Button } from '@/components/ui/button'
import { api, ApiError } from '@/lib/api'
import { today } from '@/lib/clock'
import { t } from '@/lib/i18n'
import type { Challenge, GroupDetail } from '@/lib/types'
import ChallengeCard from './ChallengeCard.vue'
import ChallengeDialog from './ChallengeDialog.vue'

const props = defineProps<{
  group: GroupDetail
  isOwner: boolean
  join: (habitId: string, target: number, previous?: string) => Promise<void>
  /** A prop, because an emit is lost once the section is gone. Works with @changed. */
  onChanged: () => unknown
}>()

const habits = computed(() => props.group.habits.filter((h) => !h.archived))
const items = computed(() =>
  props.group.challenges.flatMap((challenge) => {
    const habit = props.group.habits.find((h) => h.id === challenge.habit_id)
    return habit ? [{ challenge, habit }] : []
  }),
)
const open = computed(() => items.value.filter((i) => i.challenge.until >= today.value))
const ended = computed(() => items.value.filter((i) => i.challenge.until < today.value))

const chosen = ref<Challenge>()
const editing = ref(false)
const deleting = ref(false)
function edit(challenge?: Challenge) {
  chosen.value = challenge
  editing.value = true
}
function askRemove(challenge: Challenge) {
  chosen.value = challenge
  deleting.value = true
}
async function remove() {
  try {
    await api('DELETE', `/groups/${props.group.id}/challenges/${chosen.value!.id}`)
  } catch (error) {
    // Deleted on another device in the meantime.
    if (!(error instanceof ApiError) || error.message !== 'not_found') throw error
  }
  props.onChanged()
}
</script>

<template>
  <section v-if="items.length || (isOwner && habits.length)" class="grid grid-cols-[minmax(0,1fr)] gap-4">
    <div class="flex items-start justify-between gap-3">
      <div>
        <h2 class="text-lg font-semibold">{{ t('challenges') }}</h2>
        <p class="text-sm text-muted-foreground">{{ t('challengesText') }}</p>
      </div>
      <Button v-if="isOwner && habits.length" variant="outline" @click="edit()"
        ><Plus /> {{ t('newChallenge') }}</Button
      >
    </div>
    <ChallengeCard
      v-for="i in open"
      :key="i.challenge.id"
      v-bind="i"
      :can-edit="isOwner"
      :join="(target, previous) => join(i.habit.id, target, previous)"
      @edit="edit(i.challenge)"
      @remove="askRemove(i.challenge)"
    />
    <details v-if="ended.length">
      <summary
        class="w-fit cursor-pointer rounded-lg py-2.5 text-sm font-medium text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
      >
        {{ t('endedChallenges', ended.length) }}
      </summary>
      <div class="mt-2 grid grid-cols-[minmax(0,1fr)] gap-4">
        <ChallengeCard
          v-for="i in ended"
          :key="i.challenge.id"
          v-bind="i"
          :can-edit="isOwner"
          :join="(target, previous) => join(i.habit.id, target, previous)"
          @remove="askRemove(i.challenge)"
        />
      </div>
    </details>
    <ChallengeDialog
      v-model:open="editing"
      :group-id="group.id"
      :habits="habits"
      :challenge="chosen"
      @changed="onChanged"
    />
    <ConfirmDialog
      v-model:open="deleting"
      :title="t('deleteChallenge')"
      :text="t('deleteChallengeText')"
      :action="t('delete')"
      @confirm="remove"
    />
  </section>
</template>
