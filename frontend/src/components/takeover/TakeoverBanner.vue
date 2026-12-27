<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHandBack } from '../../composables/takeover/useHandBack'
import { useTerminalControl } from '../../composables/takeover/useTerminalControl'
import { useFailureText } from '../../composables/useFailureText'
import { injectRequired } from '../../services/injectRequired'
import { takeoverServiceKey } from '../../services/takeover/takeoverService'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import StopSharingButton from '../share/StopSharingButton.vue'

const props = defineProps<{ sessionId: TerminalSessionId; shared: boolean }>()

const { t } = useI18n()
const textOf = useFailureText()
const service = injectRequired(takeoverServiceKey)
const control = useTerminalControl(service, props.sessionId, props.shared ? 'user' : 'agent')
const { handingBack, failure, handBack } = useHandBack(service, props.sessionId)

const holder = computed(() => (control.value.agentGone ? 'gone' : control.value.controller))
const blocked = computed(() => (holder.value === 'user' ? control.value.blocked : ''))
const detail = computed(() => {
  if (blocked.value) return t(`takeover.blocked.${blocked.value}`)
  if (failure.value) return textOf(failure.value)
  const isShared = props.shared && holder.value !== 'gone'
  return t(isShared ? `share.banner.${holder.value}` : `takeover.${holder.value}.detail`)
})
</script>

<template>
  <!--
    It never takes the focus and has no shortcut: only a gesture on the button
    itself gives the terminal back, and never a key typed in the terminal.
  -->
  <section class="takeover" :data-holder="holder">
    <p role="status">
      <strong>{{ t(`takeover.${holder}.title`) }}</strong> {{ detail }}
    </p>
    <button
      v-if="holder === 'user'"
      type="button"
      name="hand-back"
      :disabled="handingBack || blocked !== ''"
      @click="handBack"
    >
      {{ t(shared ? 'share.banner.handOver' : 'takeover.handBack') }}
    </button>
    <StopSharingButton v-if="shared" :session-id="sessionId" />
  </section>
</template>

<style scoped>
/*
 * One height for every state: another one would resize the remote terminal under
 * the first key of the user.
 */
.takeover {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  display: flex;
  gap: 12px;
  align-items: center;
  height: 64px;
  padding: 6px 10px;
  overflow-y: auto;
  border-bottom: 1px solid var(--border);
  background: var(--surface-raised);
}

.takeover[data-holder='user'] {
  border-bottom-color: var(--accent);
}

/* The terminal makes room, so the banner covers none of its lines. */
:global(.terminal:has(> .overlays > .takeover)) {
  padding-top: 64px;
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
  border: 1px solid var(--accent);
  border-radius: 6px;
  background: transparent;
}

button:disabled {
  opacity: 0.6;
}
</style>
