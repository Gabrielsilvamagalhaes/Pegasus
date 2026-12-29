<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { IconName } from '../icons/iconShapes'
import WindowIcon from '../icons/WindowIcon.vue'

/** The name of the host and what can be done with its files. */
defineProps<{ host: string; disabled: boolean }>()
const emit = defineEmits<{ newFile: []; newFolder: []; upload: []; refresh: [] }>()

const { t } = useI18n()
const actions: readonly { key: string; icon: IconName; run: () => void }[] = [
  { key: 'newFile', icon: 'filePlus', run: () => emit('newFile') },
  { key: 'newFolder', icon: 'folderPlus', run: () => emit('newFolder') },
  { key: 'upload', icon: 'upload', run: () => emit('upload') },
  { key: 'refresh', icon: 'refresh', run: () => emit('refresh') },
]
</script>

<template>
  <div class="heading">
    <h2 :title="host">{{ host }}</h2>
    <button
      v-for="{ key, icon, run } in actions"
      :key="key"
      type="button"
      class="icon"
      :name="`files-${key}`"
      :disabled="disabled"
      :aria-label="t(`files.panel.${key}`)"
      :title="t(`files.panel.${key}`)"
      @click="run"
    >
      <WindowIcon :name="icon" :size="17" />
    </button>
  </div>
</template>

<style scoped>
.heading {
  display: flex;
  flex: none;
  align-items: center;
  padding: 0 0 0 12px;
}

h2 {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.icon {
  width: 28px;
  min-height: 28px;
}
</style>
