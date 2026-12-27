<script setup lang="ts">
import { computed } from 'vue'
import { useSharedTab } from '../../composables/share/useSharedTab'
import { injectRequired } from '../../services/injectRequired'
import { takeoverServiceKey } from '../../services/takeover/takeoverService'
import type { SessionTab } from '../../types/tabs/tab'
import TakeoverBanner from './TakeoverBanner.vue'

const props = defineProps<{ tab: SessionTab }>()

const isShared = useSharedTab(injectRequired(takeoverServiceKey), () => props.tab)
const isAgents = computed(() => props.tab.opener === 'agent' && !props.tab.endReason)
</script>

<template>
  <!-- Keyed: who controlled the last session of the tab says nothing about this one. -->
  <TakeoverBanner
    v-if="isAgents || isShared"
    :key="tab.sessionId"
    :session-id="tab.sessionId"
    :shared="isShared"
  />
</template>
