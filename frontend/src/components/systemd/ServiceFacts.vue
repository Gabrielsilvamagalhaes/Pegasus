<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SystemdUnit } from '../../types/systemd/systemd'

/** The details of a service. `line` is its state in the words of its row. */
const props = defineProps<{ service: SystemdUnit; line: string }>()

const { t } = useI18n()
const facts = computed(() => {
  const { description, startup, process, result, exitStatus: status, file } = props.service
  const all = {
    description,
    state: props.line,
    startup: t(`systemd.startup.${startup}`),
    process,
    result: status ? t('systemd.results.exitStatus', { result, status }) : result,
    file,
  }
  // That all went well is no news.
  const isSaid = ([key, value]: [string, string]) =>
    value !== '' && !(key === 'result' && value === 'success')
  return Object.fromEntries(Object.entries(all).filter(isSaid))
})
</script>

<template>
  <dl>
    <template v-for="(value, key) in facts" :key="key">
      <dt>{{ t(`systemd.facts.${key}`) }}</dt>
      <dd :class="{ words: ['description', 'state', 'startup'].includes(key) }">{{ value }}</dd>
    </template>
  </dl>
</template>

<style scoped src="../docker/containerFacts.css"></style>
<style scoped>
.words {
  font-family: var(--font-ui);
}
</style>
