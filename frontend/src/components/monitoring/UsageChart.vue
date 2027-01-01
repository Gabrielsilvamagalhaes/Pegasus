<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { usageSpan } from '../../composables/monitoring/usage'
import type { UsagePoint } from '../../types/monitoring/monitoring'

/** The last minutes as a line, from 0 to 100 percent. The newest point is at the right. */
const props = defineProps<{
  title: string
  points: readonly UsagePoint[]
  /** In percent, drawn as a line across the chart. */
  limit?: number
}>()

const width = 300
const height = 72

const { t } = useI18n()
/** Where the pointer is over the chart, from 0 to 1, or null. */
const pointer = ref<number | null>(null)
const placed = computed(() => {
  const end = props.points.at(-1)?.at ?? 0
  return props.points.map((point) => ({ ...point, left: 1 - (end - point.at) / usageSpan }))
})
const topOf = (share: number) => (height - 1 - share * (height - 2)).toFixed(1)
const line = computed(() => {
  const at = ({ left, share }: { left: number; share: number }) =>
    `${(left * width).toFixed(1)} ${topOf(share)}`
  return placed.value.length > 1 ? `M${placed.value.map(at).join('L')}` : ''
})
const area = computed(() => {
  const start = (placed.value[0]?.left ?? 0) * width
  return line.value && `${line.value}L${width} ${height}L${start.toFixed(1)} ${height}Z`
})
const pointed = computed(() => {
  const place = pointer.value
  if (place === null || !line.value) return null
  return placed.value.reduce((best, point) =>
    Math.abs(point.left - place) < Math.abs(best.left - place) ? point : best,
  )
})
const pointedText = computed(() => {
  if (!pointed.value) return ''
  const { share, at } = pointed.value
  const time = new Date(at).toLocaleTimeString()
  return t('monitoring.chart.point', { percent: Math.round(share * 100), time })
})

function onChartMove({ currentTarget, clientX }: MouseEvent): void {
  if (!(currentTarget instanceof Element)) return
  const box = currentTarget.getBoundingClientRect()
  pointer.value = (clientX - box.left) / box.width
}
</script>

<template>
  <!-- biome-ignore lint/a11y/noStaticElementInteractions: the pointer only reads the line, which has a name -->
  <div class="chart" @mousemove="onChartMove" @mouseleave="pointer = null">
    <!-- biome-ignore lint/a11y/noSvgWithoutTitle: aria-label names it, and a title would cover the tip -->
    <svg
      role="img"
      :aria-label="t('monitoring.chart.label', { name: title })"
      :viewBox="`0 0 ${width} ${height}`"
      preserveAspectRatio="none"
    >
      <path class="grid" :d="`M0 1H${width}M0 ${height / 2}H${width}M0 ${height - 1}H${width}`" />
      <path class="area" :d="area" />
      <path class="line" :d="line" />
      <path v-if="limit" class="limit" :d="`M0 ${topOf(limit / 100)}H${width}`" />
    </svg>
    <template v-if="pointed">
      <span class="cursor" :style="{ left: `${pointed.left * 100}%` }" />
      <span
        class="tip"
        :style="
          pointed.left > 0.5
            ? { right: `calc(${(1 - pointed.left) * 100}% + 8px)` }
            : { left: `calc(${pointed.left * 100}% + 8px)` }
        "
      >
        {{ pointedText }}
      </span>
    </template>
  </div>
  <p class="ends">
    <span>{{ t('monitoring.chart.start') }}</span>
    <span>{{ t('monitoring.chart.end') }}</span>
  </p>
</template>

<style scoped>
.chart {
  position: relative;
}

svg {
  display: block;
  width: 100%;
  height: 72px;
}

path {
  fill: none;
  vector-effect: non-scaling-stroke;
}

.grid {
  stroke: var(--surface-selected);
}

.area {
  fill: color-mix(in srgb, var(--measure) 12%, transparent);
}

.line {
  stroke: var(--measure);
  stroke-width: 2;
  stroke-linejoin: round;
}

.limit {
  stroke: var(--danger);
  stroke-dasharray: 4 4;
}

.cursor {
  position: absolute;
  top: 0;
  bottom: 0;
  width: 1px;
  background: var(--text-muted);
}

.tip {
  position: absolute;
  top: 4px;
  padding: 2px 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface-raised);
  font-size: 12px;
  white-space: nowrap;
  pointer-events: none;
}

.ends {
  display: flex;
  justify-content: space-between;
  color: var(--text-muted);
  font-size: 12px;
}
</style>
