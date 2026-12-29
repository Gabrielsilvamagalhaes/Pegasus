<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { injectRequired } from '../../services/injectRequired'
import { shortcutStorageKey } from '../../services/shortcuts/shortcutStorage'
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'
import {
  type KeyCombination,
  type ShortcutAction,
  type ShortcutSlot,
  shortcutGroups,
} from '../../types/shortcuts/shortcut'
import WindowIcon from '../icons/WindowIcon.vue'
import ShortcutRecorder from './ShortcutRecorder.vue'
import ShortcutRow from './ShortcutRow.vue'

const { t } = useI18n()
const storage = injectRequired(shortcutStorageKey)
const store = useShortcutStore()
const typed = ref('')
const recording = shallowRef<ShortcutSlot | null>(null)
const saved = shallowRef<ShortcutSlot | null>(null)

const nameOf = (action: ShortcutAction) => t(`shortcuts.actions.${action}`)
const isFound = (action: ShortcutAction) =>
  [nameOf(action), ...store.bindings[action]]
    .join(' ')
    .toLowerCase()
    .includes(typed.value.trim().toLowerCase())
const groups = computed(() =>
  shortcutGroups
    .map(({ id, actions }) => ({ id, actions: actions.filter(isFound) }))
    .filter(({ actions }) => actions.length > 0),
)
const savedIndexOf = (action: ShortcutAction) =>
  saved.value?.action === action ? saved.value.index : null

function onRecord(action: ShortcutAction, index: number): void {
  saved.value = null
  recording.value = { action, index }
}

function onSave(combination: KeyCombination): void {
  if (!recording.value) return
  store.put(storage, recording.value, combination)
  saved.value = recording.value
  recording.value = null
}

function onRemove(): void {
  if (recording.value) store.remove(storage, recording.value)
  recording.value = null
}
</script>

<template>
  <div class="shortcuts">
    <div class="tools">
      <div class="find">
        <WindowIcon name="search" :size="15" />
        <input v-model="typed" type="search" name="find-shortcut" :aria-label="t('shortcuts.find')" :placeholder="t('shortcuts.find')" />
      </div>
      <button type="button" name="restore-all-shortcuts" @click="store.restoreAll(storage)">
        {{ t('shortcuts.restoreAll') }}
      </button>
      <p>{{ t('shortcuts.hint') }}</p>
    </div>
    <section v-for="{ id, actions } in groups" :key="id">
      <h2>{{ t(`shortcuts.groups.${id}`) }}</h2>
      <ul>
        <ShortcutRow
          v-for="action in actions"
          :key="action"
          :data-action="action"
          :name="nameOf(action)"
          :combinations="store.bindings[action]"
          :is-changed="store.isChanged(action)"
          :saved-index="savedIndexOf(action)"
          @record="(index) => onRecord(action, index)"
          @restore="store.restore(storage, action)"
        />
      </ul>
    </section>
    <p v-if="!groups.length" role="status">{{ t('shortcuts.nothing') }}</p>
    <ShortcutRecorder
      v-if="recording"
      :place="recording"
      @save="onSave"
      @remove="onRemove"
      @close="recording = null"
    />
  </div>
</template>

<style scoped>
.shortcuts {
  display: grid;
  gap: 20px;
}

.tools {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 10px;
}

.find {
  position: relative;
  flex: 1 1 200px;
}

.find svg {
  position: absolute;
  top: 10px;
  left: 11px;
  color: var(--text-muted);
}

.find input {
  padding-left: 34px;
}

p,
h2 {
  color: var(--text-muted);
}

.tools p {
  flex: 1 0 100%;
}

h2 {
  margin-bottom: 4px;
  font-size: 13px;
}

ul {
  padding: 0;
  list-style: none;
}
</style>
