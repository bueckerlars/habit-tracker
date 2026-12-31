<script setup lang="ts">
import { Crown, LogOut, MoreVertical, Pencil, Plus, RefreshCw, Trash2, UserMinus, UserPlus } from '@lucide/vue'
import { TabsContent, TabsList, TabsRoot, TabsTrigger } from 'reka-ui'
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import BackButton from '@/components/BackButton.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import CopyField from '@/components/CopyField.vue'
import EmptyState from '@/components/EmptyState.vue'
import NameDialog from '@/components/NameDialog.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import UserAvatar from '@/components/UserAvatar.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import HabitDialog from '@/features/habits/HabitDialog.vue'
import HabitMenu from '@/features/habits/HabitMenu.vue'
import { scheduleText } from '@/features/habits/format'
import { api, ApiError } from '@/lib/api'
import { useBusy, useLoad } from '@/lib/busy'
import { outdated } from '@/lib/changes'
import { today } from '@/lib/clock'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { GroupDetail, Habit } from '@/lib/types'
import ChallengeSection from './ChallengeSection.vue'
import JoinHabitDialog from './JoinHabitDialog.vue'
import MemberRow from './MemberRow.vue'

const path = `/groups/${useRoute().params.id}`
const router = useRouter()
const group = ref<GroupDetail>()
const missing = ref(false)
const isOwner = computed(() => group.value?.owner_id === session.user?.id)
const link = computed(() => `${location.origin}/join/${group.value?.join_token}`)
const inviting = ref(false)
const renaming = ref(false)
const creating = ref(false)

// One confirmation dialog for all destructive actions on this page.
const confirming = ref(false)
const question = ref({ title: '', text: '', run: async () => {} })
function ask(title: string, text: string, run: () => Promise<void>) {
  question.value = { title, text, run }
  confirming.value = true
}

const [failed, load] = useLoad(async () => {
  try {
    group.value = await api<GroupDetail>('GET', path)
    missing.value = false
  } catch (error) {
    if (!(error instanceof ApiError) || !['not_found', 'forbidden'].includes(error.message)) throw error
    group.value = undefined
    missing.value = true
  }
})
watch([today, outdated], load, { immediate: true })
watch(group, () => {
  if (group.value) document.title = `${group.value.name} · Habit Tracker`
})

async function change(method: string, action: string, body?: unknown) {
  await api(method, path + action, body)
  await load()
}
async function exit(method: string, action: string) {
  await api(method, path + action)
  await router.replace('/groups')
}
const [busy, rename] = useBusy(async (name: string) => {
  await change('PUT', '', { name })
  renaming.value = false
})
async function join({ id, unit }: Habit, target: number, previous?: string) {
  await api('POST', `/habits/${id}/membership${previous ? `/${previous}` : ''}`, { target, unit })
  await load()
}
</script>

