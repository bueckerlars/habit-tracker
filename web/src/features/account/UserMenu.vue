<script setup lang="ts">
import { LogOut, Moon, Settings } from '@lucide/vue'
import { RouterLink, useRoute } from 'vue-router'
import UserAvatar from '@/components/UserAvatar.vue'
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { logout } from '@/lib/changes'
import { t } from '@/lib/i18n'
import { setDark, theme } from '@/lib/theme'
import type { User } from '@/lib/types'

/** At the bottom of the sidebar, or as a `tab` of the bottom bar on phones. */
defineProps<{ user: User; tab?: boolean }>()
const route = useRoute()
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger
      :aria-label="`${user.username}: ${t('userMenu')}`"
      class="flex items-center text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
      :class="[
        tab
          ? 'min-w-0 flex-auto flex-col gap-1 px-1 py-2.5 text-[11px]'
          : 'w-full min-w-0 gap-2.5 rounded-lg px-2.5 py-2 text-left hover:bg-sidebar-accent data-[state=open]:bg-sidebar-accent',
        route.path.startsWith('/settings')
          ? tab
            ? 'font-medium'
            : 'bg-sidebar-accent'
          : tab && 'text-muted-foreground',
      ]"
    >
      <UserAvatar :user="user" :class="tab && 'size-5 text-[9px]'" />
      <span v-if="tab" class="max-w-full truncate">{{ t('account') }}</span>
      <span v-else class="min-w-0 flex-1 overflow-hidden">
        <span class="block truncate font-medium">{{ user.username }}</span>
        <span class="block truncate text-xs font-normal text-muted-foreground">{{ t('account') }}</span>
      </span>
    </DropdownMenuTrigger>
    <DropdownMenuContent
      side="top"
      :collision-padding="8"
      :align="tab ? 'end' : 'start'"
      :class="tab ? 'w-56' : 'w-(--reka-dropdown-menu-trigger-width)'"
    >
      <DropdownMenuItem as-child
        ><RouterLink to="/settings"><Settings /> {{ t('settings') }}</RouterLink></DropdownMenuItem
      >
      <!-- Stays open, so that the change can be seen and taken back. -->
      <DropdownMenuCheckboxItem
        :model-value="theme === 'dark'"
        class="group/theme pr-1.5"
        @update:model-value="setDark(!!$event)"
        @select.prevent
      >
        <template #indicator-icon><span /></template>
        <Moon /> {{ t('darkMode') }}
        <span
          aria-hidden="true"
          class="ml-auto flex h-4.5 w-8 items-center rounded-full bg-input p-px transition-colors group-data-[state=checked]/theme:bg-primary"
          ><span
            class="size-4 rounded-full bg-background transition-transform group-data-[state=checked]/theme:translate-x-3.5"
        /></span>
      </DropdownMenuCheckboxItem>
      <DropdownMenuSeparator />
      <DropdownMenuItem @select="logout"><LogOut /> {{ t('logout') }}</DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
