<script setup lang="ts">
import { computed, ref, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSudoKeyboard } from '../../composables/sudo/useSudoKeyboard'
import { useSudoPrompt } from '../../composables/sudo/useSudoPrompt'
import type { SudoService } from '../../services/sudo/sudoService'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { isSudoItself, type SudoPromptState } from '../../types/sudo/sudoPrompt'
import type { SessionTab } from '../../types/tabs/tab'

const props = defineProps<{ tab: SessionTab; service: SudoService; shown: boolean }>()

const { t } = useI18n()
const hosts = useHostStore()
const place = useTemplateRef<HTMLElement>('place')
const state = useSudoPrompt(props.service, props.tab.sessionId)
useSudoKeyboard(place, state, () => props.shown)

function titleOf(asked: SudoPromptState): string {
  if (asked === 'ticket_left') return 'sudo.prompt.ticketTitle'
  if (asked === 'misdirected') return 'sudo.prompt.misdirectedTitle'
  return isSudoItself(asked) ? 'sudo.prompt.title' : 'sudo.prompt.doubt'
}

const isTrusted = computed(() => isSudoItself(state.value))
const title = computed(() => t(titleOf(state.value)))
// Only news that ask for nothing can be put away.
const canDismiss = computed(() => ['ticket_left', 'misdirected'].includes(state.value))
const isDismissed = ref(false)
watch(state, () => {
  isDismissed.value = false
})
const host = computed(() => hosts.hosts.find(({ id }) => id === props.tab.hostId) ?? null)
</script>

<template>
  <!-- The password is typed in the terminal: a field here would be one more place for it. -->
  <section
    v-if="state && !isDismissed"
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
    <button
      v-if="canDismiss"
      type="button"
      name="dismiss-sudo-ticket"
      @click="isDismissed = true"
    >
      {{ t('sudo.prompt.dismiss') }}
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
  border-top: 2px solid var(--you);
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
  color: var(--text-muted);
  font-size: 13px;
  margin: auto 0;
}

strong {
  color: var(--text);
}

/* Beside other terminals: what sudo wants goes before the button. */
@container terminal-layers (max-width: 420px) {
  .sudo-prompt {
    flex-wrap: wrap;
  }

  p {
    flex-basis: 100%;
  }
}
</style>
