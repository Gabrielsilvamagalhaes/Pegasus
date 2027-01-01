<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { AgentsMdService } from '../../services/agentsmd/agentsMdService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { HostId } from '../../types/hosts/host'
import AgentsMdWarning from './AgentsMdWarning.vue'

/** Says that an AGENTS.md cannot be read, which holds the agent up, and leads to the file. */
const props = defineProps<{ service: AgentsMdService; hostId: HostId; failure: CallFailure }>()
const emit = defineEmits<{ retry: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const showFailure = shallowRef<CallFailure | null>(null)
const text = computed(() => t('agentsmd.unread.text', { reason: textOf(props.failure) }))

async function onShowClick(): Promise<void> {
  showFailure.value = null
  try {
    await props.service.show(props.hostId)
  } catch (error) {
    showFailure.value = readCallFailure(error)
  }
}
</script>

<template>
  <AgentsMdWarning :title="t('agentsmd.unread.title')" :text="text">
    <button type="button" class="small" name="show-agents-md" @click="onShowClick">
      {{ t('agentsmd.unread.show') }}
    </button>
    <button type="button" class="small" name="reread-agents-md" @click="emit('retry')">
      {{ t('agentsmd.unread.retry') }}
    </button>
    <p v-if="showFailure" class="failure">{{ textOf(showFailure) }}</p>
  </AgentsMdWarning>
</template>
