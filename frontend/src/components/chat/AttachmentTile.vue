<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAttachmentNote } from '../../composables/chat/useAttachmentNote'
import type { ChatAttachment } from '../../types/chat/attachment'
import WindowIcon from '../icons/WindowIcon.vue'

/** An attached file: a small picture, or a card with its name when there is none to show. */
const props = defineProps<{
  file: ChatAttachment
  /** The image as a data URL, or empty. */
  picture: string
  /** Whether the message is not sent yet. */
  canRemove?: boolean
}>()
const emit = defineEmits<{ look: []; remove: [] }>()

const { t } = useI18n()
const noteOf = useAttachmentNote()
const lookLabel = computed(() => t('attachments.look', { name: props.file.name }))
const removeLabel = computed(() => t('attachments.remove', { name: props.file.name }))
const icons = { image: 'image', pdf: 'filePdf', text: 'fileText' } as const
</script>

<template>
  <div class="tile" :class="picture ? 'picture' : 'card'" :title="picture ? undefined : file.name">
    <button
      v-if="picture"
      type="button"
      class="look"
      name="look-at-attachment"
      :aria-label="lookLabel"
      :title="lookLabel"
      @click="emit('look')"
    >
      <img :src="picture" alt="" />
    </button>
    <template v-else>
      <WindowIcon :name="icons[file.kind]" :size="19" class="kind" />
      <span class="words">
        <span class="name">{{ file.name }}</span>
        <span class="note">{{ noteOf(file, picture) }}</span>
      </span>
    </template>
    <button
      v-if="canRemove"
      type="button"
      class="remove"
      name="remove-attachment"
      :aria-label="removeLabel"
      :title="removeLabel"
      @click="emit('remove')"
    >
      <WindowIcon name="close" :size="13" />
    </button>
  </div>
</template>

<style scoped>
.tile {
  position: relative;
  height: 56px;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: 9px;
  background: var(--surface);
}

.picture {
  flex: none;
  width: 56px;
}

.look {
  display: block;
  width: 100%;
  height: 100%;
  min-height: 0;
  padding: 0;
  border: 0;
  border-radius: 8px;
  cursor: zoom-in;
}

.look:focus-visible {
  outline-offset: -3px;
}

img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.card {
  display: flex;
  gap: 9px;
  align-items: center;
  min-width: 0;
  max-width: 196px;
  padding: 0 14px 0 11px;
}

.card:has(.remove) {
  padding-right: 8px;
}

.kind {
  color: var(--you);
}

.words {
  display: grid;
  min-width: 0;
}

.name,
.note {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.name {
  font-weight: 600;
}

.note {
  color: var(--text-muted);
  font-size: 12px;
}

.remove {
  width: 22px;
  min-height: 22px;
  padding: 0;
  border: 0;
  border-radius: 6px;
  color: var(--text-muted);
}

/* On a picture, whose colors can be any: these are the same in every theme. */
.picture .remove {
  position: absolute;
  top: 3px;
  right: 3px;
  background: rgb(13 17 25 / 82%);
  color: #fff;
}

.picture .remove:hover {
  background: rgb(13 17 25);
}
</style>
