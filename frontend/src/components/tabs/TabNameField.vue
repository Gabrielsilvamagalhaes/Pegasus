<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useId, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOwnTabName, useTabName } from '../../composables/tabs/useTabName'
import { useTabRenaming } from '../../composables/tabs/useTabRenaming'
import { terminalFieldOf } from '../../services/terminal/terminalField'
import { useTabStore } from '../../stores/tabs/useTabStore'
import { longestTabName, type SessionTab } from '../../types/tabs/tab'

/** The row of a tab while its name is typed. Left empty, the tab gets its own name back. */
const props = defineProps<{ tab: SessionTab }>()

const { t } = useI18n()
const hintId = useId()
const tabs = useTabStore()
const { finish } = useTabRenaming()
const field = useTemplateRef<HTMLInputElement>('field')
const ownName = useOwnTabName()(props.tab)
const draft = ref(useTabName()(props.tab))
const hint = computed(() =>
  draft.value.trim() ? t('tabs.rename.hint') : t('tabs.rename.empty', { name: ownName }),
)
const before = document.activeElement
// Read now. False after a double click, which leaves the focus on the row. True in a terminal.
const isFromKeys = before?.matches(':focus-visible') ?? false

onMounted(() => {
  field.value?.focus()
  field.value?.select()
})

// A field that goes away loses the keys too. That is no answer.
let isLeaving = false
onBeforeUnmount(() => {
  isLeaving = true
})

function save(): void {
  const name = draft.value.trim()
  tabs.rename(props.tab.tabId, name === ownName ? '' : name)
}

/** What gets the keys back: what had them, and after a click on the row in front its terminal. */
function nextWithKeys(list: Element | null | undefined): HTMLElement | null | undefined {
  const { tabId } = props.tab
  const row = list?.querySelector<HTMLElement>(`[data-tab="${tabId}"] [role=tab]`)
  const isBack = before instanceof HTMLElement && before.isConnected && before !== document.body
  if (isBack && isFromKeys) return before
  const isInFront = tabs.activeTabId === tabId && !tabs.activeViewId
  return (isInFront && terminalFieldOf(tabId)) || row
}

function leave(): void {
  isLeaving = true
  const list = field.value?.closest('[role=tablist]')
  finish()
  requestAnimationFrame(() => nextWithKeys(list)?.focus())
}

function onEnter(event: KeyboardEvent): void {
  // Enter also ends the composition of a character.
  if (event.isComposing) return
  save()
  leave()
}

/** A click elsewhere saves, as in the tree of the files. */
function onBlur(): void {
  // The field keeps its place when the whole window loses the keys.
  if (isLeaving || document.activeElement === field.value) return
  save()
  finish()
}
</script>

<template>
  <div class="naming">
    <slot />
    <div class="lines">
      <input
        ref="field"
        v-model="draft"
        name="tab-name"
        :maxlength="longestTabName"
        autocomplete="off"
        autocapitalize="off"
        spellcheck="false"
        :placeholder="ownName"
        :aria-label="t('tabs.rename.field')"
        :aria-describedby="hintId"
        @pointerdown.stop
        @contextmenu.stop
        @keydown.enter.stop.prevent="onEnter"
        @keydown.esc.stop.prevent="leave"
        @blur="onBlur"
      >
      <p :id="hintId">{{ hint }}</p>
    </div>
  </div>
</template>

<style scoped>
/* As tall as TabRow.vue, so that the rows below stay where they are. */
.naming {
  display: flex;
  gap: 6px;
  align-items: center;
  min-height: 48px;
  padding: 0 8px 0 12px;
  border-radius: var(--radius);
}

.active {
  background: var(--surface-selected);
}

.lines {
  display: grid;
  flex: 1;
  gap: 1px;
  min-width: 0;
}

input {
  width: 100%;
  height: 23px;
  min-height: 0;
  padding: 0 5px;
  border-color: var(--you);
  border-radius: 6px;
  font-weight: 600;
}

input:focus-visible {
  outline: none;
}

p {
  padding-left: 6px;
  overflow: hidden;
  color: var(--text-muted);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
