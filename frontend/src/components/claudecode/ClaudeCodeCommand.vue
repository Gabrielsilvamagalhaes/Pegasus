<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'

const props = defineProps<{
  intro: string
  command: string
  clipboard: TerminalClipboard
  dismissible?: boolean
}>()
const emit = defineEmits<{ dismiss: [] }>()

const { t } = useI18n()
const copied = ref(false)

async function onCopyCommandClick(): Promise<void> {
  await props.clipboard.write(props.command)
  copied.value = true
}
</script>

<template>
  <p>{{ intro }}</p>
  <pre data-command>{{ command }}</pre>
  <button type="button" name="claude-code-copy" @click="onCopyCommandClick">
    {{ t(copied ? 'claudecode.copied' : 'claudecode.copy') }}
  </button>
  <button v-if="dismissible" type="button" name="claude-code-dismiss" @click="emit('dismiss')">
    {{ t('claudecode.dismiss') }}
  </button>
</template>

<style scoped>
p {
  margin: 0;
  overflow-wrap: anywhere;
}

pre {
  width: 100%;
  max-height: 160px;
  margin: 0;
  overflow: auto;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  user-select: text;
}
</style>
