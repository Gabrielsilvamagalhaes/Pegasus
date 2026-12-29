<script setup lang="ts">
import { computed } from 'vue'
import { useFileIcon } from '../../composables/files/useFileIcon'
import type { FileKind } from '../../types/files/files'
import type { IconName } from '../icons/iconShapes'
import WindowIcon from '../icons/WindowIcon.vue'

/** The icon of a file or folder, as the user chose them. Decoration: its name is beside it. */
const props = withDefaults(
  defineProps<{ name: string; kind?: FileKind; isUnfolded?: boolean }>(),
  { kind: 'file', isUnfolded: false },
)

const address = useFileIcon(() => ({
  name: props.name,
  kind: props.kind,
  isUnfolded: props.isUnfolded,
}))
const archive = /\.(7z|bz2|gz|rar|tar|tgz|xz|zip|zst)$/i
const lineIcon = computed((): IconName => {
  if (props.kind === 'folder') return 'folder'
  return archive.test(props.name) ? 'archive' : 'file'
})
</script>

<template>
  <img v-if="address" :src="address" alt="" width="16" height="16" draggable="false" />
  <WindowIcon v-else class="line" :class="{ folder: kind === 'folder' }" :name="lineIcon" :size="16" />
</template>

<style scoped>
img {
  flex: none;
}

.line {
  color: var(--text-muted);
}

.folder {
  color: var(--you);
}
</style>
