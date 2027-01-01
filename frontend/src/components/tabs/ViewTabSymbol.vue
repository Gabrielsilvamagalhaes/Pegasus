<script setup lang="ts">
import type { ViewTab } from '../../types/tabs/viewTab'
import MysqlLogo from '../icons/MysqlLogo.vue'
import WindowIcon from '../icons/WindowIcon.vue'

/** The icon of a tab that shows something other than a session. */
defineProps<{ view: ViewTab }>()

const icons = {
  approvals: 'check',
  agentchanges: 'fileDifference',
  audit: 'log',
  monitoring: 'pulse',
} as const
</script>

<template>
  <MysqlLogo v-if="view.kind === 'database'" />
  <WindowIcon v-else :name="icons[view.kind]" :size="18" />
</template>
