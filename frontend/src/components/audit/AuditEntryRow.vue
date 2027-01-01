<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AuditEntry } from '../../types/audit/audit'
import WindowIcon from '../icons/WindowIcon.vue'
import AuditCommand from './AuditCommand.vue'
import AuditEntryDetails from './AuditEntryDetails.vue'

const props = defineProps<{ entry: AuditEntry }>()

const { t } = useI18n()
const isOpen = ref(false)
const time = computed(() => new Date(props.entry.at))
const timeText = computed(() => {
  const isToday = time.value.toDateString() === new Date().toDateString()
  return isToday ? time.value.toLocaleTimeString() : time.value.toLocaleString()
})
/** A direct connection to a database has no host. */
const hostText = computed(() => {
  const { hostName, isQuery, databaseName } = props.entry
  return hostName || (isQuery && databaseName) || t('audit.noHost')
})
/** An input is typed and not run, and only Ctrl+C is without asking (issue #21). */
const decisionKey = computed(() => {
  const { isInput, decision } = props.entry
  const isExempt = isInput && decision === 'allowed_by_policy'
  return isExempt ? 'inputapproval.audit.exempt' : `audit.decision.${decision}`
})
const outcomeKey = computed(() => {
  const feature = props.entry.isInput ? 'inputapproval.audit' : 'audit'
  return `${feature}.outcome.${props.entry.outcome}`
})
</script>

<template>
  <tr :data-entry="entry.id">
    <td class="time"><time :datetime="time.toISOString()">{{ timeText }}</time></td>
    <td class="host">{{ hostText }}</td>
    <td class="command">
      <p v-if="entry.invalidInput">{{ t('audit.invalidInput') }}</p>
      <p v-else-if="entry.isInput" data-field="input">{{ t('inputapproval.audit.into') }}</p>
      <p v-else-if="entry.isQuery" data-field="query">
        {{ t('audit.query', { name: entry.databaseName || t('audit.unknownDatabase') }) }}
      </p>
      <button
        type="button"
        class="quiet"
        name="toggle-entry"
        :aria-expanded="isOpen"
        @click="isOpen = !isOpen"
      >
        <WindowIcon :name="isOpen ? 'chevronDown' : 'chevronRight'" :size="14" />
        <AuditCommand :parts="entry.parts" line />
      </button>
      <AuditEntryDetails v-if="isOpen" :entry="entry" />
    </td>
    <td class="decision" data-field="decision">{{ t(decisionKey) }}</td>
    <td class="outcome">
      <span data-field="outcome">{{ t(outcomeKey) }}</span>
      <span
        v-if="entry.exitCode !== null"
        data-field="exit-code"
        :class="{ failed: entry.exitCode !== 0 }"
      >
        {{ t('audit.exitCode', { code: entry.exitCode }) }}
      </span>
    </td>
  </tr>
</template>

<style scoped>
td {
  padding: 8px 12px 8px 0;
  border-bottom: 1px solid var(--surface-selected);
  overflow-wrap: anywhere;
  vertical-align: top;
}

.time,
p {
  color: var(--text-muted);
}

button {
  gap: 6px;
  justify-content: start;
  width: 100%;
  min-width: 0;
  min-height: 20px;
  padding: 0;
  border-radius: 4px;
}

.outcome span {
  display: block;
}

.failed {
  color: var(--danger);
}

/* The width of narrowWindow in useSidebarStore.ts: each entry is two lines. */
@media (max-width: 760px) {
  tr {
    display: flex;
    flex-wrap: wrap;
    gap: 2px 10px;
    padding: 8px 0;
    border-bottom: 1px solid var(--surface-selected);
  }

  td {
    padding: 0;
    border: 0;
  }

  .host {
    font-weight: 600;
  }

  .command {
    flex: 1 0 100%;
    order: 1;
    min-width: 0;
  }

  .outcome {
    display: flex;
    gap: 10px;
  }
}
</style>
