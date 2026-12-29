<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { lineParts } from '../../composables/linediff/lineParts'
import type { LineDiff } from '../../types/linediff/lineDiff'

/** The changed lines of a file with some around them, red and green as in git. */
defineProps<{ diff: LineDiff }>()

const signs = { same: ' ', added: '+', removed: '−' } as const

const { t } = useI18n()
</script>

<template>
  <div class="diff">
    <div v-for="(hunk, index) in diff.hunks" :key="index" class="hunk">
      <p v-if="hunk.skipped" class="skipped">{{ t('linediff.skipped', hunk.skipped) }}</p>
      <div v-for="(line, row) in hunk.lines" :key="row" class="line" :class="line.kind">
        <span class="number">{{ line.old || '' }}</span>
        <span class="number">{{ line.new || '' }}</span>
        <span class="sign">{{ signs[line.kind] }}</span>
        <!-- biome-ignore format: a line end between the parts would be part of the line -->
        <code><template v-for="(part, place) in lineParts(line.text)" :key="place"><mark v-if="part.marked">{{ part.text }}</mark><template v-else>{{ part.text }}</template></template><em v-if="line.cut">{{ t('linediff.cut', { count: line.cut }) }}</em><em v-if="line.noBreak">{{ t('linediff.noBreak') }}</em></code>
      </div>
    </div>
    <p v-if="diff.skipped && diff.hunks.length" class="skipped">
      {{ t('linediff.skipped', diff.skipped) }}
    </p>
    <p v-if="diff.omitted" class="omitted">{{ t('linediff.omitted', diff.omitted) }}</p>
    <p v-if="!diff.hunks.length" class="omitted">{{ t('linediff.same') }}</p>
  </div>
</template>

<style scoped>
.diff {
  font: 12px / 1.6 var(--font-terminal);
}

/* A long difference has thousands of lines, of which few are in view. */
.hunk {
  content-visibility: auto;
  contain-intrinsic-height: auto 400px;
}

.line {
  display: grid;
  grid-template-columns: 5ch 5ch 3ch minmax(0, 1fr);
  padding-right: 10px;
}

.added {
  background: var(--diff-added);
}

.removed {
  background: var(--diff-removed);
}

.number {
  color: var(--text-muted);
  text-align: right;
  user-select: none;
}

.sign {
  text-align: center;
  user-select: none;
}

.added .sign {
  color: var(--diff-added-text);
}

.removed .sign {
  color: var(--diff-removed-text);
}

/* As in ApprovalText.vue: nothing hides, and no text changes the order of the rest. */
code {
  direction: ltr;
  font: inherit;
  overflow-wrap: anywhere;
  tab-size: 4;
  unicode-bidi: bidi-override;
  user-select: text;
  white-space: pre-wrap;
}

mark {
  border-radius: 3px;
  background: var(--danger);
  color: var(--surface);
}

em {
  margin-left: 8px;
  color: var(--text-muted);
  font: italic 12px var(--font-ui);
}

.skipped,
.omitted {
  padding: 4px 12px;
  color: var(--text-muted);
  font: 12px / 1.5 var(--font-ui);
}

.skipped {
  background: color-mix(in srgb, var(--surface-raised) 60%, transparent);
}
</style>
