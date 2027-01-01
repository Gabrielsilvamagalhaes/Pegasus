<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { RestingAgents } from '../../composables/chatagents/useRestingAgents'
import WindowIcon from '../icons/WindowIcon.vue'

/** Says that agents were cut off when Pegasus closed, and lets the user go on with them. */
defineProps<{ resting: RestingAgents }>()
const emit = defineEmits<{ goOn: []; dismiss: [] }>()

const { t } = useI18n()
</script>

<template>
  <section class="approval">
    <p role="status"><strong>{{ resting.title }}</strong> {{ t('chatagents.rest.note') }}</p>
    <button
      type="button"
      class="icon quiet"
      name="dismiss-resting-agents"
      :aria-label="t('chatagents.rest.dismiss')"
      :title="t('chatagents.rest.dismiss')"
      @click="emit('dismiss')"
    >
      <WindowIcon name="close" :size="14" />
    </button>
    <button type="button" class="primary" name="let-resting-agents-go-on" @click="emit('goOn')">
      {{ resting.goOnText }}
    </button>
  </section>
</template>

<style scoped>
section {
  display: grid;
  flex: none;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 8px 4px;
  align-items: start;
  margin: 0 10px 8px;
  padding: 10px 6px 10px 12px;
  border: 1px solid var(--agent);
  border-radius: 10px;
  background: var(--surface-approval);
}

p {
  line-height: 1.5;
}

strong {
  font-weight: 600;
}

.icon {
  width: 24px;
  min-height: 24px;
}

.primary {
  justify-self: start;
  min-height: 30px;
}
</style>
