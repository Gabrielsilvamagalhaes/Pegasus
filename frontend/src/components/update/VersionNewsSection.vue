<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { type ChangeKind, changeKinds, type VersionNews } from '../../types/update/update'

/** What one version brought. The texts can come from GitHub, so they stay text. */
const props = defineProps<{ news: VersionNews }>()

const { t } = useI18n()
const day = computed(() =>
  new Date(props.news.published).toLocaleDateString(undefined, {
    dateStyle: 'long',
    timeZone: 'UTC',
  }),
)
const changesOf = (kind: ChangeKind) => props.news.changes.filter((change) => change.kind === kind)
const parts = computed(() =>
  changeKinds
    .map((kind) => ({ kind, changes: changesOf(kind) }))
    .filter(({ changes }) => changes.length),
)
</script>

<template>
  <section>
    <h3>
      {{ news.version }} <span class="day">{{ day }}</span>
    </h3>
    <div v-for="{ kind, changes } in parts" :key="kind" class="part">
      <h4 :class="kind">{{ t(`update.kinds.${kind}`) }}</h4>
      <ul>
        <li v-for="(change, place) in changes" :key="place">
          <strong>{{ change.title }}</strong>
          <p>{{ change.text }}</p>
        </li>
      </ul>
    </div>
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 16px;
  padding: 14px 20px 20px;
}

section + section {
  border-top: 1px solid var(--border);
}

h3,
h4 {
  margin: 0;
}

h3 {
  font: 600 17px / 1.35 var(--font-ui);
}

.day,
p {
  color: var(--text-muted);
}

.day {
  margin-left: 6px;
  font: 400 13px / 1.45 var(--font-ui);
}

.part {
  display: grid;
  grid-template-columns: 84px minmax(0, 1fr);
  gap: 6px 16px;
}

h4 {
  color: var(--you);
  font: 600 13px / 1.45 var(--font-ui);
}

h4.improved {
  color: var(--success);
}

h4.fixed {
  color: var(--agent);
}

ul {
  display: grid;
  gap: 11px;
  padding: 0;
  list-style: none;
}

strong {
  font-weight: 600;
  overflow-wrap: anywhere;
}

@media (max-width: 520px) {
  .part {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
