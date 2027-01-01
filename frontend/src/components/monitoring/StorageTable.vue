<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { Filesystem } from '../../types/monitoring/monitoring'
import type { AlertLimit } from '../../types/serveralert/serverAlert'
import StorageRow from './StorageRow.vue'

defineProps<{
  filesystems: readonly Filesystem[]
  failure: string
  /** Above it there is an alert, on any of them. */
  limit?: AlertLimit
}>()

const columns = ['mountedOn', 'device', 'type', 'used', 'free'] as const

const { t } = useI18n()
</script>

<template>
  <section :aria-label="t('monitoring.storage.title')">
    <h2>{{ t('monitoring.storage.title') }}</h2>
    <p v-if="failure">{{ t('monitoring.storage.failed', { said: failure }) }}</p>
    <table v-else>
      <thead>
        <tr>
          <th v-for="column in columns" :key="column" scope="col" :class="column">
            {{ t(`monitoring.storage.${column}`) }}
          </th>
        </tr>
      </thead>
      <tbody>
        <StorageRow
          v-for="filesystem in filesystems"
          :key="filesystem.mountedOn"
          :filesystem="filesystem"
          :limit="limit?.isOn ? limit.percent : undefined"
        />
      </tbody>
    </table>
  </section>
</template>

<style scoped>
section {
  min-width: 0;
}

h2 {
  margin-bottom: 10px;
  font-size: 13px;
}

h2,
p,
th {
  color: var(--text-muted);
}

table {
  width: 100%;
  border-spacing: 0;
  table-layout: fixed;
}

th {
  padding: 0 12px 8px 0;
  border-bottom: 1px solid var(--border);
  font-size: 12px;
  text-align: left;
}

.mountedOn {
  width: 24%;
}

.device {
  width: 18%;
}

.type {
  width: 10%;
}

.free {
  width: 84px;
  padding-right: 0;
  text-align: right;
}

/* As in StorageRow.vue. */
@media (max-width: 760px) {
  .device,
  .type {
    display: none;
  }
}
</style>
