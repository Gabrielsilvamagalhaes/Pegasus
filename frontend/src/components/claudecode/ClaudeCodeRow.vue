<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import ClaudeMark from '../icons/ClaudeMark.vue'

const props = defineProps<{
  attention: boolean
  connected: boolean
  registered: boolean
  connecting: boolean
}>()
const emit = defineEmits<{ press: [] }>()

const { t } = useI18n()
const text = computed(() => {
  if (props.connecting) return t('claudecode.row.connecting')
  if (props.attention) return t('claudecode.row.attention')
  if (props.connected) return t('claudecode.row.connected')
  return t(props.registered ? 'claudecode.row.noAgent' : 'claudecode.row.setUp')
})
</script>

<template>
  <button
    type="button"
    class="quiet"
    name="open-claude-code"
    :class="{ attention }"
    @click="emit('press')"
  >
    <ClaudeMark :size="18" />
    <span role="status">{{ text }}</span>
  </button>
</template>

<style scoped>
button {
  gap: 12px;
  justify-content: flex-start;
  min-height: 32px;
  padding: 0 12px;
  color: var(--text-muted);
  font-weight: 400;
}

.attention {
  color: var(--danger);
}
</style>
