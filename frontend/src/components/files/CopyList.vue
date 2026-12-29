<script setup lang="ts">
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { FilesService } from '../../services/files/filesService'
import { useFileCopiesStore } from '../../stores/files/useFileCopiesStore'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import CopyRow from './CopyRow.vue'

/** The uploads and downloads of a session. */
const props = defineProps<{ sessionId: TerminalSessionId; service: FilesService }>()
/** Files came to a folder of the server. */
const emit = defineEmits<{ arrived: [folder: string] }>()

const { t } = useI18n()
const store = useFileCopiesStore()
const copies = computed(() => store.copiesOf(props.sessionId))
// Also after a failure: some of the files may be there.
const ended = computed(() =>
  copies.value.filter(({ direction, state }) => direction === 'upload' && state !== 'running'),
)
watch(ended, (now, before) => {
  const known = new Set(before.map((copy) => copy.id))
  for (const copy of now) if (!known.has(copy.id)) emit('arrived', copy.folder)
})
</script>

<template>
  <section v-if="copies.length" class="copies" :aria-label="t('files.copy.title')">
    <CopyRow
      v-for="copy in copies"
      :key="copy.id"
      :copy="copy"
      @cancel="service.cancelCopy(copy.id)"
      @dismiss="store.dismiss(copy.id)"
    />
  </section>
</template>

<style scoped>
.copies {
  display: grid;
  flex: none;
  gap: 4px;
  max-height: 40%;
  margin: 6px 0 0 4px;
  overflow-y: auto;
}
</style>
