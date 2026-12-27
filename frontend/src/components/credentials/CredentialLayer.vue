<script setup lang="ts">
import { useCredentialQuestions } from '../../composables/credentials/useCredentialQuestions'
import { useSecretKeyboardGuard } from '../../composables/secretentry/useSecretKeyboardGuard'
import { credentialServiceKey } from '../../services/credentials/credentialService'
import { injectRequired } from '../../services/injectRequired'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import { useSecretEntryStore } from '../../stores/credentials/useSecretEntryStore'
import { useHostStore } from '../../stores/hosts/useHostStore'
import SecretInterruption from '../secretentry/SecretInterruption.vue'
import CredentialPrompt from './CredentialPrompt.vue'

const store = useCredentialStore()
const entries = useSecretEntryStore()
const hosts = useHostStore()
useCredentialQuestions(injectRequired(credentialServiceKey))
// Here because this layer is always mounted. It covers every secret dialog.
useSecretKeyboardGuard()
</script>

<template>
  <!-- Under the host editor, which a question must not close or type into. -->
  <div v-if="store.current || entries.interrupted" class="credential-layer" :inert="hosts.editing !== null">
    <!-- First: the next question must not appear under the keys meant for the last. -->
    <SecretInterruption v-if="entries.interrupted" :name="entries.interrupted.name" />
    <CredentialPrompt v-else-if="store.current" :key="store.current.questionId" :question="store.current" />
  </div>
</template>

<style scoped>
/* Above the host layer (20) and under the host editor (30), see HostWorkspaceLayer. */
.credential-layer {
  position: absolute;
  z-index: 25;
  inset: 0;
  overflow: auto;
  background: var(--surface);
}
</style>
