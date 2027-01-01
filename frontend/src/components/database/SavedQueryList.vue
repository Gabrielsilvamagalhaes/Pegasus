<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSavedQueries } from '../../composables/database/useSavedQueries'
import { useFailureText } from '../../composables/useFailureText'
import type { DatabaseService } from '../../services/database/databaseService'
import type { QueryBookService } from '../../services/database/queryBookService'
import { useQueryBookStore } from '../../stores/database/useQueryBookStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { databaseViewId } from '../../stores/tabs/useViewTabStore'
import type { DatabaseLink } from '../../types/database/document'
import type { SavedQuery } from '../../types/database/queryBook'
import WindowIcon from '../icons/WindowIcon.vue'
import SavedQueryRow from './SavedQueryRow.vue'

/** The saved queries of a connection, above its tables. */
const props = defineProps<{
  link: DatabaseLink
  service: DatabaseService
  book: QueryBookService
}>()

const { t, n } = useI18n()
const textOf = useFailureText()
const store = useQueryBookStore()
const tabs = useTabStore()
const saved = useSavedQueries(props.book, props.service)
const isShown = ref(true)

const list = computed(() => store.saved[props.link.id])
const queries = computed(() => list.value?.items ?? [])
const note = computed(() => {
  if (list.value?.failure) return textOf(list.value.failure)
  return list.value && !queries.value.length ? t('querybook.none') : ''
})
const shownId = computed(() => {
  const open = props.link.documents.find(({ id }) => id === props.link.shownId)
  return open ? store.savedOf(props.link.id, open)?.id : undefined
})

function onPick(query: SavedQuery): void {
  saved.open(props.link, query)
  tabs.showView(databaseViewId(props.link.id))
}

function onEdit({ id, ...details }: SavedQuery): void {
  store.question = { kind: 'save', link: props.link, id, details, query: null }
}
onMounted(() => saved.load(props.link.id))
</script>

<template>
  <section>
    <button
      type="button"
      class="quiet heading"
      name="toggle-saved-queries"
      :aria-expanded="isShown"
      @click="isShown = !isShown"
    >
      <WindowIcon :name="isShown ? 'chevronDown' : 'chevronRight'" :size="14" />
      <span class="title">{{ t('querybook.title') }}</span>
      <span class="count">{{ n(queries.length) }}</span>
    </button>
    <template v-if="isShown">
      <SavedQueryRow
        v-for="query in queries"
        :key="query.id"
        :query="query"
        :is-shown="query.id === shownId"
        @pick="onPick(query)"
        @edit="onEdit(query)"
        @delete="store.question = { kind: 'delete', link, saved: query }"
      />
      <p v-if="note" :class="{ failure: list?.failure }">{{ note }}</p>
    </template>
  </section>
</template>

<style scoped>
section {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 1px;
  margin-bottom: 4px;
}

.heading {
  justify-content: flex-start;
  min-height: 30px;
  padding: 0 10px 0 6px;
}

.heading svg,
.count {
  color: var(--text-muted);
}

.title {
  flex: 1;
  text-align: left;
}

.count {
  font-weight: 400;
  font-size: 12px;
}

p {
  padding: 4px 10px 6px;
}

p:not(.failure) {
  color: var(--text-muted);
}
</style>
