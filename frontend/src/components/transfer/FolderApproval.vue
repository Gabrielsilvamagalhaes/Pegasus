<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { readFolderQuestion } from '../../composables/transfer/folderQuestion'
import { useFolderToCopy } from '../../composables/transfer/useFolderToCopy'
import { useFailureText } from '../../composables/useFailureText'
import { longSize } from '../../services/files/fileSize'
import type { ApprovalRequest } from '../../types/approval/approval'
import { type FolderListName, folderListNames } from '../../types/transfer/folder'
import ApprovalText from '../approval/ApprovalText.vue'
import ApprovalPath from './ApprovalPath.vue'
import FolderFileList from './FolderFileList.vue'
import FolderListChoice from './FolderListChoice.vue'

const props = defineProps<{ request: ApprovalRequest; shown: boolean }>()
/** Whether the paths and every file that is overwritten were in view. Else it stays false. */
const emit = defineEmits<{ read: [isRead: boolean] }>()

const { t } = useI18n()
const textOf = useFailureText()
const question = computed(() => readFolderQuestion(props.request.parts))
const { folder, failure } = useFolderToCopy(() => props.request.id)

const paths = computed(() => {
  if (!question.value) return []
  const { direction, from, to, askedRemote } = question.value
  const shownPaths = [
    { field: 'from', label: `transfer.folder.${direction}.from`, parts: from },
    { field: 'to', label: `transfer.folder.${direction}.to`, parts: to },
    { field: 'askedRemote', label: 'transfer.askedRemote', parts: askedRemote },
  ]
  return shownPaths.filter(({ parts }) => parts.length > 0)
})
const names = computed(() => folderListNames.filter((name) => folder.value?.[name].length))
const chosen = ref<FolderListName>('overwritten')
const areOverwrittenSeen = ref(false)
watch(folder, (found) => {
  // Without files to overwrite there is nothing that has to be seen to its end.
  areOverwrittenSeen.value = found?.overwritten.length === 0
  chosen.value = names.value[0] ?? 'created'
})

const readFields = ref<Record<string, boolean>>({})
function onPathRead(field: string, isRead: boolean): void {
  readFields.value = { ...readFields.value, [field]: isRead }
}
// Once seen it stays so: opening a file afterwards makes the list longer, and hides nothing.
function onListSeen(): void {
  if (chosen.value === 'overwritten') areOverwrittenSeen.value = true
}
const isRead = computed(
  () =>
    !!folder.value &&
    areOverwrittenSeen.value &&
    paths.value.every(({ field }) => readFields.value[field]),
)
watch(isRead, (isKnown) => emit('read', isKnown))
</script>

<template>
  <ApprovalText v-if="!question" :request="request" :shown="shown" />
  <template v-else>
    <p data-field="direction">
      {{ t(`transfer.direction.${question.direction}`, { host: question.hostName }) }}
    </p>
    <div class="paths">
      <ApprovalPath
        v-for="path in paths"
        :key="path.field"
        :request="request"
        :parts="path.parts"
        :field="path.field"
        :label="t(path.label)"
        :shown="shown"
        @read="onPathRead(path.field, $event)"
      />
    </div>
    <div class="outcome">
      <strong data-field="size">
        {{ t('transfer.folder.size', { size: longSize(question.bytes) }, question.files) }}
      </strong>
      <strong v-if="question.overwritten" data-field="overwrites" class="overwrites">
        {{ t(`transfer.folder.${question.direction}.overwrites`, question.overwritten) }}
      </strong>
      <span v-else>{{ t(`transfer.folder.${question.creates ? 'new' : 'nothing'}`) }}</span>
      <span v-if="!question.creates">{{ t(`transfer.folder.${question.direction}.stay`) }}</span>
    </div>
    <template v-if="folder && names.length">
      <FolderListChoice v-model="chosen" :folder="folder" :names="names" />
      <FolderFileList
        :key="chosen"
        :request-id="request.id"
        :folder="folder"
        :list="chosen"
        :direction="question.direction"
        :shown="shown"
        @seen="onListSeen"
      />
      <p v-if="!areOverwrittenSeen" class="unread">{{ t('transfer.folder.unread') }}</p>
    </template>
    <p v-else-if="!failure" class="loading">{{ t('transfer.folder.loading') }}</p>
  </template>
  <p v-if="failure" class="failure" role="alert">{{ textOf(failure) }}</p>
</template>

<style scoped>
[data-field="direction"],
.loading {
  flex: none;
  color: var(--text-muted);
}

/* Side by side where there is room for it. */
.paths {
  display: grid;
  flex: none;
  grid-template-columns: repeat(auto-fit, minmax(min(340px, 100%), 1fr));
  gap: 12px 16px;
}

.outcome {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 4px 16px;
}

.overwrites {
  color: var(--danger);
}

.unread {
  flex: none;
  font-size: 12px;
  font-weight: 600;
}
</style>
