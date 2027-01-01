<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { usePaneAttention } from '../../composables/lasttabs/usePaneAttention'
import { useWaitingState } from '../../composables/lasttabs/useWaitingState'
import { useWaitingTabConnection } from '../../composables/lasttabs/useWaitingTabConnection'
import { credentialServiceKey } from '../../services/credentials/credentialService'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import { useWaitingTabStore } from '../../stores/lasttabs/useWaitingTabStore'
import type { SessionTab } from '../../types/tabs/tab'
import CredentialPrompt from '../credentials/CredentialPrompt.vue'
import WaitingMessage from './WaitingMessage.vue'
import WaitingTypedLogin from './WaitingTypedLogin.vue'

/** In place of the terminal of a tab of the last time, until it is connected. */
const props = defineProps<{ tab: SessionTab; focused: boolean }>()

const credentials = useCredentialStore()
const waiting = useWaitingTabStore()
const stateOf = useWaitingState()
const connect = useWaitingTabConnection(
  injectRequired(terminalServiceKey),
  injectRequired(credentialServiceKey),
)
const state = computed(() => stateOf(props.tab.tabId))
const question = computed(() => credentials.questionOfTab(props.tab.tabId))

const pane = useTemplateRef<HTMLElement>('pane')
const { isAttended, isStillAwaited } = usePaneAttention(pane, () => props.focused, state)
</script>

<template>
  <div ref="pane" class="waiting-pane" data-part-of-connecting>
    <!-- A question takes the keyboard of the window. Until the user is here it gets none,
         so that the terminal beside it and the rest of the window go on. -->
    <div v-if="state === 'password'" class="login" :inert="!isAttended">
      <CredentialPrompt
        v-if="question"
        :key="question.questionId"
        :question="question"
        :takes-focus="isStillAwaited"
      />
      <WaitingTypedLogin v-else :tab="tab" />
    </div>
    <WaitingMessage
      v-else
      :tab="tab"
      :state="state"
      @connect="connect(tab.tabId)"
      @cancel="waiting.halt(tab.tabId)"
    />
  </div>
</template>

<style scoped>
/* `margin: auto` in it keeps the top in reach when the pane is low. */
.waiting-pane {
  display: flex;
  height: 100%;
  padding: 16px;
  overflow: auto;
  background: var(--surface);
}

.login {
  width: min(360px, 100%);
  margin: auto;
}

/* SecretPrompt is laid out for the whole workspace. */
.login > :deep(form) {
  width: auto;
  padding-top: 0;
}

.login :deep(h1) {
  font-size: 15px;
}
</style>
