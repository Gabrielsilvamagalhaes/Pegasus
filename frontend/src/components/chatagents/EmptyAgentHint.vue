<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AgentTeam } from '../../composables/chatagents/useAgentViews'

/** What the user can do with an agent that has nothing to do yet. */
const props = defineProps<{ team: AgentTeam }>()

const { t, locale } = useI18n()
const mates = computed(() => props.team.views.filter(({ isFront }) => !isFront))
const names = computed(() =>
  new Intl.ListFormat(locale.value).format(mates.value.map(({ name }) => name)),
)
</script>

<template>
  <div>
    <p>{{ t('chatagents.empty.ask', { name: team.front?.name ?? '' }) }}</p>
    <p v-if="mates.length">
      {{ t(mates.length > 1 ? 'chatagents.empty.mates' : 'chatagents.empty.mate', { names }) }}
    </p>
  </div>
</template>

<style scoped>
div {
  display: grid;
  gap: 8px;
  color: var(--text-muted);
  line-height: 1.5;
}
</style>
