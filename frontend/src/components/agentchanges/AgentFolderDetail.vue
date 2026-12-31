<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { type ChangedFolder, folderTurnsOf } from '../../composables/agentchanges/changeEntries'
import { useFolderTurn } from '../../composables/agentchanges/useFolderTurn'
import { useFolderWords } from '../../composables/agentchanges/useFolderWords'
import { useMomentText } from '../../composables/agentchanges/useMomentText'
import { useFailureText } from '../../composables/useFailureText'
import type { AgentChangesService } from '../../services/agentchanges/agentChangesService'
import { shownText } from '../../services/files/shownText'
import type { AgentChange } from '../../types/agentchanges/agentChange'
import ComparisonOnDemand from '../linediff/ComparisonOnDemand.vue'
import FileChangeRow from '../linediff/FileChangeRow.vue'
import FolderTurnButtons from './FolderTurnButtons.vue'

/** What an agent did to a folder, file by file, and the button that undoes all of it. */
const props = defineProps<{
  service: AgentChangesService
  head: AgentChange
  folder: ChangedFolder
  /** Whether one file is undone or redone right now. */
  busy: boolean
}>()
const emit = defineEmits<{ turn: [file: AgentChange]; connect: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const momentOf = useMomentText()
const { countsOf, statusOf, leftOf, rowOf } = useFolderWords()
const { running, outcome, failure, turn } = useFolderTurn(props.service, () => props.folder.batch)

const words = computed(() => ({ host: props.head.hostName, moment: momentOf(props.head.at) }))
const left = computed(() => (outcome.value ? leftOf(props.folder, outcome.value) : []))
</script>

<template>
  <article>
    <header>
      <div class="titles">
        <h2>{{ shownText(folder.path) }}</h2>
        <p>{{ t(`agentchanges.approval.${head.approval}`, words) }}. {{ countsOf(folder) }}</p>
      </div>
      <FolderTurnButtons
        :turns="folderTurnsOf(folder.files)"
        :running="running"
        :busy="busy"
        @turn="turn"
        @connect="emit('connect')"
      />
    </header>
    <p class="status" role="status">{{ statusOf(folder) }}</p>
    <p v-for="text in left" :key="text" class="status left" role="alert">{{ text }}</p>
    <p v-if="failure" class="failure status" role="alert">{{ textOf(failure) }}</p>
    <ul class="difference" :aria-label="t('agentchanges.folder.files')">
      <FileChangeRow
        v-for="file in folder.files"
        :key="file.id"
        :facts="rowOf(folder, file)"
        opens
      >
        <!-- Alone, a file that somebody changed since can be undone all the same. -->
        <p v-if="file.canTurn && file.reach === 'connected'" class="one">
          <button
            type="button"
            class="small"
            name="turn-file"
            :disabled="busy || running !== null"
            @click="emit('turn', file)"
          >
            {{ t(`agentchanges.folder.${file.undone ? 'redoFile' : 'undoFile'}`) }}
          </button>
        </p>
        <ComparisonOnDemand :source="service" :id="file.id" :loading="t('agentchanges.loading')" />
      </FileChangeRow>
    </ul>
  </article>
</template>

<style scoped src="./changeDetail.css"></style>
<style scoped>
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}

.left {
  color: var(--text);
}

.failure {
  color: var(--danger);
}

.one {
  padding: 4px 12px 8px;
}
</style>
