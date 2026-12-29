<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import WindowIcon from '../icons/WindowIcon.vue'
import DockerNote from './DockerNote.vue'

/**
 * Why Docker cannot be shown, and what helps where something does: a command, or `offered`,
 * another user that Docker can run as. `refusal` is why that choice was not kept.
 */
const props = defineProps<{
  failure: CallFailure
  user: string
  offered: string
  refusal: CallFailure | null
  clipboard: TerminalClipboard
}>()
const emit = defineEmits<{ retry: []; use: [user: string] }>()

const { t } = useI18n()
const textOf = useFailureText()
const known = ['not_found', 'no_permission', 'not_running', 'user_refused'] as const
const kind = computed(() => {
  const found = known.find((name) => props.failure.code === `docker.${name}`)
  return found === 'no_permission' && props.offered ? 'other_user' : found
})
/** Who Docker can run as, or could until now. */
const other = computed(() => props.offered || (props.failure.params.message ?? ''))
const command = computed(() => {
  if (kind.value === 'no_permission') return `sudo usermod -aG docker ${props.user}`
  return kind.value === 'not_running' ? 'sudo systemctl start docker' : ''
})
const title = computed(() =>
  t(`docker.trouble.${kind.value ?? 'other'}.title`, { user: props.user, other: other.value }),
)
const text = computed(() =>
  kind.value
    ? t(`docker.trouble.${kind.value}.text`, { user: props.user, other: other.value })
    : textOf(props.failure),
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
      <div class="choices">
        <button
          v-if="kind === 'other_user'"
          type="button"
          class="primary"
          name="use-docker-user"
          @click="emit('use', other)"
        >
          {{ t('docker.user.use', { user: other }) }}
        </button>
        <button type="button" name="retry-docker" @click="emit('retry')">
          {{ t('docker.trouble.retry') }}
        </button>
        <button
          v-if="kind === 'user_refused'"
          type="button"
          name="stop-docker-user"
          @click="emit('use', '')"
        >
          {{ t('docker.user.stop', { user: other }) }}
        </button>
      </div>
      <p v-if="kind === 'other_user'">{{ t('docker.user.effect', { user: other }) }}</p>
      <p v-if="refusal" role="alert">{{ textOf(refusal) }}</p>
    </template>
  </DockerNote>
</template>

<style scoped>
.choices {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

p {
  color: var(--text-muted);
}

[role="alert"] {
  color: var(--danger);
}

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
