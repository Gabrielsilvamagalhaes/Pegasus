<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { savesAsRoot } from '../../composables/files/rootTexts'
import { nameOf } from '../../services/files/filePath'
import { shownText } from '../../services/files/shownText'
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'
import type { OpenFile } from '../../types/files/openFile'
import WindowIcon from '../icons/WindowIcon.vue'
import FileKindIcon from './FileKindIcon.vue'

/** A tab for each open file, and the button that saves the one in front. */
const props = defineProps<{ files: readonly OpenFile[]; shown: OpenFile | null }>()
const emit = defineEmits<{ show: [file: OpenFile]; close: [file: OpenFile]; save: [] }>()

const { t } = useI18n()
const shortcuts = useShortcutStore()
const isSudo = computed(() => props.shown !== null && savesAsRoot(props.shown))
const saveText = computed(() => t(isSudo.value ? 'files.sudo.button' : 'files.editor.save'))
const saveTitle = computed(() => {
  const keys = shortcuts.bindings.saveFile[0]
  const action = saveText.value
  return keys ? t('files.editor.withKeys', { action, keys }) : action
})
const titleOf = (file: OpenFile) => shownText(nameOf(file.path))
</script>

<template>
  <div class="strip">
    <div class="list" data-glass-thumb role="tablist" :aria-label="t('files.editor.tabs')">
      <div
        v-for="file in files"
        :key="file.id"
        class="tab"
        data-glass-tab
        :class="{ shown: file === shown }"
        @auxclick.middle.prevent="emit('close', file)"
      >
        <button
          type="button"
          class="open"
          role="tab"
          name="show-file"
          :aria-selected="file === shown"
          :title="shownText(file.path)"
          @click="emit('show', file)"
        >
          <FileKindIcon :name="nameOf(file.path)" />
          <span class="title">{{ titleOf(file) }}</span>
          <span
            v-if="file.isChanged"
            class="dot"
            role="img"
            :aria-label="t('files.editor.unsaved')"
            :title="t('files.editor.unsaved')"
          />
        </button>
        <button
          v-if="file === shown"
          type="button"
          class="icon close"
          name="close-file"
          :aria-label="t('files.editor.close', { name: titleOf(file) })"
          :title="t('files.editor.close', { name: titleOf(file) })"
          @click="emit('close', file)"
        >
          <WindowIcon name="close" :size="17" />
        </button>
      </div>
    </div>
    <button
      type="button"
      class="primary small"
      name="save-file"
      :disabled="!shown?.isChanged || shown.isBusy"
      :title="saveTitle"
      @click="emit('save')"
    >
      <WindowIcon v-if="isSudo" name="shield" :size="15" />
      {{ saveText }}
    </button>
  </div>
</template>

<style scoped>
.strip {
  display: flex;
  flex: none;
  gap: 8px;
  align-items: center;
  height: 38px;
  padding-right: 8px;
  background: var(--surface-raised);
}

.list {
  display: flex;
  flex: 1;
  height: 100%;
  min-width: 0;
  overflow-x: auto;
  scrollbar-width: none;
}

.tab {
  display: flex;
  flex: none;
  align-items: center;
  max-width: 240px;
  color: var(--text-muted);
}

.shown {
  padding-right: 4px;
  background: var(--surface);
  color: var(--text);
}

.open {
  flex: 1;
  height: 100%;
  min-width: 0;
  padding: 0 14px;
  border: 0;
  border-radius: 0;
  color: inherit;
  font-weight: 400;
}

.open:focus-visible {
  outline-offset: -2px;
}

.shown .open {
  padding-right: 6px;
  font-weight: 600;
}

.title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: pre;
}

.dot {
  flex: none;
  width: 8px;
  height: 8px;
  border-radius: 4px;
  background: var(--you);
}

.close {
  width: 28px;
  min-height: 28px;
  color: var(--text);
}

.primary {
  flex: none;
  padding: 0 12px;
  font-size: 13px;
}
</style>
