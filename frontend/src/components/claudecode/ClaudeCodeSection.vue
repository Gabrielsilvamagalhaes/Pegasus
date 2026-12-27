<script setup lang="ts">
import { inject } from 'vue'
import { claudeCodeServiceKey } from '../../services/claudecode/claudeCodeService'
import { terminalClipboardKey } from '../../services/terminal/terminalClipboard'
import ClaudeCodePanel from './ClaudeCodePanel.vue'

// Optional: a window built without the services shows no button and still works.
const service = inject(claudeCodeServiceKey, null)
const clipboard = inject(terminalClipboardKey, null)
</script>

<template>
  <ClaudeCodePanel v-if="service && clipboard" :service="service" :clipboard="clipboard" />
</template>
