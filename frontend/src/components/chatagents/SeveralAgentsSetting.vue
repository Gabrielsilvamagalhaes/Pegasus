<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { ChatAgentsService } from '../../services/chatagents/chatAgentsService'
import { useChatAgentsStore } from '../../stores/chatagents/useChatAgentsStore'
import { useChatReopeningStore } from '../../stores/chatagents/useChatReopeningStore'
import SettingSwitch from '../settings/SettingSwitch.vue'

/** Whether the chat comes back with Pegasus, and the experiment of several agents in it. */
const props = defineProps<{ service: ChatAgentsService }>()

const { t } = useI18n()
const textOf = useFailureText()
const status = useChatAgentsStore().statusOf(props.service)
const reopening = useChatReopeningStore()
void reopening.load(props.service)
const failure = shallowRef<CallFailure | null>(null)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))

// The box follows once the backend tells of the change.
async function save(change: () => Promise<void>): Promise<void> {
  failure.value = null
  try {
    await change()
  } catch (error) {
    failure.value = readCallFailure(error)
  }
}
</script>

<template>
  <section v-if="status">
    <h2>{{ t('chatagents.setting.title') }}</h2>
    <SettingSwitch
      v-if="reopening.isOn !== null"
      name="reopen-chat"
      :label="t('chatagents.setting.reopening.label')"
      :note="t('chatagents.setting.reopening.note')"
      :checked="reopening.isOn"
      @change="(isOn) => save(() => reopening.choose(service, isOn))"
    />
    <SettingSwitch
      name="several-agents"
      :label="t('chatagents.setting.label')"
      :note="t('chatagents.setting.note')"
      :checked="status.isSeveral"
      @change="(isOn) => save(() => service.setSeveral(isOn))"
    >
      <span class="badge">{{ t('chatagents.experimental') }}</span>
    </SettingSwitch>
    <SettingSwitch
      v-if="status.isSeveral"
      name="agents-opening"
      class="under"
      :label="t('chatagents.setting.opening.label')"
      :note="t('chatagents.setting.opening.note')"
      :checked="status.canOpen"
      @change="(isOn) => save(() => service.setOpening(isOn))"
    />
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

.off,
.under {
  padding-left: 26px;
}
</style>
