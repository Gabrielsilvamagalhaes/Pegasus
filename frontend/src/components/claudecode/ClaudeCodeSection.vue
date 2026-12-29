<script setup lang="ts">
import { inject } from 'vue'
import { claudeCodeServiceKey } from '../../services/claudecode/claudeCodeService'
import { terminalClipboardKey } from '../../services/terminal/terminalClipboard'
import ClaudeCodeSettings from './ClaudeCodeSettings.vue'

// Optional: a window built without the services has nothing to connect.
const service = inject(claudeCodeServiceKey, null)
const clipboard = inject(terminalClipboardKey, null)
</script>

<template>
  <ClaudeCodeSettings v-if="service && clipboard" :service="service" :clipboard="clipboard" />
</template>
