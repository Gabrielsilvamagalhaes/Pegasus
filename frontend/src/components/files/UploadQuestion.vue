<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UploadChoice } from '../../composables/files/useEntryActions'
import { shownText } from '../../services/files/shownText'
import WindowDialog from '../window/WindowDialog.vue'
import NameList from './NameList.vue'

/** Asks what to do with files to upload whose names are taken. */
const props = defineProps<{ offer: UploadChoice | null }>()
const emit = defineEmits<{ answer: [replaces: boolean | null] }>()

const { t } = useI18n()
const taken = computed(() => props.offer?.taken ?? [])
const free = computed(() => (props.offer?.names.length ?? 0) - taken.value.length)
const isOpen = computed({
  get: () => props.offer !== null,
  set: (open) => {
    if (!open && props.offer) emit('answer', null)
  },
})
</script>

<template>
  <WindowDialog v-model:open="isOpen" :title="t('files.upload.title')">
    <p>
      {{ t('files.upload.question', { folder: shownText(offer?.folder ?? '') }, taken.length) }}
    </p>
    <NameList :names="taken" />
    <div class="actions">
      <button type="button" name="upload-nothing" @click="emit('answer', null)">
        {{ t('files.upload.cancel') }}
      </button>
      <button v-if="free" type="button" name="upload-others" @click="emit('answer', false)">
        {{ t('files.upload.skip', free) }}
      </button>
      <button type="button" class="danger" name="upload-replacing" @click="emit('answer', true)">
        {{ t('files.upload.replace', taken.length) }}
      </button>
    </div>
  </WindowDialog>
</template>

<style scoped>
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  justify-content: flex-end;
}
</style>
