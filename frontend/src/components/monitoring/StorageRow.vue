<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { longSize } from '../../services/files/fileSize'
import type { Filesystem } from '../../types/monitoring/monitoring'

const props = defineProps<{
  filesystem: Filesystem
  /** In percent. Above it the filesystem shows as too full. */
  limit?: number
}>()

const { t } = useI18n()
/** As df counts it: what is kept for root is in neither part. Rounded up, as there. */
const percent = computed(() => {
  const { used, free } = props.filesystem
  return used + free ? Math.ceil((used / (used + free)) * 100) : 0
})
const isAbove = computed(() => !!props.limit && percent.value > props.limit)
</script>

<template>
  <tr :data-filesystem="filesystem.mountedOn">
    <th scope="row">{{ filesystem.mountedOn }}</th>
    <td class="wide code">{{ filesystem.device }}</td>
    <td class="wide">{{ filesystem.type }}</td>
    <td :class="{ full: isAbove }">
      <span class="numbers">
        <span>
          {{
            t('monitoring.partOf', {
              used: longSize(filesystem.used),
              total: longSize(filesystem.size),
            })
          }}
        </span>
        <span class="percent">
          {{ t(isAbove ? 'monitoring.storage.above' : 'monitoring.percent', { percent, limit }) }}
        </span>
      </span>
      <span class="track">
        <span class="part" :style="{ width: `${percent}%` }" />
        <span v-if="limit" class="tick" :style="{ left: `${limit}%` }" />
      </span>
    </td>
    <td class="free">{{ longSize(filesystem.free) }}</td>
  </tr>
</template>

<style scoped>
th,
td {
  padding: 9px 12px 9px 0;
  border-bottom: 1px solid var(--surface-selected);
  overflow-wrap: anywhere;
}

th,
.code {
  font: 400 12px / 1.5 var(--font-terminal);
  text-align: left;
}

.wide {
  color: var(--text-muted);
}

.numbers {
  display: flex;
  flex-wrap: wrap;
  gap: 0 8px;
  justify-content: space-between;
}

.track,
.part {
  display: block;
  height: 6px;
  border-radius: 3px;
}

.track {
  margin-top: 5px;
  position: relative;
  overflow: hidden;
  background: var(--surface-selected);
}

.part {
  background: var(--measure);
}

/* Where the alert starts. */
.tick {
  position: absolute;
  top: 0;
  bottom: 0;
  width: 2px;
  background: var(--text);
}

.full .percent {
  color: var(--danger);
  font-weight: 600;
}

.full .part {
  background: var(--danger);
}

.free {
  padding-right: 0;
  text-align: right;
}

/* The width of narrowWindow in useSidebarStore.ts. */
@media (max-width: 760px) {
  .wide {
    display: none;
  }
}
</style>
