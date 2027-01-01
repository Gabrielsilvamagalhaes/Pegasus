<script setup lang="ts">
import { watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAgentsMdEditor } from '../../composables/agentsmd/useAgentsMdEditor'
import { useEditorKit } from '../../composables/files/useEditorKit'
import { useLeftUntouched } from '../../composables/hosts/useLeftUntouched'
import type { AgentsMdService } from '../../services/agentsmd/agentsMdService'
import type { LoadEditorKit } from '../../services/files/editorKit'
import { useAgentsMdStore } from '../../stores/agentsmd/useAgentsMdStore'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { AgentsMdHost } from '../../types/agentsmd/agentsMdFile'
import AgentsMdPaper from './AgentsMdPaper.vue'

/** The editor of the AGENTS.md of a host, over the whole pane. */
const props = defineProps<{
  host: AgentsMdHost
  service: AgentsMdService
  loadKit: LoadEditorKit
}>()

const { t } = useI18n()
const store = useAgentsMdStore()
const hosts = useHostStore()
const loadKit = useEditorKit(props.loadKit)
const editor = useAgentsMdEditor(props.service, loadKit, props.host.id)
const { buffer, isBusy, isChanged, isTooLong } = editor

useLeftUntouched(() => isChanged.value, store.close)
watch(isChanged, (hasUnsaved) => {
  store.hasUnsaved = hasUnsaved
})
// What the user picked in the list would be under it.
watch(
  () => hosts.editing ?? hosts.requested,
  (picked) => {
    if (picked && !isChanged.value) store.close()
  },
)
// The file goes with its host.
watch(
  () => hosts.hosts,
  (saved) => {
    if (!saved.some(({ id }) => id === props.host.id)) store.close()
  },
)

async function onSave(): Promise<void> {
  if (!isChanged.value) store.close()
  else if (await editor.save()) store.closeSaved()
}
</script>

<template>
  <div class="host-layer agents-md">
    <header>
      <h1>{{ t('agentsmd.editor.title', { name: host.name }) }}</h1>
      <button type="button" class="quiet" name="cancel-agents-md" @click="store.close">
        {{ t('agentsmd.editor.cancel') }}
      </button>
      <button
        type="button"
        class="primary"
        name="save-agents-md"
        :disabled="!buffer || isBusy || isTooLong"
        @click="onSave"
      >
        {{ t('agentsmd.editor.save') }}
      </button>
    </header>
    <AgentsMdPaper
      :host="host"
      :service="service"
      :editor="editor"
      :load-kit="loadKit"
      @save="onSave"
    />
  </div>
</template>

<style scoped>
/* Over the form of the host, which it can be opened from. */
.agents-md {
  z-index: 30;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

header {
  display: flex;
  flex: none;
  gap: 10px;
  align-items: center;
  padding: 10px 18px;
  border-bottom: 1px solid var(--border);
}

h1 {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-size: 18px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 560px) {
  header {
    padding: 8px 14px;
  }
}
</style>
