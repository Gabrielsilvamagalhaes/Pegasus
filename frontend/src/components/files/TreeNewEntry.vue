<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, useId, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { EntryNaming } from '../../composables/files/useEntryNaming'
import { useNewEntryMessage } from '../../composables/files/useNewEntryMessage'
import type { FolderTree, NewRow } from '../../types/files/folderTree'
import WindowIcon from '../icons/WindowIcon.vue'

/** The line of the tree where the name of a new entry is typed. */
const props = defineProps<{ row: NewRow; tree: FolderTree; naming: EntryNaming }>()

const { t } = useI18n()
const messageId = useId()
const field = useTemplateRef<HTMLInputElement>('field')
const { draft, failure, isBusy } = props.naming
const { verdict, message, isWrong } = useNewEntryMessage(
  props.naming,
  () => props.tree,
  () => props.row.entry.folder,
)
const canCreate = computed(() => verdict.value.state === 'fits')

const takeKeys = () => field.value?.focus()
onMounted(takeKeys)
watch(failure, (failed) => failed && nextTick(takeKeys))

// A field that goes away, as when the tree scrolls, loses the keys too. That is no answer.
let isLeaving = false
onBeforeUnmount(() => {
  isLeaving = true
})

function onEnter(event: KeyboardEvent): void {
  // Enter also ends the composition of a character.
  if (canCreate.value && !event.isComposing) void props.naming.answer(draft.value)
}

/** A click elsewhere creates the entry, as in other editors, unless something is wrong. */
function onBlur(): void {
  // The field keeps its place when the whole window loses the keys.
  if (isLeaving || isBusy.value || document.activeElement === field.value) return
  if (canCreate.value && !failure.value) void props.naming.answer(draft.value)
  else props.naming.cancel()
}
</script>

<template>
  <!-- biome-ignore lint/a11y/useFocusableInteractive: the field in it has the focus -->
  <div
    class="new"
    role="treeitem"
    :aria-level="row.level"
    :style="{ '--level': row.level - 1 }"
    @contextmenu.stop
  >
    <WindowIcon
      class="kind"
      :class="{ folder: row.entry.kind === 'folder' }"
      :name="row.entry.kind"
      :size="15"
    />
    <div class="field" :class="{ wrong: isWrong }">
      <input
        ref="field"
        v-model="draft"
        name="new-entry-name"
        autocomplete="off"
        autocapitalize="off"
        spellcheck="false"
        :readonly="isBusy"
        :aria-label="t(`files.newEntry.${row.entry.kind}`)"
        :aria-invalid="isWrong"
        :aria-describedby="message ? messageId : undefined"
        @input="failure = null"
        @keydown.enter.stop.prevent="onEnter"
        @keydown.esc.stop.prevent="naming.cancel()"
        @blur="onBlur"
      >
      <p v-if="message" :id="messageId" role="status">{{ message }}</p>
    </div>
  </div>
</template>

<style scoped>
.new {
  display: flex;
  gap: 6px;
  align-items: center;
  height: 26px;
  /* Under the icons of the entries, which have the arrow of a folder before them. */
  padding: 0 6px 0 calc(26px + 16px * var(--level));
}

.kind {
  flex: none;
  color: var(--text-muted);
}

.folder {
  color: var(--you);
}

.field {
  --edge: var(--you);

  position: relative;
  flex: 1;
  min-width: 0;
}

.wrong {
  --edge: var(--danger);
}

input {
  width: 100%;
  height: 24px;
  min-height: 0;
  padding: 0 6px;
  border-color: var(--edge);
  border-radius: 5px;
}

input:focus-visible {
  outline: none;
}

/* Over the lines below, whose place it does not change. */
p {
  position: absolute;
  z-index: 2;
  top: 23px;
  right: 0;
  left: 0;
  padding: 5px 9px;
  border: 1px solid var(--edge);
  border-radius: 0 0 6px 6px;
  background: var(--surface);
  color: var(--text-muted);
  font-size: 12px;
  overflow-wrap: anywhere;
}

.wrong p {
  color: var(--danger);
}
</style>
