<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFilesFailureText } from '../../composables/files/useFilesFailureText'
import type { CallFailure } from '../../services/callFailure'
import { nameOf } from '../../services/files/filePath'
import { longSize } from '../../services/files/fileSize'
import { type FileTroubleAction, troubleActions, troubleKindOf } from '../../services/files/fileTrouble'
import { shownText } from '../../services/files/shownText'
import type { OpenFile } from '../../types/files/openFile'

/** Says why a file was not opened or saved, and what the user can do. */
const props = defineProps<{ file: OpenFile; actionFailure: CallFailure | null }>()
const emit = defineEmits<{ act: [action: FileTroubleAction] }>()

const { t } = useI18n()
const textOf = useFilesFailureText()
const kind = computed(() => troubleKindOf(props.file) ?? 'notOpened')
const title = computed(() =>
  t(`files.trouble.${kind.value}.title`, { name: shownText(nameOf(props.file.path)) }),
)

function ownerText(owner: string | undefined): string {
  if (!owner) return t('files.trouble.notWritable.unknown')
  return owner === '0'
    ? t('files.trouble.notWritable.root')
    : t('files.trouble.notWritable.other', { owner })
}

const text = computed(() => {
  const { trouble } = props.file
  if (!trouble) return ''
  if (kind.value === 'notWritable') return ownerText(trouble.params.owner)
  if (kind.value === 'notOpened' || kind.value === 'notRead') return textOf(trouble)
  const size = longSize(Number(trouble.params.size ?? 0))
  return t(`files.trouble.${kind.value}.text`, { size, reason: textOf(trouble) })
})
</script>

<template>
  <div class="trouble" role="alert">
    <h2>{{ title }}</h2>
    <p>{{ text }}</p>
    <div class="actions">
      <button
        v-for="action in troubleActions[kind]"
        :key="action"
        type="button"
        :class="{ danger: action === 'mine' }"
        :name="`trouble-${action}`"
        :disabled="file.isBusy"
        @click="emit('act', action)"
      >
        {{ t(`files.trouble.${action}`) }}
      </button>
    </div>
    <p v-if="actionFailure" class="failure">{{ textOf(actionFailure) }}</p>
  </div>
</template>

<style scoped>
.trouble {
  display: grid;
  flex: 0 1 auto;
  gap: 10px;
  min-height: 0;
  margin: 2px 14px 8px;
  padding: 14px 16px;
  overflow-y: auto;
  border: 1px solid var(--border);
  border-radius: 10px;
}

p:not(.failure) {
  color: var(--text-muted);
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>
