<script setup lang="ts">
import { useI18n } from 'vue-i18n'

/** How many lines were added and removed. */
defineProps<{ added: number; removed: number }>()

const { t } = useI18n()
</script>

<template>
  <span class="count">
    <span class="added" :aria-label="t('linediff.added', { count: added }, added)">+{{ added }}</span>
    <span class="removed" :aria-label="t('linediff.removed', { count: removed }, removed)">
      −{{ removed }}
    </span>
  </span>
</template>

<style scoped>
.count {
  display: inline-flex;
  flex: none;
  gap: 6px;
  font: 600 12px / 1.5 var(--font-terminal);
}

.added {
  color: var(--diff-added-text);
}

.removed {
  color: var(--diff-removed-text);
}
</style>
