<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UsagePoint } from '../../types/monitoring/monitoring'
import type { AlertLimit } from '../../types/serveralert/serverAlert'
import UsageChart from './UsageChart.vue'

/** How much of something is in use, now and lately, over the facts about it. */
const props = defineProps<{
  title: string
  /** What the percentage is a part of. */
  detail: string
  points: readonly UsagePoint[]
  facts: readonly { name: string; value: string }[]
  /** Above it there is an alert. */
  limit?: AlertLimit
}>()

const { t } = useI18n()
const now = computed(() => {
  const last = props.points.at(-1)
  return last ? t('monitoring.percent', { percent: Math.round(last.share * 100) }) : '…'
})
</script>

<template>
  <section class="usage" :aria-label="title">
    <div class="heading">
      <h2>{{ title }}</h2>
      <p v-if="limit" class="limit">
        {{ t(limit.isOn ? 'serveralert.chart.on' : 'serveralert.chart.off', { limit: limit.percent }) }}
      </p>
    </div>
    <p class="now">
      <strong>{{ now }}</strong> <span>{{ detail }}</span>
    </p>
    <UsageChart :title="title" :points="points" :limit="limit?.isOn ? limit.percent : undefined" />
    <dl>
      <div v-for="{ name, value } in facts" :key="name">
        <dt>{{ name }}</dt>
        <dd>{{ value }}</dd>
      </div>
    </dl>
  </section>
</template>

<style scoped>
.usage {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
}

.heading {
  display: flex;
  gap: 12px;
  align-items: baseline;
  justify-content: space-between;
}

h2 {
  font-size: 13px;
}

.limit {
  font-size: 12px;
}

h2,
.limit {
  color: var(--text-muted);
}

.now {
  display: flex;
  gap: 10px;
  align-items: baseline;
}

strong {
  font: 600 28px / 1.1 var(--font-ui);
}

.now span,
dt {
  color: var(--text-muted);
}

dl {
  margin-top: 4px;
}

dl div {
  display: flex;
  gap: 12px;
  justify-content: space-between;
  padding: 7px 0;
  border-top: 1px solid var(--surface-selected);
}

dd {
  min-width: 0;
  margin: 0;
  overflow-wrap: anywhere;
  text-align: right;
}
</style>
