<script setup lang="ts">
import { inject } from 'vue'
import { chatServiceKey } from '../../services/chat/chatService'
import { chatAgentsServiceKey } from '../../services/chatagents/chatAgentsService'
import { chatOutcomeServiceKey } from '../../services/chatoutcome/chatOutcomeService'
import ChatOutcomeToast from './ChatOutcomeToast.vue'

/** What the agents finished, over the whole window, or nothing in one without the services. */
const outcomes = inject(chatOutcomeServiceKey, null)
const chat = inject(chatServiceKey, null)
const agents = inject(chatAgentsServiceKey, null)
</script>

<template>
  <ChatOutcomeToast v-if="outcomes && chat" :services="{ outcomes, chat, agents }" />
</template>
