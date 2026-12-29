<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { isImportable } from '../../composables/hostimport/useHostImport'
import { useFailureText } from '../../composables/useFailureText'
import type { ImportableHost } from '../../types/hostimport/importableHost'

/** One host of the SSH config, with a box to pick it. */
const props = defineProps<{ host: ImportableHost; picked: boolean }>()
const emit = defineEmits<{ toggle: [] }>()

const { t } = useI18n()
const textOf = useFailureText()

const target = computed(() => {
  const { user, address, port } = props.host
  return t('hosts.list.target', { user, address, port })
})
const login = computed(() => {
  const { method, keyPath } = props.host.authentication
  return method === 'key' ? t('hostimport.key', { path: keyPath }) : t('hostimport.password')
})
const obstacle = computed(() => {
  const { problem, savedAs, proxy } = props.host
  if (problem) return textOf(problem)
  if (savedAs) return t('hostimport.saved', { name: savedAs })
  return proxy ? t('hostimport.proxy', { proxy }) : ''
})
</script>

<template>
  <li :data-import="host.name">
    <label>
      <input
        type="checkbox"
        :checked="picked"
        :disabled="!isImportable(host)"
        @change="emit('toggle')"
      />
      <span class="what">
        <strong>{{ host.name }}</strong>
        <span class="detail">{{ target }}</span>
        <span class="detail">{{ login }}</span>
        <span v-if="obstacle" class="obstacle">{{ obstacle }}</span>
      </span>
    </label>
  </li>
</template>

<style scoped>
label {
  display: flex;
  gap: 12px;
  align-items: flex-start;
  padding: 8px 4px;
}

input {
  margin-top: 2px;
}

.what {
  display: grid;
  gap: 2px;
  min-width: 0;
  overflow-wrap: anywhere;
}

.detail {
  color: var(--text-muted);
}
</style>