<template>
  <template v-if="!group">
    <BackButton to="/groups" />
    <EmptyState v-if="missing" :title="t('groupMissing')" :text="t('groupMissingText')" />
    <PageSkeleton v-else :failed="failed" @retry="load" />
  </template>
  <template v-else>
    <PageHeader :title="group.name" :subtitle="t('memberCount', group.members.length)" back="/groups">
      <Button v-if="isOwner" variant="outline" size="lg" @click="inviting = true"
        ><UserPlus /> {{ t('invitePeople') }}</Button
      >
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button variant="ghost" size="icon-lg" :aria-label="t('more')"><MoreVertical /></Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-48">
          <template v-if="isOwner">
            <DropdownMenuItem @select="renaming = true"><Pencil /> {{ t('rename') }}</DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              variant="destructive"
              @select="ask(t('deleteGroup'), t('deleteGroupText'), () => exit('DELETE', ''))"
              ><Trash2 /> {{ t('deleteGroup') }}</DropdownMenuItem
            >
          </template>
          <DropdownMenuItem
            v-else
            @select="ask(t('leaveGroup'), t('leaveGroupText'), () => exit('DELETE', `/members/${session.user!.id}`))"
            ><LogOut /> {{ t('leaveGroup') }}</DropdownMenuItem
          >
        </DropdownMenuContent>
      </DropdownMenu>
    </PageHeader>

    <TabsRoot default-value="habits">
      <TabsList class="mb-6 flex gap-6 border-b">
        <TabsTrigger
          v-for="tab in ['habits', 'members'] as const"
          :key="tab"
          :value="tab"
          class="-mb-px border-b-2 border-transparent py-2.5 text-sm font-medium text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring data-[state=active]:border-foreground data-[state=active]:text-foreground"
          >{{ t(tab) }}</TabsTrigger
        >
      </TabsList>
      <TabsContent value="habits" class="grid grid-cols-[minmax(0,1fr)] gap-8 outline-none">
        <ChallengeSection :group="group" :is-owner="isOwner" :join="join" @changed="load" />
        <section class="grid grid-cols-[minmax(0,1fr)] gap-4">
          <div class="flex items-start justify-between gap-3">
            <div>
              <h2 class="text-lg font-semibold">{{ t('groupHabits') }}</h2>
              <p class="text-sm text-muted-foreground">{{ t('groupHabitsText') }}</p>
            </div>
            <Button v-if="isOwner" variant="outline" @click="creating = true"><Plus /> {{ t('newHabit') }}</Button>
          </div>
          <p
            v-if="!group.habits.length"
            class="rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground"
          >
            {{ t('noGroupHabits') }}
          </p>
          <Card v-for="h in group.habits" :key="h.id" :class="h.archived && 'opacity-70'">
            <CardContent class="grid grid-cols-[minmax(0,1fr)] gap-4">
              <div class="flex items-center gap-3">
                <span
                  class="flex size-11 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-muted text-xl"
                  >{{ h.emoji }}</span
                >
                <div class="min-w-0 flex-1">
                  <h3 class="truncate text-base font-medium">{{ h.name }}</h3>
                  <p class="text-xs text-muted-foreground">{{ scheduleText(h.rule) }}</p>
                </div>
                <Badge v-if="h.archived" variant="secondary">{{ t('archive') }}</Badge>
                <JoinHabitDialog
                  v-else-if="!h.joined"
                  :name="h.name"
                  :habit="h"
                  :join="(target, previous) => join(h, target, previous)"
                />
                <HabitMenu :habit="h" @changed="load" @removed="load" />
              </div>
              <p v-if="h.description" class="whitespace-pre-line">{{ h.description }}</p>
              <MemberRow v-for="p in h.participants" :key="p.user.id" :entry="p" :group-id="group.id" @changed="load" />
            </CardContent>
          </Card>
        </section>

        <section class="grid grid-cols-[minmax(0,1fr)] gap-4">
          <div>
            <h2 class="text-lg font-semibold">{{ t('sharedHabits') }}</h2>
            <p class="text-sm text-muted-foreground">{{ t('sharedHabitsText') }}</p>
          </div>
          <p
            v-if="!group.shared.length"
            class="rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground"
          >
            {{ t('noShared') }}
          </p>
          <Card v-for="s in group.shared" :key="s.habit.id">
            <CardContent class="grid grid-cols-[minmax(0,1fr)] gap-4">
              <div class="flex items-center gap-3">
                <span
                  class="flex size-11 shrink-0 items-center justify-center overflow-hidden rounded-xl bg-muted text-xl"
                  >{{ s.habit.emoji }}</span
                >
                <div class="min-w-0">
                  <h3 class="truncate text-base font-medium">{{ s.habit.name }}</h3>
                  <p class="text-xs text-muted-foreground">{{ scheduleText(s.habit.rule) }}</p>
                </div>
              </div>
              <MemberRow :entry="s" :group-id="group.id" @changed="load" />
            </CardContent>
          </Card>
        </section>
      </TabsContent>
      <TabsContent value="members" class="outline-none">
        <Card>
          <CardContent class="grid gap-2">
            <div v-for="m in group.members" :key="m.id" class="flex min-h-9 items-center gap-2">
              <UserAvatar :user="m" />
              <div class="min-w-0 flex-1">
                <p class="truncate">
                  {{ m.username }}
                  <span v-if="m.id === session.user?.id" class="text-muted-foreground">({{ t('you') }})</span>
                </p>
                <p v-if="m.description" class="text-xs wrap-anywhere text-muted-foreground">{{ m.description }}</p>
              </div>
              <Badge v-if="m.id === group.owner_id" variant="secondary">{{ t('owner') }}</Badge>
              <DropdownMenu v-else-if="isOwner">
                <DropdownMenuTrigger as-child>
                  <Button variant="ghost" size="icon" class="-mr-2" :aria-label="`${m.username}: ${t('more')}`"
                    ><MoreVertical
                  /></Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" class="w-52">
                  <DropdownMenuItem
                    @select="ask(t('makeOwner'), t('makeOwnerText'), () => change('PUT', '/owner', { user_id: m.id }))"
                    ><Crown /> {{ t('makeOwner') }}</DropdownMenuItem
                  >
                  <DropdownMenuSeparator />
                  <DropdownMenuItem
                    variant="destructive"
                    @select="ask(t('removeMember'), m.username, () => change('DELETE', `/members/${m.id}`))"
                    ><UserMinus /> {{ t('removeMember') }}</DropdownMenuItem
                  >
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </CardContent>
        </Card>
      </TabsContent>
    </TabsRoot>

    <Dialog v-model:open="inviting">
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{{ t('invitePeople') }}</DialogTitle>
          <DialogDescription>{{ t('joinLinkText') }}</DialogDescription>
        </DialogHeader>
        <CopyField :value="link" />
        <Button
          variant="ghost"
          class="-ml-2.5 justify-self-start"
          @click="ask(t('newLinkTitle'), t('newLinkText'), () => change('POST', '/token'))"
          ><RefreshCw /> {{ t('newLink') }}</Button
        >
      </DialogContent>
    </Dialog>
    <NameDialog
      v-model:open="renaming"
      :title="t('rename')"
      :name="group.name"
      :action="t('save')"
      :busy="busy"
      @save="rename"
    />
    <HabitDialog v-model:open="creating" :group-id="group.id" @saved="load" />
    <ConfirmDialog
      v-model:open="confirming"
      :title="question.title"
      :text="question.text"
      :action="question.title.replace('?', '')"
      @confirm="question.run()"
    />
  </template>
</template>
