<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AuditEntry } from '../../types/audit/audit'
import AuditCommand from './AuditCommand.vue'

const props = defineProps<{ entry: AuditEntry }>()

const { t } = useI18n()
const time = computed(() => new Date(props.entry.at))
const hasExitCode = computed(() => props.entry.exitCode !== null)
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
/** Recorded in place of an ID the agent made up: InvalidSessionID in Go. */
const isInvalidSession = computed(
  () => props.entry.session.map((part) => part.text).join('') === 'invalid',
)
</script>

<template>
  <li :data-entry="entry.id">
    <p>
      <time :datetime="time.toISOString()">{{ time.toLocaleString() }}</time>
      <strong>{{ entry.hostName || t('audit.noHost') }}</strong>
      <span data-field="decision">{{ t(decisionKey) }}</span>
      <span data-field="outcome">{{ t(outcomeKey) }}</span>
      <span v-if="hasExitCode" data-field="exit-code">
        {{ t('audit.exitCode', { code: entry.exitCode }) }}
      </span>
    </p>
    <p v-if="entry.invalidInput">{{ t('audit.invalidInput') }}</p>
    <p v-else-if="entry.isInput" data-field="input">{{ t('inputapproval.audit.into') }}</p>
    <AuditCommand :parts="entry.parts" />
    <p v-if="entry.cut">{{ t('audit.cut') }}</p>
    <p v-if="entry.shared" data-field="shared">{{ t('audit.shared') }}</p>
    <p class="origin">{{ t('audit.origin', { client: entry.clientId }) }}</p>
    <p v-if="isInvalidSession" class="origin" data-field="session">{{ t('audit.invalidSession') }}</p>
    <div v-else-if="entry.session.length" data-field="session">
      <AuditCommand :parts="entry.session" />
    </div>
  </li>
</template>

<style scoped>
li {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 8px 0;
  border-bottom: 1px solid var(--border);
}

p {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin: 0;
}

time,
.origin {
  color: var(--text-muted);
  overflow-wrap: anywhere;
}
</style>
