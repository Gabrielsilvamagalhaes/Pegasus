<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useThemeName } from '../../composables/themes/useThemeName'
import { injectRequired } from '../../services/injectRequired'
import { themeStorageKey } from '../../services/themes/themeStorage'
import { useThemeStore } from '../../stores/themes/useThemeStore'
import {
  type HexColor,
  type TerminalColorName,
  type Theme,
  type WindowColorName,
  windowColorNames,
} from '../../types/themes/theme'
import WindowIcon from '../icons/WindowIcon.vue'
import DeleteThemeDialog from './DeleteThemeDialog.vue'
import TerminalColorFields from './TerminalColorFields.vue'
import ThemeTerminalSample from './ThemeTerminalSample.vue'
import WindowColorField from './WindowColorField.vue'

/** Changes a theme of the user. The whole window shows it, and only Save keeps it. */
const props = defineProps<{ draft: Theme }>()

const { t } = useI18n()
const storage = injectRequired(themeStorageKey)
const store = useThemeStore()
const nameOf = useThemeName()
const isAsking = ref(false)
const isSaved = computed(() => store.isOwn(props.draft.id))

function onNameInput(event: Event): void {
  store.change({ name: (event.target as HTMLInputElement).value })
}

function onWindowColor(name: WindowColorName, color: HexColor): void {
  store.change({ window: { ...props.draft.window, [name]: color } })
}

function onTerminalColor(name: TerminalColorName, color: HexColor): void {
  store.change({ terminal: { ...props.draft.terminal, [name]: color } })
}

function onSaveSubmit(): void {
  store.change({ name: props.draft.name.trim() || t('themes.unnamed') })
  store.save(storage)
}
</script>

<template>
  <form @submit.prevent="onSaveSubmit">
    <div class="bar">
      <button
        type="button"
        class="icon"
        name="back-to-themes"
        :aria-label="t('themes.editor.back')"
        :title="t('themes.editor.back')"
        @click="store.discard()"
      >
        <WindowIcon name="back" />
      </button>
      <input
        name="theme-name"
        :value="draft.name"
        :aria-label="t('themes.editor.name')"
        maxlength="60"
        spellcheck="false"
        autocomplete="off"
        @input="onNameInput"
      />
      <button
        v-if="isSaved"
        type="button"
        class="icon"
        name="delete-theme"
        :aria-label="t('themes.editor.delete')"
        :title="t('themes.editor.delete')"
        @click="isAsking = true"
      >
        <WindowIcon name="trash" />
      </button>
      <button type="button" name="cancel-theme" @click="store.discard()">
        {{ t('themes.editor.cancel') }}
      </button>
      <button type="submit" class="primary" name="save-theme">{{ t('themes.editor.save') }}</button>
    </div>
    <ThemeTerminalSample :theme="draft" />
    <section>
      <div>
        <h2>{{ t('themes.editor.window') }}</h2>
        <p class="note">{{ t('themes.editor.windowNote') }}</p>
      </div>
      <div class="fields">
        <WindowColorField
          v-for="name in windowColorNames"
          :key="name"
          :name="name"
          :colors="draft.window"
          @change="onWindowColor(name, $event)"
        />
      </div>
    </section>
    <section>
      <h2>{{ t('themes.editor.terminal') }}</h2>
      <TerminalColorFields :colors="draft.terminal" @change="onTerminalColor" />
    </section>
    <DeleteThemeDialog v-model:open="isAsking" :name="nameOf(draft)" @confirm="store.remove(storage)" />
  </form>
</template>

<style scoped>
form,
section {
  display: grid;
  gap: 18px;
}

section {
  gap: 12px;
}

section + section {
  padding-top: 18px;
  border-top: 1px solid var(--border);
}

.bar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.bar input {
  flex: 1 1 160px;
  width: auto;
  background: transparent;
  font-weight: 600;
}

.note {
  color: var(--text-muted);
}

.fields {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px 28px;
}

@media (max-width: 760px) {
  .fields {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
