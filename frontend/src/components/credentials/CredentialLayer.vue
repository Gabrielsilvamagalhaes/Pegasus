<script setup lang="ts">
import { useCredentialQuestions } from '../../composables/credentials/useCredentialQuestions'
import { credentialServiceKey } from '../../services/credentials/credentialService'
import { injectRequired } from '../../services/injectRequired'
import { useCredentialStore } from '../../stores/credentials/useCredentialStore'
import { useHostStore } from '../../stores/hosts/useHostStore'
import CredentialPrompt from './CredentialPrompt.vue'

const store = useCredentialStore()
const hosts = useHostStore()
useCredentialQuestions(injectRequired(credentialServiceKey))
</script>

<template>
  <!-- Under the host editor, which a question must not close or type into. -->
  <div v-if="store.current" class="credential-layer" :inert="hosts.editing !== null">
    <CredentialPrompt :key="store.current.questionId" :question="store.current" />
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
