<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from 'cn'

defineProps<{ user: { username: string; avatar?: string }; class?: HTMLAttributes['class'] }>()
</script>

<template>
  <!-- Decorative, the username is always next to it. -->
  <img
    v-if="user.avatar"
    :src="user.avatar"
    alt=""
    :class="cn('size-8 shrink-0 rounded-full object-cover', $props.class)"
  />
  <span
    v-else
    aria-hidden="true"
    :class="
      cn(
        'flex size-8 shrink-0 items-center justify-center rounded-full bg-muted text-xs font-medium text-muted-foreground uppercase',
        $props.class,
      )
    "
    >{{ user.username.slice(0, 2) }}</span
  >
</template>
