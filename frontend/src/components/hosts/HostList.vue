<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import { hostServiceKey } from '../../services/hosts/hostService'
import { injectRequired } from '../../services/injectRequired'
import { useHostStore } from '../../stores/hosts/useHostStore'
import HostFilters from './HostFilters.vue'
import HostListItem from './HostListItem.vue'

const { t } = useI18n()
const textOf = useFailureText()
const service = injectRequired(hostServiceKey)
const store = useHostStore()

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
      <button type="button" name="add-host" @click="store.openEditor(null)">
        {{ t('hosts.list.add') }}
      </button>
    </div>
    <HostFilters />
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <p v-if="emptyText" class="empty">{{ emptyText }}</p>
    <ul>
      <HostListItem
        v-for="host in store.visibleHosts"
        :key="host.id"
        :host="host"
        @connect="store.requestConnect(host)"
        @edit="store.openEditor(host)"
        @delete="store.remove(service, host.id)"
      />
    </ul>
  </nav>
</template>

<style scoped>
.hosts {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 240px;
  height: 100%;
  padding: 10px;
  border-right: 1px solid var(--border);
}

.heading {
  display: flex;
  gap: 8px;
  align-items: center;
  justify-content: space-between;
}

h2 {
  margin: 0;
  font-size: 14px;
}

button {
  padding: 4px 10px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: transparent;
}

ul {
  flex: 1;
  min-height: 0;
  margin: 0;
  padding: 0;
  overflow-y: auto;
  list-style: none;
}

.failure {
  color: var(--danger);
  overflow-wrap: anywhere;
}

.empty {
  color: var(--text-muted);
}
</style>
