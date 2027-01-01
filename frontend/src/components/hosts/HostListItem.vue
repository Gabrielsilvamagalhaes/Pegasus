<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { targetText } from '../../composables/hosts/hostSearch'
import type { ShownHostIcon } from '../../types/hosticons/hostIcon'
import type { Host } from '../../types/hosts/host'
import AllowedHostMark from '../agentaccess/AllowedHostMark.vue'
import AgentsMdDeletionNote from '../agentsmd/AgentsMdDeletionNote.vue'
import HostIconMark from '../hosticons/HostIconMark.vue'
import WindowIcon from '../icons/WindowIcon.vue'

const props = defineProps<{
  host: Host
  icon: ShownHostIcon
  agentAllowed: boolean
  current: boolean
}>()
const emit = defineEmits<{ connect: []; edit: []; delete: [] }>()

const { t } = useI18n()
const confirming = ref(false)
const actions = computed(() => [
  { name: 'edit', icon: 'settings' as const, label: t('hosts.list.edit', { ...props.host }) },
  { name: 'delete', icon: 'trash' as const, label: t('hosts.list.delete', { ...props.host }) },
])

function onActionClick(name: string): void {
  if (name === 'edit') emit('edit')
  else confirming.value = true
}

function onConfirmDeleteClick(): void {
  confirming.value = false
  emit('delete')
}
</script>

<template>
  <li :data-host="host.id" :class="{ current }">
    <button
      type="button"
      class="connect quiet"
      name="connect"
      :title="t('hosts.list.connect', { target: targetText(host) })"
      @click="emit('connect')"
    >
      <HostIconMark :shown="icon" />
      <strong>{{ host.name }}</strong>
      <span class="tags">{{ host.tags.join(', ') }}</span>
      <AllowedHostMark v-if="agentAllowed" />
      <span v-else class="no-mark" />
    </button>
    <div class="actions">
      <button
        v-for="action in actions"
        :key="action.name"
        type="button"
        class="icon"
        :name="action.name"
        :aria-label="action.label"
        :title="action.label"
        @click="onActionClick(action.name)"
      >
        <WindowIcon :name="action.icon" :size="15" />
      </button>
    </div>
    <div v-if="confirming" class="question" role="alertdialog">
      <span>{{ t('hosts.delete.question', { name: host.name }) }}</span>
      <AgentsMdDeletionNote :host-id="host.id" />
      <button type="button" name="confirm-delete" class="danger small" @click="onConfirmDeleteClick">
        {{ t('hosts.delete.confirm') }}
      </button>
      <button type="button" name="cancel-delete" class="small" @click="confirming = false">
        {{ t('hosts.delete.cancel') }}
      </button>
    </div>
  </li>
</template>

<style scoped>
li {
  position: relative;
  border-radius: var(--radius);
}

li:hover {
  background: color-mix(in srgb, var(--surface-selected) 50%, transparent);
}

.current {
  background: var(--surface-selected);
}

.connect {
  display: flex;
  gap: 10px;
  align-items: center;
  width: 100%;
  min-height: 32px;
  padding: 0 12px;
  font-weight: 500;
  text-align: left;
}

strong {
  flex: 1;
  overflow: hidden;
  font-weight: inherit;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tags {
  max-width: 45%;
  overflow: hidden;
  color: var(--text-muted);
  font-weight: 400;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.no-mark {
  width: 15px;
}

/* Over the tags and only when wanted, so that names keep the room. */
.actions {
  position: absolute;
  top: 2px;
  right: 4px;
  display: flex;
  border-radius: 6px;
  background: var(--surface-selected);
  opacity: 0;
}

.actions button {
  width: 28px;
  min-height: 28px;
  color: var(--text);
}

li:hover .actions,
li:focus-within .actions {
  opacity: 1;
}

.question {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
  padding: 6px 12px 10px;
}

.question span {
  flex: 1 0 100%;
  overflow-wrap: anywhere;
}
</style>
