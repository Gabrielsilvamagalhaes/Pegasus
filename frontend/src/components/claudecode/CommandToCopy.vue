<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import WindowIcon from '../icons/WindowIcon.vue'

/** A command to run elsewhere, with a clipboard beside it. `copyLabel` names that. */
const props = defineProps<{ command: string; clipboard: TerminalClipboard; copyLabel?: string }>()

const { t } = useI18n()
const copied = ref(false)
const label = computed(() =>
  copied.value ? t('claudecode.copied') : (props.copyLabel ?? t('claudecode.copy')),
)

async function onCopyCommandClick(): Promise<void> {
  await props.clipboard.write(props.command)
  copied.value = true
}
</script>

<template>
  <div class="command">
    <pre data-command>{{ command }}</pre>
    <button
      type="button"
      class="icon"
      name="claude-code-copy"
      :aria-label="label"
      :title="label"
      @click="onCopyCommandClick"
    >
      <WindowIcon :name="copied ? 'done' : 'copy'" />
    </button>
    <span class="said" role="status">{{ copied ? label : '' }}</span>
  </div>
</template>

<style scoped>
.command {
  position: relative;
  display: flex;
  gap: 4px;
  align-items: flex-start;
  width: 100%;
  padding: 4px 4px 4px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
}

pre {
  flex: 1;
  align-self: center;
  min-width: 0;
  max-height: 160px;
  margin: 0;
  overflow: auto;
  font: 400 12px / 1.5 var(--font-terminal);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  user-select: text;
}

/* For a screen reader alone: the icon shows it to everybody else. */
.said {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}
</style>
