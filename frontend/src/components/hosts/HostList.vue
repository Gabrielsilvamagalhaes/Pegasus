<script setup lang="ts">
import { computed, inject, onMounted, ref, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAllowedHosts } from '../../composables/agentaccess/useAllowedHosts'
import { useHostIcons } from '../../composables/hosticons/useHostIcons'
import { useFailureText } from '../../composables/useFailureText'
import { agentAccessServiceKey } from '../../services/agentaccess/agentAccessService'
import { hostIconServiceKey } from '../../services/hosticons/hostIconService'
import { hostServiceKey } from '../../services/hosts/hostService'
import { injectRequired } from '../../services/injectRequired'
import { useHostIconStore } from '../../stores/hosticons/useHostIconStore'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { HostId } from '../../types/hosts/host'
import HostImportDialog from '../hostimport/HostImportDialog.vue'
import WindowIcon from '../icons/WindowIcon.vue'
import HostFilter from './HostFilter.vue'
import HostListItem from './HostListItem.vue'

const { t } = useI18n()
const textOf = useFailureText()
const service = injectRequired(hostServiceKey)
const store = useHostStore()
const icons = useHostIconStore()
useHostIcons(injectRequired(hostIconServiceKey))
// Optional, as in AgentAccessSection.vue: without it no host is marked.
const access = inject(agentAccessServiceKey, null)
const allowed = access ? useAllowedHosts(access) : shallowRef<ReadonlySet<HostId>>(new Set())
const isImporting = ref(false)

const failureText = computed(() => (store.failure ? textOf(store.failure) : ''))
const emptyText = computed(() => {
  if (store.visibleHosts.length || store.failure) return ''
  return t(store.hosts.length ? 'hosts.list.noMatch' : 'hosts.list.empty')
})

onMounted(() => store.load(service))
</script>

<template>
  <nav class="hosts" :aria-label="t('hosts.list.title')">
    <div class="heading">
      <h2>{{ t('hosts.list.title') }}</h2>
      <button
        type="button"
        class="icon import"
        name="open-import"
        :aria-label="t('hostimport.open')"
        :title="t('hostimport.open')"
        @click="isImporting = true"
      >
        <WindowIcon name="download" :size="17" />
      </button>
      <button
        type="button"
        class="icon"
        name="add-host"
        :aria-label="t('hosts.list.add')"
        :title="t('hosts.list.add')"
        @click="store.openEditor(null)"
      >
        <WindowIcon name="plus" :size="17" />
      </button>
    </div>
    <HostFilter v-if="store.hosts.length" />
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <p v-if="emptyText" class="empty">{{ emptyText }}</p>
    <ul data-glass-rows="li">
      <HostListItem
        v-for="host in store.visibleHosts"
        :key="host.id"
        :host="host"
        :icon="icons.iconOf(host.id)"
        :agent-allowed="allowed.has(host.id)"
        :current="store.editing?.host?.id === host.id"
        @connect="store.requestConnect(host)"
        @edit="store.openEditor(host)"
        @delete="store.remove(service, host.id)"
      />
    </ul>
    <HostImportDialog v-model:open="isImporting" @imported="store.load(service)" />
  </nav>
</template>

<style scoped>
/* At least a few hosts show in a short window, where the whole sidebar scrolls. */
.hosts {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  gap: 4px;
  min-height: 160px;
}

.heading {
  display: flex;
  align-items: center;
  padding: 0 4px 0 12px;
}

.import {
  margin-left: auto;
}

h2 {
  color: var(--text-muted);
  font-size: 13px;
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

p {
  padding: 0 12px;
}

.empty {
  color: var(--text-muted);
}
</style>
