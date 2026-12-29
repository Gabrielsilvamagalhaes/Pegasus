<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import WindowIcon from '../icons/WindowIcon.vue'
import DockerNote from './DockerNote.vue'

/** Why Docker cannot be shown, and the command that helps where there is one. */
const props = defineProps<{ failure: CallFailure; user: string; clipboard: TerminalClipboard }>()
const emit = defineEmits<{ retry: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const known = ['not_found', 'no_permission', 'not_running'] as const
const kind = computed(() => known.find((name) => props.failure.code === `docker.${name}`))
const command = computed(() => {
  if (kind.value === 'no_permission') return `sudo usermod -aG docker ${props.user}`
  return kind.value === 'not_running' ? 'sudo systemctl start docker' : ''
})
const title = computed(() =>
  t(`docker.trouble.${kind.value ?? 'other'}.title`, { user: props.user }),
)
const text = computed(() =>
  kind.value ? t(`docker.trouble.${kind.value}.text`, { user: props.user }) : textOf(props.failure),
)
</script>

<template>
  <DockerNote :title="title">
    {{ text }}
    <template #way>
      <div v-if="command" class="command">
        <code>{{ command }}</code>
        <button
          type="button"
          class="icon"
          name="copy-docker-command"
          :aria-label="t('docker.trouble.copy')"
          :title="t('docker.trouble.copy')"
          @click="clipboard.write(command)"
        >
          <WindowIcon name="copy" />
        </button>
      </div>
      <button type="button" name="retry-docker" @click="emit('retry')">
        {{ t('docker.trouble.retry') }}
      </button>
    </template>
  </DockerNote>
</template>

<style scoped>
.command {
  display: flex;
  gap: 6px;
  align-items: center;
  width: 100%;
  padding: 4px 4px 4px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface-raised);
}

code {
  flex: 1;
  min-width: 0;
  font: 400 12px / 1.5 var(--font-terminal);
  overflow-wrap: anywhere;
}
</style>
