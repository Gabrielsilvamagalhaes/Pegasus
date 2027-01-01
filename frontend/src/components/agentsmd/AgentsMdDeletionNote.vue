<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAgentsMdFile } from '../../composables/agentsmd/useAgentsMdFile'
import { type AgentsMdService, agentsMdServiceKey } from '../../services/agentsmd/agentsMdService'
import type { HostId } from '../../types/hosts/host'

/** Says, in the question before a host is deleted, that its AGENTS.md goes with it. */
const props = defineProps<{ hostId: HostId }>()

const { t } = useI18n()
// Optional: a list mounted by itself works without it.
const service = inject(agentsMdServiceKey, null)
const hasFile = service ? hasFileIn(service) : null

function hasFileIn(files: AgentsMdService) {
  const { file, failure } = useAgentsMdFile(files, () => props.hostId)
  return computed(() => failure.value !== null || Boolean(file.value?.text))
}
</script>

<template>
  <span v-if="hasFile">{{ t('agentsmd.deleted') }}</span>
</template>
