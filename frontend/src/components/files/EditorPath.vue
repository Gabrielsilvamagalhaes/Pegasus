<script setup lang="ts">
import { useSudoLine } from '../../composables/files/useSudoLine'
import { shownText } from '../../services/files/shownText'
import type { OpenFile } from '../../types/files/openFile'
import WindowIcon from '../icons/WindowIcon.vue'

/** Where the file in front is, and whether saving it uses sudo. */
const props = defineProps<{ file: OpenFile; user: string }>()
const sudo = useSudoLine(
  () => props.file,
  () => props.user,
)
</script>

<template>
  <div class="place">
    <p class="path" :title="shownText(file.path)">{{ shownText(file.path) }}</p>
    <p v-if="sudo" class="sudo" :class="{ done: sudo.isDone }" role="status">
      <WindowIcon :name="sudo.isDone ? 'done' : 'shield'" :size="14" />
      {{ sudo.text }}
    </p>
  </div>
</template>

<style scoped>
.place {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 2px 16px;
  align-items: center;
  padding: 6px 14px;
  line-height: 1.4;
}

.path {
  overflow: hidden;
  color: var(--text-muted);
  font: 12px / 1.4 var(--font-terminal);
  text-overflow: ellipsis;
  white-space: pre;
}

.sudo {
  display: flex;
  gap: 6px;
  align-items: center;
  font-size: 12.5px;
}

.done {
  color: var(--success);
}
</style>
