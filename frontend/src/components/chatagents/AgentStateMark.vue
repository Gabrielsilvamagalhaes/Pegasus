<script setup lang="ts">
import { computed } from 'vue'
import type { AgentViewState } from '../../composables/chatagents/useAgentViews'
import WindowIcon from '../icons/WindowIcon.vue'

/** What an agent does, as a symbol. The words stand beside it or in the label. */
const props = defineProps<{ state: AgentViewState }>()

const isCalm = computed(() => !['working', 'asking', 'done', 'cut_off'].includes(props.state))
</script>

<template>
  <span class="mark" :class="[state, { calm: isCalm }]" aria-hidden="true">
    <WindowIcon v-if="state === 'done'" name="done" :size="15" />
    <!-- Drawn here: WebKitGTK leaves two dashes of a border this small. -->
    <svg v-else-if="state === 'cut_off'" aria-hidden="true" viewBox="0 0 12 12" width="12" height="12">
      <circle cx="6" cy="6" r="4.8" pathLength="12" />
    </svg>
  </span>
</template>

<style scoped>
.mark {
  display: grid;
  flex: none;
  place-items: center;
  width: 15px;
  height: 15px;
}

.done {
  color: var(--success);
}

.working::before,
.asking::before,
.calm::before {
  box-sizing: border-box;
  width: 9px;
  height: 9px;
  border-radius: 50%;
  content: "";
}

.asking::before {
  background: var(--agent);
}

circle {
  fill: none;
  stroke: var(--agent);
  stroke-dasharray: 1.2 0.8;
  stroke-width: 2;
}

.calm::before {
  border: 1.5px solid var(--text-muted);
}

.working::before {
  width: 13px;
  height: 13px;
  border: 1.8px solid var(--agent);
  border-right-color: transparent;
  animation: turn 1.1s linear infinite;
}

@keyframes turn {
  to {
    transform: rotate(360deg);
  }
}

@media (prefers-reduced-motion: reduce) {
  .working::before {
    animation: none;
  }
}
</style>
