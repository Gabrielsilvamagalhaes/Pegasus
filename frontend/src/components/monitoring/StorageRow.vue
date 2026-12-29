<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { longSize } from '../../services/files/fileSize'
import type { Filesystem } from '../../types/monitoring/monitoring'

const props = defineProps<{ filesystem: Filesystem }>()

/** From here on a filesystem is almost full, in percent. */
const almostFull = 90

const { t } = useI18n()
/** As df counts it: what is kept for root is in neither part. Rounded up, as there. */
const percent = computed(() => {
  const { used, free } = props.filesystem
  return used + free ? Math.ceil((used / (used + free)) * 100) : 0
})
const isAlmostFull = computed(() => percent.value >= almostFull)
</script>

<template>
  <tr :data-filesystem="filesystem.mountedOn">
    <th scope="row">{{ filesystem.mountedOn }}</th>
    <td class="wide code">{{ filesystem.device }}</td>
    <td class="wide">{{ filesystem.type }}</td>
    <td :class="{ full: isAlmostFull }">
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
          {{ t(isAlmostFull ? 'monitoring.storage.almostFull' : 'monitoring.percent', { percent }) }}
        </span>
      </span>
      <span class="track"><span class="part" :style="{ width: `${percent}%` }" /></span>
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
  overflow: hidden;
  background: var(--surface-selected);
}

.part {
  background: var(--measure);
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
