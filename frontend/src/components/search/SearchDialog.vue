<script setup lang="ts">
import { computed, onMounted, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { type SearchResult, useWindowSearch } from '../../composables/search/useWindowSearch'
import type { PickerOption } from '../../types/picker/pickerOption'
import GlassPlate from '../glass/GlassPlate.vue'
import OptionPicker from '../picker/OptionPicker.vue'

const emit = defineEmits<{ close: [] }>()

const { t } = useI18n()
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const typed = ref('')
const results = useWindowSearch(() => typed.value)
const emptyText = computed(() => (results.value.length ? '' : t('search.empty')))

function onResultPick({ key }: PickerOption): void {
  const picked: SearchResult | undefined = results.value.find((result) => result.key === key)
  // Closed first: a dialog gives the focus back, and what opens next may want it.
  dialog.value?.close()
  picked?.run()
}

onMounted(() => dialog.value?.showModal())
</script>

<template>
  <!-- Only a gesture of the user opens it. -->
  <!-- biome-ignore lint/a11y/useKeyWithClickEvents: a dialog closes on Escape by itself -->
  <dialog
    ref="dialog"
    data-glass="over"
    :aria-label="t('search.open')"
    @close="emit('close')"
    @click.self="dialog?.close()"
  >
    <GlassPlate />
    <OptionPicker
      v-model="typed"
      name="search-text"
      :label="t('search.open')"
      :options="results"
      :empty="emptyText"
      :hint="t('search.toOpen')"
      @pick="onResultPick"
    />
  </dialog>
</template>

<style scoped>
dialog {
  width: min(640px, 100% - 24px);
  max-width: none;
  max-height: calc(100% - 72px);
  margin-top: 56px;
  padding: 0;
  overflow: visible;
  border: 0;
}

dialog[open] {
  display: flex;
  flex-direction: column;
}
</style>
