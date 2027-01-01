<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { highlightsOf } from '../../composables/update/updateHighlights'
import type { VersionNews } from '../../types/update/update'

/** The first changes of an update, by name. */
const props = defineProps<{ news: VersionNews[] }>()

const { t } = useI18n()
const highlights = computed(() => highlightsOf(props.news))
</script>

<template>
  <ul>
    <li v-for="({ kind, title }, place) in highlights.changes" :key="place" class="change">
      {{ kind === 'fixed' ? t('update.toast.fixed', { title }) : title }}
    </li>
    <li v-if="highlights.more" class="more">{{ t('update.toast.more', highlights.more) }}</li>
  </ul>
</template>

<style scoped>
ul {
  display: grid;
  gap: 3px;
  padding: 0;
  list-style: none;
}

li {
  position: relative;
  padding-left: 14px;
  overflow-wrap: anywhere;
}

.change::before {
  position: absolute;
  top: 7px;
  left: 0;
  width: 5px;
  height: 5px;
  border-radius: 3px;
  background: var(--you);
  content: "";
}

.more {
  color: var(--text-muted);
}
</style>
