<script setup lang="ts">
import { inject } from 'vue'
import { chatAgentsServiceKey } from '../../services/chatagents/chatAgentsService'
import SeveralAgentsSetting from './SeveralAgentsSetting.vue'

// Optional: a window built without the service has no such setting.
const service = inject(chatAgentsServiceKey, null)
</script>

<template>
  <SeveralAgentsSetting v-if="service" :service="service" />
</template>
