<script setup lang="ts">
import { computed, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { firstRules } from '../../composables/agentsmd/firstRules'
import { useAgentsMdFile } from '../../composables/agentsmd/useAgentsMdFile'
import type { AgentsMdService } from '../../services/agentsmd/agentsMdService'
import { longSize } from '../../services/files/fileSize'
import { useAgentsMdStore } from '../../stores/agentsmd/useAgentsMdStore'
import type { Host } from '../../types/hosts/host'
import WindowIcon from '../icons/WindowIcon.vue'
import AgentsMdUnread from './AgentsMdUnread.vue'

/** What the AGENTS.md of a host begins with, and the way to its editor. */
const props = defineProps<{ host: Host; service: AgentsMdService }>()

const { t } = useI18n()
const titleId = useId()
const store = useAgentsMdStore()
const { file, failure, refresh } = useAgentsMdFile(props.service, () => props.host.id)
const rules = computed(() => firstRules(file.value?.text ?? '', 5))
const size = computed(() => longSize(new TextEncoder().encode(file.value?.text).length))
const action = computed(() => (rules.value.length ? 'edit' : 'write'))

function onEditClick(): void {
  store.open({ id: props.host.id, name: props.host.name })
}
</script>

<template>
  <section :aria-labelledby="titleId">
    <div class="head">
      <h2 :id="titleId">{{ t('agentsmd.title') }}</h2>
      <button
        v-if="file"
        type="button"
        class="small"
        name="edit-agents-md"
        :aria-label="t(`agentsmd.${action}Label`)"
        @click="onEditClick"
      >
        {{ t(`agentsmd.${action}`) }}
      </button>
    </div>
    <p class="about">{{ t('agentsmd.about') }}</p>
    <p v-if="store.savedId === host.id" class="saved" role="status">
      <WindowIcon name="done" :size="15" />{{ t('agentsmd.saved') }}
    </p>
    <div v-if="rules.length" class="rules">
      <p v-for="(rule, index) in rules" :key="index" :class="{ heading: rule.isHeading }">
        {{ rule.text }}
      </p>
      <p class="size">{{ t('agentsmd.file', { size }) }}</p>
    </div>
    <AgentsMdUnread
      v-if="failure"
      :service="service"
      :host-id="host.id"
      :failure="failure"
      @retry="refresh"
    />
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 8px;
}

.head {
  display: flex;
  gap: 10px;
  align-items: center;
  justify-content: space-between;
  /* The title stays level with the one of the first column. */
  margin-block: -4px;
}

.about,
.size {
  color: var(--text-muted);
}

.saved {
  display: flex;
  gap: 7px;
  align-items: center;
  color: var(--success);
}

.rules {
  min-width: 0;
  padding: 9px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  font: 400 12px / 1.6 var(--font-terminal);
}

.rules p {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: pre;
}

.rules .heading {
  color: var(--you);
  font-weight: 600;
}

.rules .size {
  margin-top: 5px;
  font: 400 12px / 1.5 var(--font-ui);
}
</style>
