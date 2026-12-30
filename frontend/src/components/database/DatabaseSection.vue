<script setup lang="ts">
import { computed, inject, onBeforeUnmount, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import { databaseServiceKey } from '../../services/database/databaseService'
import { windowCloseServiceKey } from '../../services/tabs/windowCloseService'
import { useDatabaseStore, waitingChanges } from '../../stores/database/useDatabaseStore'
import WindowIcon from '../icons/WindowIcon.vue'
import ConnectionEntry from './ConnectionEntry.vue'

/** The saved connections to databases, in the sidebar. */

// Optional: a window built without the service offers nothing about databases.
const service = inject(databaseServiceKey, null)
const { t } = useI18n()
const textOf = useFailureText()
const store = useDatabaseStore()
const failureText = computed(() => (store.failure ? textOf(store.failure) : ''))

// The backend asks before it closes a window with changes that are not applied.
const closing = inject(windowCloseServiceKey, null)
const waiting = computed(() =>
  Object.values(store.links).reduce((sum, link) => sum + waitingChanges(link), 0),
)
watch(waiting, (count) => void closing?.noteUnappliedChanges(count))

const stopListening = service?.onEnded((id) => {
  const link = store.links[id]
  if (link?.state === 'open') link.state = 'lost'
})
onBeforeUnmount(() => stopListening?.())
onMounted(() => service && store.load(service))
</script>

<template>
  <nav v-if="service" class="databases" :aria-label="t('database.sidebar.heading')">
    <div class="heading">
      <h2>{{ t('database.sidebar.heading') }}</h2>
      <button
        type="button"
        class="icon"
        name="add-database"
        :aria-label="t('database.sidebar.add')"
        :title="t('database.sidebar.add')"
        @click="store.editing = { connection: null }"
      >
        <WindowIcon name="plus" :size="17" />
      </button>
    </div>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <p v-else-if="!store.connections.length">{{ t('database.sidebar.empty') }}</p>
    <ul>
      <ConnectionEntry
        v-for="connection in store.connections"
        :key="connection.id"
        :connection="connection"
        :link="store.links[connection.id] ?? null"
        :service="service"
      />
    </ul>
  </nav>
</template>

<style scoped>
.databases {
  display: flex;
  flex: 1 1 0;
  flex-direction: column;
  gap: 4px;
  min-height: 200px;
}

.heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 4px 0 12px;
}

h2 {
  color: var(--text-muted);
  font-size: 13px;
}

p {
  padding: 0 12px;
}

p:not(.failure) {
  color: var(--text-muted);
}

ul {
  display: grid;
  flex: 1 1 0;
  grid-template-columns: minmax(0, 1fr);
  gap: 1px;
  align-content: start;
  min-height: 0;
  padding: 0;
  overflow-y: auto;
  list-style: none;
}
</style>
