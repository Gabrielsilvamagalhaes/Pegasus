<script setup lang="ts">
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AuditEntryRow from '../../components/audit/AuditEntryRow.vue'
import DropdownField from '../../components/dropdown/DropdownField.vue'
import ViewFrame from '../../components/tabs/ViewFrame.vue'
import { useAuditLog } from '../../composables/audit/useAuditLog'
import { useFailureText } from '../../composables/useFailureText'
import type { AuditService } from '../../services/audit/auditService'

const props = defineProps<{ service: AuditService; shown: boolean }>()

const columns = ['time', 'host', 'command', 'decision', 'outcome'] as const

const { t } = useI18n()
const textOf = useFailureText()
const { entries, hosts, hostId, hasOlder, loading, failure, reload, showHost, loadOlder } =
  useAuditLog(props.service)

const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
const hostOptions = computed(() => [
  { value: '', text: t('audit.everyHost') },
  ...hosts.value.map(({ id, name }) => ({ value: id, text: name })),
])
const isEmpty = computed(() => !entries.value.length && !loading.value && !failure.value)

// What agents did while another tab was in front.
watch(
  () => props.shown,
  (isShown) => {
    if (isShown) void reload()
  },
)
</script>

<template>
  <ViewFrame :title="t('audit.title')" :detail="t('audit.subtitle')">
    <template #actions>
      <div class="actions">
        <div class="host-filter">
          {{ t('audit.host') }}
          <DropdownField
            name="audit-host"
            :label="t('audit.host')"
            :options="hostOptions"
            :value="hostId"
            @choose="showHost"
          />
        </div>
        <button type="button" name="reload-audit" @click="reload">{{ t('audit.reload') }}</button>
      </div>
    </template>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <p v-if="isEmpty">{{ t('audit.empty') }}</p>
    <table v-if="entries.length">
      <thead>
        <tr>
          <th v-for="column in columns" :key="column" scope="col" :class="column">
            {{ t(`audit.columns.${column}`) }}
          </th>
        </tr>
      </thead>
      <tbody>
        <AuditEntryRow v-for="entry in entries" :key="entry.id" :entry="entry" />
      </tbody>
    </table>
    <button
      v-if="hasOlder"
      type="button"
      class="older"
      name="older-audit"
      :disabled="loading"
      @click="loadOlder"
    >
      {{ t('audit.older') }}
    </button>
  </ViewFrame>
</template>

<style scoped>
.actions,
.host-filter {
  display: flex;
  gap: 10px;
  align-items: center;
}

.host-filter {
  color: var(--text-muted);
}

.older {
  margin-top: 14px;
}

table {
  width: 100%;
  border-spacing: 0;
  table-layout: fixed;
}

th {
  padding: 0 12px 8px 0;
  border-bottom: 1px solid var(--border);
  color: var(--text-muted);
  font-size: 12px;
  text-align: left;
}

.time,
.host {
  width: 14%;
}

.command {
  width: 40%;
}

/* The width of narrowWindow in useSidebarStore.ts. */
@media (max-width: 760px) {
  table,
  tbody {
    display: block;
  }

  thead {
    display: none;
  }
}
</style>
