<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import CommandToCopy from './CommandToCopy.vue'

defineProps<{
  intro: string
  command: string
  clipboard: TerminalClipboard
  dismissible?: boolean
}>()
const emit = defineEmits<{ dismiss: [] }>()

const { t } = useI18n()
</script>

<template>
  <p>{{ intro }}</p>
  <CommandToCopy :command="command" :clipboard="clipboard" />
  <button v-if="dismissible" type="button" name="claude-code-dismiss" @click="emit('dismiss')">
    {{ t('claudecode.dismiss') }}
  </button>
</template>
