<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { targetText } from '../../composables/hosts/hostSearch'
import { useHostAttemptStore } from '../../stores/hosts/useHostAttemptStore'
import type { ShownHostIcon } from '../../types/hosticons/hostIcon'
import type { Host } from '../../types/hosts/host'
import HostIconMark from '../hosticons/HostIconMark.vue'
import WindowIcon from '../icons/WindowIcon.vue'
import HostCardFoot from './HostCardFoot.vue'

/** A saved host of the start screen. All of it connects, except for its small buttons. */
const props = defineProps<{
  host: Host
  icon: ShownHostIcon
  agentAllowed: boolean
  /** Whether Enter in the search field connects to it. */
  current: boolean
  /** The time that "2 minutes ago" is counted from. */
  now: number
}>()
const emit = defineEmits<{ connect: []; edit: [] }>()

const { t } = useI18n()
const attempts = useHostAttemptStore()
const failed = computed(() => attempts.failureOf(props.host.id) !== null)
const settingsText = computed(() => t('hosts.list.edit', { name: props.host.name }))
</script>

<template>
  <li class="host-card" :class="{ current, failed }" :data-card="host.id">
    <button
      type="button"
      class="whole"
      name="connect-card"
      :aria-label="t('hostcards.connect', { name: host.name })"
      @click="emit('connect')"
    />
    <div class="head">
      <span class="tile"><HostIconMark :shown="icon" :size="22" /></span>
      <div class="names">
        <h2>{{ host.name }}</h2>
        <span class="target" :title="targetText(host)">{{ targetText(host) }}</span>
      </div>
    </div>
    <div class="tags">
      <span v-for="tag in host.tags" :key="tag">{{ tag }}</span>
    </div>
    <HostCardFoot
      :host-id="host.id"
      :agent-allowed="agentAllowed"
      :now="now"
      @connect="emit('connect')"
    />
    <button
      type="button"
      class="icon gear"
      name="edit-card"
      :aria-label="settingsText"
      :title="settingsText"
      @click="emit('edit')"
    >
      <WindowIcon name="settings" />
    </button>
  </li>
</template>

<style scoped>
.host-card {
  position: relative;
  display: grid;
  grid-template-rows: auto 1fr auto;
  grid-template-columns: minmax(0, 1fr);
  gap: 12px;
  min-width: 0;
  padding: 14px 14px 10px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: color-mix(in srgb, var(--surface-raised) 65%, var(--surface));
}

.host-card:hover {
  background: var(--surface-raised);
}

.current {
  border-color: var(--you);
}

.failed {
  border-color: var(--danger);
}

/* Under the small buttons, as a button cannot hold others. */
.whole {
  position: absolute;
  inset: 0;
  min-height: 0;
  border: 0;
  border-radius: inherit;
}

.whole:hover:not(:disabled) {
  background: transparent;
}

/* What is over it lets the click through. */
.head,
.tags {
  position: relative;
  pointer-events: none;
}

.head {
  display: flex;
  gap: 12px;
  align-items: center;
  min-width: 0;
  padding-right: 30px;
}

.tile {
  display: grid;
  flex: none;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 10px;
  background: var(--surface);
}

.names {
  display: grid;
  gap: 2px;
  min-width: 0;
}

h2,
.target {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.target {
  color: var(--text-muted);
  font: 400 12px / 1.4 var(--font-terminal);
}

.tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-content: start;
  min-height: 22px;
}

.tags span {
  max-width: 100%;
  padding: 1px 8px;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: 6px;
  font-size: 12px;
  line-height: 18px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.gear {
  position: absolute;
  top: 10px;
  right: 10px;
  width: 28px;
  min-height: 28px;
  opacity: 0;
}

.host-card:is(:hover, :focus-within) .gear {
  opacity: 1;
}

@media (hover: none) {
  .gear {
    opacity: 1;
  }
}

@media (max-width: 760px) {
  .host-card {
    grid-template-rows: auto auto;
    gap: 8px;
  }

  .tags {
    display: none;
  }
}
</style>
