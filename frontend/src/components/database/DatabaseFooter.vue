<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDatabasePlace } from '../../composables/database/useDatabasePlace'
import { pageRows } from '../../composables/database/useTableRows'
import type { DatabaseConnection } from '../../types/database/connection'
import type { DatabaseDocument, DatabaseLink } from '../../types/database/document'
import MysqlLogo from '../icons/MysqlLogo.vue'
import WindowIcon from '../icons/WindowIcon.vue'

/** Where the user is, which rows show, and whether anything can be changed. */
const props = defineProps<{
  link: DatabaseLink
  connection: DatabaseConnection
  document: DatabaseDocument | null
}>()
const emit = defineEmits<{ turn: [offset: number]; readOnly: [isReadOnly: boolean] }>()

const { t, n } = useI18n()
const { serverOf } = useDatabasePlace()

const table = computed(() => {
  const { document } = props
  return document?.kind === 'table' && document.part === 'rows' ? document : null
})
const server = computed(() => serverOf(props.connection))
const way = computed(() =>
  props.connection.reach === 'direct'
    ? t('database.footer.direct')
    : t('database.footer.throughServer', { server: server.value }),
)
const login = computed(() => {
  const { document, connection } = props
  const inUse = document?.kind === 'table' ? document.ref.database : document?.database
  const database = inUse || connection.database
  return database ? t('database.footer.login', { user: connection.user, database }) : connection.user
})
/** "8.4.3-log" says more than there is a use for. */
const version = computed(() => {
  const { server: answered } = props.link
  if (!answered) return ''
  return `${answered.product} ${/^\d+\.\d+/.exec(answered.version)?.[0] ?? answered.version}`
})
const range = computed(() => {
  if (!table.value || table.value.isLoading) return ''
  const { offset, rows, total, hasMore } = table.value
  if (!rows.length) return t('database.pages.none')
  const shown = { from: n(offset + 1), to: n(offset + rows.length) }
  if (total !== null && total >= 0) return t('database.pages.range', { ...shown, total: n(total) })
  return t(hasMore ? 'database.pages.open' : 'database.pages.last', shown)
})
const canTurn = computed(() => props.link.state === 'open' && !table.value?.isLoading)
const pages = computed(() => {
  const { offset = 0, hasMore = false } = table.value ?? {}
  return [
    { name: 'previous', icon: 'chevronLeft', offset: offset - pageRows, isThere: offset > 0 },
    { name: 'next', icon: 'chevronRight', offset: offset + pageRows, isThere: hasMore },
  ] as const
})
</script>

<template>
  <footer>
    <span class="chip" :title="way">
      <WindowIcon class="server" name="server" :size="14" />
      <span>{{ server }}</span>
    </span>
    <span class="chip roomy">
      <MysqlLogo :size="15" />
      <span>{{ login }}</span>
    </span>
    <span class="roomy muted">{{ version }}</span>
    <strong v-if="link.notice" role="status" :title="link.notice">{{ link.notice }}</strong>
    <span class="space" />
    <template v-if="table">
      <span class="muted">{{ range }}</span>
      <button
        v-for="page in pages"
        :key="page.name"
        type="button"
        class="icon"
        :name="`${page.name}-rows`"
        :disabled="!canTurn || !page.isThere"
        :aria-label="t(`database.pages.${page.name}`)"
        :title="t(`database.pages.${page.name}`)"
        @click="emit('turn', page.offset)"
      >
        <WindowIcon :name="page.icon" />
      </button>
    </template>
    <button
      type="button"
      class="quiet switch"
      role="switch"
      name="read-only"
      :aria-checked="connection.readOnly"
      @click="emit('readOnly', !connection.readOnly)"
    >
      <span class="track" aria-hidden="true" />
      {{ t('database.footer.readOnly') }}
    </button>
  </footer>
</template>

<style scoped>
footer {
  container-type: inline-size;
  display: flex;
  flex: none;
  gap: 6px;
  align-items: center;
  min-height: 44px;
  padding: 7px 10px;
  border-top: 1px solid var(--border);
  background: var(--surface-raised);
  white-space: nowrap;
}

.chip {
  display: flex;
  flex: 0 1 auto;
  gap: 7px;
  align-items: center;
  min-width: 0;
  height: 28px;
  padding: 0 10px;
  border-radius: 7px;
  background: var(--surface-selected);
  font: 12px var(--font-terminal);
  font-variant-ligatures: none;
}

.chip span,
strong,
.muted {
  overflow: hidden;
  text-overflow: ellipsis;
}

.server {
  color: var(--text-muted);
}

.muted {
  min-width: 0;
  padding-left: 6px;
  color: var(--text-muted);
}

strong {
  min-width: 0;
  padding-left: 6px;
  font-weight: 600;
}

.space {
  flex: 1 1 0;
}

.icon {
  width: 28px;
  min-height: 28px;
}

.switch {
  min-height: 28px;
  padding: 0 6px;
}

.track {
  position: relative;
  width: 30px;
  height: 18px;
  border: 1px solid var(--field-border);
  border-radius: 9px;
}

.track::after {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 12px;
  height: 12px;
  border-radius: 6px;
  background: var(--text-muted);
  content: "";
  transition: transform 140ms;
}

[aria-checked="true"] .track {
  border-color: var(--you);
  background: var(--you);
}

[aria-checked="true"] .track::after {
  background: var(--text-on-color);
  transform: translateX(12px);
}

@container (max-width: 760px) {
  .roomy {
    display: none;
  }
}
</style>
