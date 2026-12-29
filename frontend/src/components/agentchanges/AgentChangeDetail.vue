<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { statusOf } from '../../composables/agentchanges/changeWords'
import { useChangeDifference } from '../../composables/agentchanges/useChangeDifference'
import { useMomentText } from '../../composables/agentchanges/useMomentText'
import { useFailureText } from '../../composables/useFailureText'
import type { AgentChangesService } from '../../services/agentchanges/agentChangesService'
import { longSize } from '../../services/files/fileSize'
import { shownText } from '../../services/files/shownText'
import type { AgentChange } from '../../types/agentchanges/agentChange'
import FileComparisonBody from '../linediff/FileComparisonBody.vue'

/** What an agent did to one file, and the button that undoes it. */
const props = defineProps<{ service: AgentChangesService; change: AgentChange; busy: boolean }>()
const emit = defineEmits<{ turn: []; connect: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const momentOf = useMomentText()
const { comparison, failure } = useChangeDifference(props.service, () => props.change.id)

const direction = computed(() => (props.change.undone ? 'redo' : 'undo'))
const words = computed(() => ({
  host: props.change.hostName,
  moment: momentOf(props.change.at),
  size: longSize(props.change.beforeSize),
}))
const turnText = computed(() =>
  t(`agentchanges.${props.busy ? `${direction.value}ing` : direction.value}`),
)
</script>

<template>
  <article>
    <header>
      <div class="titles">
        <h2>{{ shownText(change.path) }}</h2>
        <p>{{ t(`agentchanges.approval.${change.approval}`, words) }}</p>
      </div>
      <template v-if="change.canTurn">
        <button
          v-if="change.reach === 'connected'"
          type="button"
          name="turn-change"
          :disabled="busy"
          @click="emit('turn')"
        >
          {{ turnText }}
        </button>
        <button
          v-if="change.reach === 'saved'"
          type="button"
          name="connect-to-turn"
          @click="emit('connect')"
        >
          {{ t(`agentchanges.connect.${direction}`) }}
        </button>
      </template>
    </header>
    <p class="status" role="status">
      {{ t(`agentchanges.status.${statusOf(change)}`, words) }}
    </p>
    <!-- biome-ignore lint/a11y/noNoninteractiveTabindex: without it the keyboard cannot scroll the lines -->
    <div class="difference" tabindex="0">
      <FileComparisonBody v-if="comparison" :comparison="comparison" />
      <p v-else-if="failure" class="failure" role="alert">{{ textOf(failure) }}</p>
      <p v-else class="loading">{{ t('agentchanges.loading') }}</p>
    </div>
  </article>
</template>

<style scoped>
article {
  display: flex;
  flex-direction: column;
  height: 100%;
}

header {
  display: flex;
  flex: none;
  gap: 16px;
  align-items: center;
  padding: 12px 16px 8px;
}

.titles {
  flex: 1;
  min-width: 0;
}

h2 {
  font: 600 14px / 1.5 var(--font-terminal);
  overflow-wrap: anywhere;
}

header button {
  flex: none;
}

header p,
.status,
.loading {
  color: var(--text-muted);
}

.status {
  flex: none;
  padding: 0 16px 12px;
}

.difference {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  border-top: 1px solid var(--surface-selected);
}

.loading,
.failure {
  padding: 12px 16px;
}
</style>
