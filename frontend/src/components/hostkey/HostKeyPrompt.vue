<script setup lang="ts">
import { onUnmounted } from 'vue'
import { hostKeyServiceKey } from '../../services/hostkey/hostKeyService'
import { injectRequired } from '../../services/injectRequired'
import { useHostKeyStore } from '../../stores/hostkey/useHostKeyStore'
import HostKeyDialog from './HostKeyDialog.vue'

const service = injectRequired(hostKeyServiceKey)
const store = useHostKeyStore()

onUnmounted(store.follow(service))
</script>

<template>
  <HostKeyDialog
    v-if="store.question"
    :key="store.question.id"
    :question="store.question"
    :answering="store.answering"
    :failure="store.failure"
    @answer="(trusted) => store.answer(service, trusted)"
  />
</template>
