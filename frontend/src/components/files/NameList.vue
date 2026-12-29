<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { shownText } from '../../services/files/shownText'

/** Some names of files, and how many more there are. */
const props = defineProps<{ names: readonly string[] }>()

const most = 8
const { t } = useI18n()
const shown = computed(() => props.names.slice(0, most).map(shownText))
const more = computed(() => props.names.length - shown.value.length)
</script>

<template>
  <ul>
    <li v-for="(name, index) in shown" :key="index">{{ name }}</li>
    <li v-if="more > 0" class="more">{{ t('files.upload.more', { count: more }) }}</li>
  </ul>
</template>

<style scoped>
ul {
  display: grid;
  gap: 2px;
  padding: 0 0 0 18px;
  font: 12px / 1.5 var(--font-terminal);
  overflow-wrap: anywhere;
}

.more {
  color: var(--text-muted);
  font-family: var(--font-ui);
}
</style>
