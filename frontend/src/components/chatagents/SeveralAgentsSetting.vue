<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ChatAgentsService } from '../../services/chatagents/chatAgentsService'
import { useChatAgentsStore } from '../../stores/chatagents/useChatAgentsStore'
import SettingSwitch from '../settings/SettingSwitch.vue'

/** Turns on the experiment of several agents in the chat. */
const props = defineProps<{ service: ChatAgentsService }>()

const { t } = useI18n()
const textOf = useFailureText()
const status = useChatAgentsStore().statusOf(props.service)
const failure = shallowRef<CallFailure | null>(null)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))

// The box follows once the backend tells of the change.
async function choose(isSeveral: boolean): Promise<void> {
  failure.value = null
  try {
    await props.service.setSeveral(isSeveral)
  } catch (error) {
    failure.value = readCallFailure(error)
  }
}
</script>

<template>
  <section v-if="status">
    <h2>{{ t('chatagents.setting.title') }}</h2>
    <SettingSwitch
      name="several-agents"
      :label="t('chatagents.setting.label')"
      :note="t('chatagents.setting.note')"
      :checked="status.isSeveral"
      @change="choose"
    >
      <span class="badge">{{ t('chatagents.experimental') }}</span>
    </SettingSwitch>
    <p v-if="status.agents.length > 1" class="off">{{ t('chatagents.setting.off') }}</p>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 10px;
}

.badge,
.off {
  color: var(--text-muted);
}

.off {
  padding-left: 26px;
}
</style>
