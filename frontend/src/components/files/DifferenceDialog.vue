<script setup lang="ts">
import { computed, onBeforeUnmount, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { EditorKit, TextDifference } from '../../services/files/editorKit'
import { nameOf } from '../../services/files/filePath'
import { shownText } from '../../services/files/shownText'
import WindowDialog from '../window/WindowDialog.vue'

/** Shows what differs between the text on the server and that of the user. */
const props = defineProps<{ loadKit: () => Promise<EditorKit> }>()
const difference = defineModel<TextDifference | null>('difference', { required: true })

const { t } = useI18n()
const host = useTemplateRef<HTMLElement>('host')
const isSame = computed(() => difference.value?.theirs === difference.value?.mine)
const isOpen = computed({
  get: () => difference.value !== null,
  set: (open) => {
    if (!open) difference.value = null
  },
})

let remove = () => {}
async function draw(shown: TextDifference | null): Promise<void> {
  remove()
  remove = () => {}
  if (!shown) return
  const kit = await props.loadKit()
  if (host.value && shown === difference.value) remove = kit.showDifference(host.value, shown)
}
watch(difference, draw, { flush: 'post' })
onBeforeUnmount(() => remove())
</script>

<template>
  <WindowDialog
    v-model:open="isOpen"
    class="wide"
    :title="t('files.difference.title', { name: shownText(nameOf(difference?.path ?? '')) })"
  >
    <p v-if="isSame">{{ t('files.difference.same') }}</p>
    <p v-else class="legend">
      <span class="theirs">{{ t('files.difference.theirs') }}</span>
      <span class="mine">{{ t('files.difference.mine') }}</span>
    </p>
    <div ref="host" class="texts" />
  </WindowDialog>
</template>

<style scoped>
.wide {
  width: min(960px, 100% - 32px);
  max-width: none;
}

.legend {
  display: flex;
  gap: 16px;
}

.legend span::before {
  display: inline-block;
  width: 12px;
  height: 12px;
  margin-right: 6px;
  border-radius: 3px;
  background: var(--code-theirs);
  content: "";
  vertical-align: -1px;
}

.legend .mine::before {
  background: var(--code-mine);
}

.texts {
  height: 60vh;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
}
</style>
