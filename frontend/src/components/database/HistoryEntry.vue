<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { PaintSql } from '../../services/database/sqlPainter'
import type { RememberedRun } from '../../types/database/queryBook'
import WindowIcon from '../icons/WindowIcon.vue'

/** A query that ran: its first lines, when that was and how it ended. */
const props = defineProps<{
  run: RememberedRun
  paint: PaintSql
  /** There are several databases, so it says which one it ran in. */
  namesDatabase: boolean
}>()
const emit = defineEmits<{ pick: []; save: []; remove: [] }>()

const { t, n } = useI18n()
/** More than three lines of a wide window hold. */
const shownLength = 400
const pieces = computed(() => props.paint(props.run.text.slice(0, shownLength)))
const clock = { hour: '2-digit', minute: '2-digit' } as const
const time = computed(() => new Date(props.run.ranAt).toLocaleTimeString(undefined, clock))
const outcome = computed(() => {
  const { outcome: how, amount, hasMore, milliseconds, message } = props.run
  const numbers = { count: n(amount), time: n(milliseconds) }
  if (how === 'failed') return message || t('querybook.history.failed')
  if (how === 'stopped') return t('querybook.history.stopped')
  if (how === 'changed') return t('querybook.history.changed', numbers, amount)
  if (hasMore) return t('querybook.history.moreRows', numbers)
  return t('querybook.history.rows', numbers, amount)
})
</script>

<template>
  <div class="entry" :data-run="run.id">
    <button
      type="button"
      class="quiet open"
      name="open-run"
      :title="t('querybook.history.open')"
      @click="emit('pick')"
    >
      <code><span v-for="(piece, index) in pieces" :key="index" :class="piece.look">{{ piece.text }}</span></code>
    </button>
    <div class="about">
      <time :datetime="new Date(run.ranAt).toISOString()">{{ time }}</time>
      <span class="outcome" :class="{ failure: run.outcome === 'failed' }" :title="outcome">
        {{ outcome }}
      </span>
      <span v-if="run.times > 1">{{ t('querybook.history.times', { count: n(run.times) }) }}</span>
      <span v-if="namesDatabase && run.database" class="database" :title="run.database">
        {{ run.database }}
      </span>
      <span class="space" />
      <button
        type="button"
        class="icon"
        name="save-run"
        :aria-label="t('querybook.history.save')"
        :title="t('querybook.history.save')"
        @click="emit('save')"
      >
        <WindowIcon name="bookmark" :size="14" />
      </button>
      <button
        type="button"
        class="icon"
        name="remove-run"
        :aria-label="t('querybook.history.remove')"
        :title="t('querybook.history.remove')"
        @click="emit('remove')"
      >
        <WindowIcon name="close" :size="14" />
      </button>
    </div>
  </div>
</template>

<style scoped>
.entry + .entry {
  border-top: 1px solid color-mix(in srgb, var(--border) 45%, transparent);
}

.open {
  display: block;
  width: 100%;
  min-height: 0;
  padding: 7px 8px 2px;
  text-align: left;
}

code {
  display: -webkit-box;
  overflow: hidden;
  font: 400 12px / 18px var(--font-terminal);
  font-variant-ligatures: none;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3;
}

.about {
  display: flex;
  gap: 8px;
  align-items: center;
  min-height: 26px;
  padding: 0 4px 2px 8px;
  color: var(--text-muted);
  font-size: 12px;
  white-space: nowrap;
}

.outcome,
.database {
  flex: 0 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}

.failure {
  color: var(--danger);
}

.space {
  flex: 1;
  margin-left: -8px;
}

.about .icon {
  width: 24px;
  min-height: 24px;
}
</style>
