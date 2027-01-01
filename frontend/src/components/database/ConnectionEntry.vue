<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDatabaseLeaving } from '../../composables/database/useDatabaseLeaving'
import { useDatabaseLinks } from '../../composables/database/useDatabaseLinks'
import { useDatabasePlace } from '../../composables/database/useDatabasePlace'
import type { DatabaseService } from '../../services/database/databaseService'
import { useDatabaseStore } from '../../stores/database/useDatabaseStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { databaseViewId } from '../../stores/tabs/useViewTabStore'
import type { DatabaseConnection } from '../../types/database/connection'
import type { DatabaseLink } from '../../types/database/document'
import AllowedHostMark from '../agentaccess/AllowedHostMark.vue'
import MysqlLogo from '../icons/MysqlLogo.vue'
import WindowIcon from '../icons/WindowIcon.vue'
import DatabaseTree from './DatabaseTree.vue'

/** A saved connection, with its tables under it while it is in use. */
const props = defineProps<{
  connection: DatabaseConnection
  link: DatabaseLink | null
  service: DatabaseService
}>()

const { t } = useI18n()
const { detailOf } = useDatabasePlace()
const store = useDatabaseStore()
const tabs = useTabStore()
const links = useDatabaseLinks(props.service)
const leaving = useDatabaseLeaving(props.service)
const isShut = ref(false)

const isInFront = computed(() => tabs.activeViewId === databaseViewId(props.connection.id))
const hasTree = computed(() => ['open', 'lost'].includes(props.link?.state ?? ''))
const isExpanded = computed(() => hasTree.value && !isShut.value)

/** The first click opens it, the next shows its tab, and one more folds the tables. */
function onConnectionClick(): void {
  const { connection, link } = props
  if (!link) {
    isShut.value = false
    void links.connect(connection.id)
  } else if (isInFront.value) isShut.value = !isShut.value
  else {
    isShut.value = false
    tabs.showView(databaseViewId(connection.id))
  }
}
</script>

<template>
  <li :data-connection="connection.id">
    <div class="row" :class="{ current: isInFront && !link?.shownId }">
      <button
        type="button"
        class="open quiet"
        name="open-connection"
        :aria-expanded="isExpanded"
        @click="onConnectionClick"
      >
        <WindowIcon class="twist" :name="isExpanded ? 'chevronDown' : 'chevronRight'" :size="14" />
        <MysqlLogo />
        <span class="names">
          <strong>{{ connection.name }}</strong>
          <span>{{ detailOf(connection) }}</span>
        </span>
        <AllowedHostMark v-if="connection.agentAllowed" />
      </button>
      <div class="actions" :class="{ kept: link }">
        <button
          type="button"
          class="icon"
          name="edit-connection"
          :aria-label="t('database.sidebar.edit', { name: connection.name })"
          :title="t('database.sidebar.edit', { name: connection.name })"
          @click="store.editing = { connection }"
        >
          <WindowIcon name="pencil" :size="15" />
        </button>
        <button
          v-if="link"
          type="button"
          class="icon"
          name="disconnect"
          :aria-label="t('database.sidebar.disconnect', { name: connection.name })"
          :title="t('database.sidebar.disconnect', { name: connection.name })"
          @click="leaving.disconnect(connection.id)"
        >
          <WindowIcon name="leave" :size="15" />
        </button>
      </div>
    </div>
    <DatabaseTree v-if="link && isExpanded" :link="link" :service="service" />
  </li>
</template>

<style scoped>
.row {
  position: relative;
  display: flex;
  align-items: center;
  border-radius: var(--radius);
}

.row:hover {
  background: color-mix(in srgb, var(--surface-selected) 50%, transparent);
}

.current,
.current:hover {
  background: var(--surface-selected);
}

.open {
  flex: 1;
  justify-content: flex-start;
  min-width: 0;
  min-height: 42px;
  padding: 0 10px;
  font-weight: 400;
  text-align: left;
}

.open:hover:not(:disabled) {
  background: transparent;
}

.twist {
  color: var(--text-muted);
}

.names {
  display: grid;
  flex: 1;
  min-width: 0;
  line-height: 1.35;
}

.names > * {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

strong {
  font-weight: 600;
}

.names span {
  color: var(--text-muted);
  font-size: 12px;
}

/* Those of a connection in use are always there. */
.actions {
  display: flex;
  flex: none;
  padding-right: 4px;
}

.actions:not(.kept) {
  position: absolute;
  right: 0;
  border-radius: 6px;
  background: var(--surface-selected);
  opacity: 0;
}

li:hover .actions,
.row:focus-within .actions {
  opacity: 1;
}

.actions button {
  width: 28px;
  min-height: 28px;
}
</style>
