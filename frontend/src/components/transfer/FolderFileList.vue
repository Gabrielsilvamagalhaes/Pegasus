<script setup lang="ts">
import { computed, inject, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSeenToEnd } from '../../composables/approval/useSeenToEnd'
import { useFolderRows } from '../../composables/transfer/useFolderRows'
import { approvalServiceKey } from '../../services/approval/approvalService'
import type { ApprovalId } from '../../types/approval/approval'
import type { FileComparison } from '../../types/linediff/lineDiff'
import type { FolderListName, FolderToCopy, OverwrittenFile } from '../../types/transfer/folder'
import type { TransferDirection } from '../../types/transfer/transfer'
import ComparisonOnDemand from '../linediff/ComparisonOnDemand.vue'
import FileChangeRow from '../linediff/FileChangeRow.vue'
import FileComparisonBody from '../linediff/FileComparisonBody.vue'

/** One of the lists of a folder, in a box that scrolls and gives way to the buttons. */
const props = defineProps<{
  requestId: ApprovalId
  folder: FolderToCopy
  list: FolderListName
  direction: TransferDirection
  shown: boolean
}>()
/** The end of the list came in view. */
const emit = defineEmits<{ seen: [] }>()

const { t } = useI18n()
const { rowsOf, hintOf } = useFolderRows(() => props.direction)
const rows = computed(() => rowsOf(props.list, props.folder))
const service = inject(approvalServiceKey, null)
const source = {
  difference: async (place: number): Promise<FileComparison> => {
    if (!service) throw new Error('no approval service')
    return service.readFolderFile(props.requestId, place)
  },
}

/** For a file that nobody compared: its sizes, and that its lines are not known. */
function uncompared({ beforeSize, size }: OverwrittenFile): FileComparison {
  const diff = { added: 0, removed: 0, hunks: [], skipped: 0, omitted: 0 }
  return { outcome: 'not_kept', beforeSize, afterSize: size, diff }
}
/** A download is read only once it is approved, so there is nothing to compare it with. */
const compared = computed(() =>
  props.list === 'overwritten' && props.direction === 'upload' ? props.folder.overwritten : [],
)

const seen = useSeenToEnd(useTemplateRef<HTMLElement>('box'), () => props.shown)
watch(seen, (isSeen) => {
  if (isSeen) emit('seen')
})
</script>

<template>
  <!-- biome-ignore lint/a11y/noNoninteractiveTabindex: without it the keyboard cannot scroll the files -->
  <div ref="box" class="files" tabindex="0">
    <ul :aria-label="t(`transfer.folder.lists.${list}`)">
      <FileChangeRow
        v-for="(row, place) in rows"
        :key="row.name"
        :facts="row"
        :opens="compared.length > 0"
      >
        <template v-if="compared[place]">
          <ComparisonOnDemand
            v-if="compared[place].isCompared"
            :source="source"
            :id="place"
            :loading="t('agentchanges.loading')"
          />
          <FileComparisonBody v-else :comparison="uncompared(compared[place])" />
        </template>
      </FileChangeRow>
    </ul>
  </div>
  <p class="hint">{{ hintOf(list, folder) }}</p>
</template>

<style scoped>
/* Not less than two files: the prompt scrolls before that. */
.files {
  flex: 0 1 auto;
  min-height: 84px;
  max-height: 280px;
  overflow-y: auto;
  border: 1px solid var(--agent);
  border-radius: 10px;
  background: var(--surface);
}

ul {
  margin: 0;
  padding: 0;
  list-style: none;
}

.hint {
  flex: none;
  color: var(--text-muted);
  overflow-wrap: anywhere;
}
</style>
