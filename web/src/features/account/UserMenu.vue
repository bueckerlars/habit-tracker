<script setup lang="ts">
import { ChevronsUpDown, LogOut, Settings } from '@lucide/vue'
import { RouterLink } from 'vue-router'
import UserAvatar from '@/components/UserAvatar.vue'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { logout } from '@/lib/api'
import { t } from '@/lib/i18n'
import type { User } from '@/lib/types'

defineProps<{ user: User }>()
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger
      :aria-label="`${user.username}: ${t('userMenu')}`"
      class="flex w-full items-center gap-2.5 rounded-lg p-2 text-left text-sm outline-none hover:bg-sidebar-accent focus-visible:ring-2 focus-visible:ring-ring data-[state=open]:bg-sidebar-accent"
    >
      <UserAvatar :user="user" />
      <span class="min-w-0 flex-1 truncate font-medium">{{ user.username }}</span>
      <ChevronsUpDown class="size-4 shrink-0 text-muted-foreground" />
    </DropdownMenuTrigger>
    <DropdownMenuContent side="top" align="start" class="w-(--reka-dropdown-menu-trigger-width)">
      <DropdownMenuItem as-child
        ><RouterLink to="/settings"><Settings /> {{ t('settings') }}</RouterLink></DropdownMenuItem
      >
      <DropdownMenuSeparator />
      <DropdownMenuItem @select="logout"><LogOut /> {{ t('logout') }}</DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
