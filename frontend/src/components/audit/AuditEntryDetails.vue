<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AuditEntry } from '../../types/audit/audit'
import AuditCommand from './AuditCommand.vue'

/** All that is recorded of an entry and has no column. */
const props = defineProps<{ entry: AuditEntry }>()

const { t } = useI18n()
const time = computed(() => new Date(props.entry.at).toLocaleString())
/** Recorded in place of an ID the agent made up: InvalidSessionID in Go. */
const isInvalidSession = computed(
  () => props.entry.session.map((part) => part.text).join('') === 'invalid',
)
</script>

<template>
  <div class="details">
    <AuditCommand :parts="entry.parts" />
    <p v-if="entry.cut">{{ t('audit.cut') }}</p>
    <p v-if="entry.shared" data-field="shared">{{ t('audit.shared') }}</p>
    <p>{{ time }}</p>
    <p>{{ t('audit.origin', { client: entry.clientId }) }}</p>
    <p v-if="isInvalidSession" data-field="session">{{ t('audit.invalidSession') }}</p>
    <div v-else-if="entry.session.length" data-field="session">
      <AuditCommand :parts="entry.session" />
    </div>
  </div>
</template>

<style scoped>
.details {
  display: grid;
  gap: 4px;
  padding: 0 0 10px 20px;
}

p {
  color: var(--text-muted);
  font-size: 12px;
}
</style>
