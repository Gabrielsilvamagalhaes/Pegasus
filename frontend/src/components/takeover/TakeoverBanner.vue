<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSessionAgentName } from '../../composables/chatagents/useSessionAgentName'
import { useHandBack } from '../../composables/takeover/useHandBack'
import { useTerminalControl } from '../../composables/takeover/useTerminalControl'
import { useFailureText } from '../../composables/useFailureText'
import { injectRequired } from '../../services/injectRequired'
import { takeoverServiceKey } from '../../services/takeover/takeoverService'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import PegasusMark from '../icons/PegasusMark.vue'
import WindowIcon from '../icons/WindowIcon.vue'
import TerminalBanner from './TerminalBanner.vue'

const props = defineProps<{ sessionId: TerminalSessionId; shared: boolean }>()

const { t } = useI18n()
const textOf = useFailureText()
const service = injectRequired(takeoverServiceKey)
const control = useTerminalControl(service, props.sessionId, props.shared ? 'user' : 'agent')
const { handingBack, failure, handBack } = useHandBack(service, props.sessionId)

const isOpen = ref(false)
const agentName = useSessionAgentName(() => props.sessionId)
const title = computed(() =>
  t(`takeover.${holder.value}.title`, { agent: agentName.value || t('approval.agent') }),
)

const holder = computed(() => (control.value.agentGone ? 'gone' : control.value.controller))
const blocked = computed(() => (holder.value === 'user' ? control.value.blocked : ''))
const summary = computed(() => {
  if (blocked.value) return t(`takeover.waiting.${blocked.value}`)
  if (failure.value) return textOf(failure.value)
  return t(`takeover.${holder.value}.summary`)
})
const detail = computed(() =>
  t(blocked.value ? `takeover.blocked.${blocked.value}` : 'takeover.user.detail'),
)
</script>

<template>
  <!--
    It never takes the focus and has no shortcut: only a gesture on the button
    itself gives the terminal back, and never a key typed in the terminal.
  -->
  <TerminalBanner :holder="holder" :open="isOpen && holder === 'user'">
    <template #symbol>
      <PegasusMark v-if="holder === 'agent'" simple :size="17" />
      <WindowIcon v-else name="user" :size="17" />
    </template>
    <strong>{{ title }}</strong> {{ summary }}
    <template v-if="isOpen && holder === 'user'">{{ detail }}</template>
    <template v-if="holder === 'user'" #actions>
      <!-- What the agent gets with the terminal is more than fits in the line. -->
      <button
        type="button"
        class="link"
        name="takeover-details"
        :aria-expanded="isOpen"
        @mousedown.prevent
        @click="isOpen = !isOpen"
      >
        {{ t(isOpen ? 'takeover.showLess' : 'takeover.showMore') }}
      </button>
      <button
        type="button"
        name="hand-back"
        :title="detail"
        :disabled="handingBack || blocked !== ''"
        @click="handBack"
      >
        {{ t('takeover.handBack') }}
      </button>
    </template>
  </TerminalBanner>
</template>

<style scoped>
.link {
  color: var(--text-muted);
}
</style>
