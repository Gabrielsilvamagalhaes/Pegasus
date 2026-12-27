<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import AuditEntryRow from '../../components/audit/AuditEntryRow.vue'
import { useAuditLog } from '../../composables/audit/useAuditLog'
import { useFailureText } from '../../composables/useFailureText'
import type { AuditService } from '../../services/audit/auditService'

const props = defineProps<{ service: AuditService }>()

const { t } = useI18n()
const textOf = useFailureText()
const { entries, hosts, hostId, hasOlder, loading, failure, reload, showHost, loadOlder } =
  useAuditLog(props.service)

const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const isEmpty = computed(() => !entries.value.length && !loading.value && !failure.value)

function onHostChange(event: Event): void {
  void showHost((event.target as HTMLSelectElement).value)
}
</script>

<template>
  <section class="audit" :aria-label="t('audit.title')">
    <div class="bar">
      <label>
        {{ t('audit.host') }}
        <select name="audit-host" :value="hostId" @change="onHostChange">
          <option value="">{{ t('audit.everyHost') }}</option>
          <option v-for="host in hosts" :key="host.id" :value="host.id">{{ host.name }}</option>
        </select>
      </label>
      <button type="button" name="reload-audit" @click="reload">{{ t('audit.reload') }}</button>
    </div>
    <p v-if="failureText" role="alert">{{ failureText }}</p>
    <p v-if="isEmpty">{{ t('audit.empty') }}</p>
    <ul>
      <AuditEntryRow v-for="entry in entries" :key="entry.id" :entry="entry" />
    </ul>
    <button v-if="hasOlder" type="button" name="older-audit" :disabled="loading" @click="loadOlder">
      {{ t('audit.older') }}
    </button>
  </section>
</template>

<style scoped>
/* It takes room of its own instead of covering a question to the user. */
.audit {
  max-height: 45vh;
  padding: 8px 12px;
  overflow-y: auto;
  border-bottom: 1px solid var(--border);
  background: var(--surface-raised);
}

.bar {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
}

ul {
  margin: 0;
  padding: 0;
  list-style: none;
}

select,
button {
  padding: 4px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  color: inherit;
}
</style>
