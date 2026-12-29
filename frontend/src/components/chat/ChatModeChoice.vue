<script setup lang="ts">
import { computed, shallowRef, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { type AgentMode, useHostAgentMode } from '../../composables/policy/useHostAgentMode'
import { useFailureText } from '../../composables/useFailureText'
import type { PolicyService } from '../../services/policy/policyService'
import type { HostId } from '../../types/hosts/host'
import AutoModeDialog from '../policy/AutoModeDialog.vue'
import ChatChipMenu from './ChatChipMenu.vue'
import ChatModeOption from './ChatModeOption.vue'

/** Whether the agent waits for approvals on the host of the chosen tab, and a menu to change it. */
const props = defineProps<{ service: PolicyService; hostId: HostId; hostName: string }>()

const { t } = useI18n()
const textOf = useFailureText()
const { mode, canBeAutomatic, isSaving, failure, change } = useHostAgentMode(
  props.service,
  toRef(props, 'hostId'),
)
const modes: readonly AgentMode[] = ['asking', 'automatic']
/** The host the question is about: an agent can bring another tab to the front meanwhile. */
const asked = shallowRef<{ id: HostId; name: string } | null>(null)
const isAsking = computed({
  get: () => asked.value !== null,
  set: (open) => {
    if (!open) asked.value = null
  },
})
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))

function isUnavailable(option: AgentMode): boolean {
  return option === 'automatic' && !canBeAutomatic.value
}
function noteOf(option: AgentMode): string {
  const key = isUnavailable(option) ? 'unavailable' : `${option}.note`
  return t(`chat.mode.${key}`, { host: props.hostName })
}
function onModePick(picked: AgentMode, close: () => void): void {
  close()
  if (picked === mode.value || isSaving.value) return
  if (picked === 'automatic') asked.value = { id: props.hostId, name: props.hostName }
  else void change(props.hostId, picked)
}
function onRisksAccept(): void {
  const host = asked.value
  asked.value = null
  if (host) void change(host.id, 'automatic')
}
</script>

<template>
  <div v-if="mode" class="mode" :class="mode">
    <ChatChipMenu
      v-slot="{ close }"
      name="chat-mode"
      :text="t(`chat.mode.${mode}.name`)"
      :label="t('chat.mode.label', { mode: t(`chat.mode.${mode}.name`), host: hostName })"
      :menu-label="t('chat.mode.menu', { host: hostName })"
    >
      <ChatModeOption
        v-for="option in modes"
        :key="option"
        :title="t(`chat.mode.${option}.name`)"
        :note="noteOf(option)"
        :checked="option === mode"
        :unavailable="isUnavailable(option)"
        @pick="onModePick(option, close)"
      />
    </ChatChipMenu>
  </div>
  <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  <AutoModeDialog
    v-model:open="isAsking"
    starts="now"
    :host-name="asked?.name ?? hostName"
    @accept="onRisksAccept"
  />
</template>

<style scoped>
.mode {
  flex: none;
}

/* Gold is the agent, which here acts on its own. */
.automatic {
  --chip-color: var(--agent);
}

/* A line of its own below the chips. */
.failure {
  flex-basis: 100%;
  order: 1;
}
</style>
