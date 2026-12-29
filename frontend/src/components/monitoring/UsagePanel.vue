<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UsagePoint } from '../../types/monitoring/monitoring'
import UsageChart from './UsageChart.vue'

/** How much of something is in use, now and lately, over the facts about it. */
const props = defineProps<{
  title: string
  /** What the percentage is a part of. */
  detail: string
  points: readonly UsagePoint[]
  facts: readonly { name: string; value: string }[]
}>()

const { t } = useI18n()
const now = computed(() => {
  const last = props.points.at(-1)
  return last ? t('monitoring.percent', { percent: Math.round(last.share * 100) }) : '…'
})
</script>

<template>
  <section class="usage" :aria-label="title">
    <h2>{{ title }}</h2>
    <p class="now">
      <strong>{{ now }}</strong> <span>{{ detail }}</span>
    </p>
    <UsageChart :title="title" :points="points" />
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

h2 {
  color: var(--text-muted);
  font-size: 13px;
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
