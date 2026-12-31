<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { statusOf } from '../../composables/agentchanges/changeWords'
import { useMomentText } from '../../composables/agentchanges/useMomentText'
import type { AgentChangesService } from '../../services/agentchanges/agentChangesService'
import { longSize } from '../../services/files/fileSize'
import { shownText } from '../../services/files/shownText'
import type { AgentChange } from '../../types/agentchanges/agentChange'
import ComparisonOnDemand from '../linediff/ComparisonOnDemand.vue'

/** What an agent did to one file, and the button that undoes it. */
const props = defineProps<{ service: AgentChangesService; change: AgentChange; busy: boolean }>()
const emit = defineEmits<{ turn: []; connect: [] }>()

const { t } = useI18n()
const momentOf = useMomentText()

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
      <ComparisonOnDemand :source="service" :id="change.id" :loading="t('agentchanges.loading')" />
    </div>
  </article>
</template>

<style scoped src="./changeDetail.css"></style>
