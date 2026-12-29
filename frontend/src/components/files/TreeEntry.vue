<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { shortSize } from '../../services/files/fileSize'
import { shownText } from '../../services/files/shownText'
import type { EntryRow } from '../../types/files/folderTree'
import type { IconName } from '../icons/iconShapes'
import WindowIcon from '../icons/WindowIcon.vue'

/** One entry of the tree. `here` says that the terminal is in this folder. */
const props = defineProps<{ row: EntryRow; current: boolean; here: boolean }>()
const emit = defineEmits<{ open: []; menu: [x: number, y: number] }>()

const { t } = useI18n()
const entry = computed(() => props.row.entry)
const isFolder = computed(() => entry.value.kind === 'folder')
const name = computed(() => shownText(entry.value.name))
const archive = /\.(7z|bz2|gz|rar|tar|tgz|xz|zip|zst)$/i
const icon = computed((): IconName => {
  if (isFolder.value) return 'folder'
  return archive.test(entry.value.name) ? 'archive' : 'file'
})

function onMoreClick(event: MouseEvent): void {
  const box = (event.currentTarget as HTMLElement).getBoundingClientRect()
  emit('menu', box.left, box.bottom)
}
</script>

<template>
  <!-- biome-ignore lint/a11y/useFocusableInteractive: the tree has the focus and names this -->
  <!-- biome-ignore lint/a11y/useKeyWithClickEvents: the tree listens to the keys -->
  <div
    class="entry"
    :class="{ current }"
    role="treeitem"
    :aria-level="row.level"
    :aria-posinset="row.position"
    :aria-setsize="row.count"
    :aria-selected="current"
    :aria-expanded="isFolder ? row.isUnfolded : undefined"
    :title="name"
    :style="{ '--level': row.level - 1 }"
    @click="emit('open')"
    @contextmenu.prevent.stop="emit('menu', $event.clientX, $event.clientY)"
  >
    <span class="fold">
      <WindowIcon v-if="isFolder" :name="row.isUnfolded ? 'chevronDown' : 'chevronRight'" :size="14" />
    </span>
    <WindowIcon class="kind" :class="{ folder: isFolder }" :name="icon" :size="15" />
    <span class="name">{{ name }}</span>
    <WindowIcon v-if="entry.isLink" class="mark" name="link" :size="13" :label="t('files.tree.link')" />
    <span class="space" />
    <WindowIcon v-if="here" class="here" name="promptLine" :size="15" :label="t('files.tree.here')" />
    <span v-if="entry.kind === 'file'" class="size">{{ shortSize(entry.size) }}</span>
    <button
      type="button"
      class="icon more"
      name="entry-menu"
      tabindex="-1"
      :aria-label="t('files.tree.more', { name })"
      :title="t('files.tree.more', { name })"
      @click.stop="onMoreClick"
    >
      <WindowIcon name="more" :size="16" />
    </button>
  </div>
</template>

<style scoped>
.entry {
  position: relative;
  display: flex;
  gap: 6px;
  align-items: center;
  height: 26px;
  padding: 0 8px 0 calc(6px + 16px * var(--level));
  border-radius: 6px;
  cursor: default;
  user-select: none;
}

.entry:hover {
  background: color-mix(in srgb, var(--surface-selected) 50%, transparent);
}

.current,
.current:hover {
  background: var(--surface-selected);
}

.fold {
  display: flex;
  flex: 0 0 14px;
}

.fold,
.kind,
.mark,
.size {
  color: var(--text-muted);
}

.folder,
.here {
  color: var(--you);
}

.name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: pre;
}

.space {
  flex: 1;
}

/* Left of the button for the menu, which comes over the end of the line. */
.here {
  margin-right: 8px;
}

.size {
  flex: none;
  font: 11.5px var(--font-terminal);
}

/* Over the size and only when wanted, so that names keep the room. */
.more {
  position: absolute;
  right: 4px;
  width: 24px;
  min-height: 22px;
  background: var(--surface-selected);
  color: var(--text);
  opacity: 0;
}

.entry:hover .more,
.current .more:focus-visible,
[role="tree"]:focus-within .current .more {
  opacity: 1;
}
</style>
