<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { ServerPort } from '../../types/serverports/serverPort'

/** A port of the server that is not open here. */
defineProps<{ port: ServerPort; opening: boolean }>()
const emit = defineEmits<{ open: [] }>()

const { t } = useI18n()
</script>

<template>
  <div class="listening" :data-listening-port="port.port">
    <span class="number">{{ port.port }}</span>
    <span class="name" :class="{ unknown: !port.name }" :title="port.name || undefined">
      {{ port.name || t('serverports.unnamed') }}
    </span>
    <span v-if="opening" class="unknown" role="status">{{ t('serverports.openingShort') }}</span>
    <button
      v-else
      type="button"
      class="small"
      name="open-port"
      :aria-label="t('serverports.openPort', { port: port.port })"
      @click="emit('open')"
    >
      {{ t('serverports.open') }}
    </button>
  </div>
</template>

<style scoped>
.listening {
  display: flex;
  gap: 10px;
  align-items: center;
  min-height: 36px;
  padding: 2px 10px 2px 14px;
}

.number {
  flex: 0 0 44px;
  font: 400 12px / 1.4 var(--font-terminal);
}

.name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.unknown {
  color: var(--text-muted);
}
</style>
