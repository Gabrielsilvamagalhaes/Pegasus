<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSudoKeyboard } from '../../composables/sudo/useSudoKeyboard'
import { useSudoPrompt } from '../../composables/sudo/useSudoPrompt'
import type { SudoService } from '../../services/sudo/sudoService'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { isSudoItself } from '../../types/sudo/sudoPrompt'
import type { SessionTab } from '../../types/tabs/tab'

const props = defineProps<{ tab: SessionTab; service: SudoService; shown: boolean }>()

const { t } = useI18n()
const hosts = useHostStore()
const place = useTemplateRef<HTMLElement>('place')
const state = useSudoPrompt(props.service, props.tab.sessionId)
useSudoKeyboard(place, state, () => props.shown)

const isTrusted = computed(() => isSudoItself(state.value))
const title = computed(() => t(isTrusted.value ? 'sudo.prompt.title' : 'sudo.prompt.doubt'))
const host = computed(() => hosts.hosts.find(({ id }) => id === props.tab.hostId) ?? null)
</script>

<template>
  <!-- The password is typed in the terminal: a field here would be one more place for it. -->
  <section
    v-if="state"
    ref="place"
    class="sudo-prompt"
    :data-trusted="isTrusted"
    :aria-label="title"
  >
    <p role="alert">
      <strong>{{ title }}</strong> {{ t(`sudo.prompt.${state}`) }}
    </p>
    <button
      v-if="host && isTrusted"
      type="button"
      name="edit-sudo-password"
      @click="hosts.openEditor(host)"
    >
      {{ t(state === 'missing' ? 'sudo.prompt.save' : 'sudo.prompt.correct') }}
    </button>
  </section>
</template>

<style scoped>
.sudo-prompt {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  display: flex;
  gap: 12px;
  align-items: center;
  height: 72px;
  padding: 6px 10px;
  overflow-y: auto;
  border-top: 2px solid var(--accent);
  background: var(--surface-raised);
}

.sudo-prompt[data-trusted='false'] {
  border-top-color: var(--danger);
}

/* The terminal makes room: the prompt of sudo is often its last line. */
:global(.terminal:has(> .overlays > .sudo-prompt)) {
  padding-bottom: 72px;
}

p {
  flex: 1;
  margin: auto 0;
  color: var(--text-muted);
  font-size: 13px;
}

strong {
  color: var(--text);
}

button {
  flex: none;
  padding: 7px 14px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}
</style>
