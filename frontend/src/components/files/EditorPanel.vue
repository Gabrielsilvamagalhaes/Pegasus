<script setup lang="ts">
import { computed, inject, ref, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useEditorKit } from '../../composables/files/useEditorKit'
import { useFileTexts } from '../../composables/files/useFileTexts'
import { useSudoAnswer } from '../../composables/files/useSudoAnswer'
import { useTroubleActions } from '../../composables/files/useTroubleActions'
import { useFailureText } from '../../composables/useFailureText'
import type { LoadEditorKit } from '../../services/files/editorKit'
import { nameOf } from '../../services/files/filePath'
import type { FilesService } from '../../services/files/filesService'
import { shownText } from '../../services/files/shownText'
import { injectRequired } from '../../services/injectRequired'
import { sudoServiceKey } from '../../services/sudo/sudoService'
import { terminalClipboardKey } from '../../services/terminal/terminalClipboard'
import { useOpenFilesStore } from '../../stores/files/useOpenFilesStore'
import type { OpenFile } from '../../types/files/openFile'
import type { SessionTab } from '../../types/tabs/tab'
import DifferenceDialog from './DifferenceDialog.vue'
import EditorFrame from './EditorFrame.vue'
import EditorPath from './EditorPath.vue'
import EditorTabs from './EditorTabs.vue'
import EditorText from './EditorText.vue'
import FileTroubleCard from './FileTroubleCard.vue'
import SaveCopyDialog from './SaveCopyDialog.vue'
import SudoQuestionCard from './SudoQuestionCard.vue'
import UnsavedFileDialog from './UnsavedFileDialog.vue'

/** The open files of a tab. */
const props = defineProps<{
  tab: SessionTab
  active: boolean
  files: readonly OpenFile[]
  service: FilesService
  loadKit: LoadEditorKit
}>()

const { t } = useI18n()
const store = useOpenFilesStore()
const { service } = props
const loadKit = useEditorKit(props.loadKit)
const editor = useTemplateRef<InstanceType<typeof EditorText>>('editor')
const texts = useFileTexts(service, loadKit)
const clipboard = injectRequired(terminalClipboardKey)
const { difference, copied, troubleOfAction, run } = useTroubleActions({
  service,
  clipboard,
  texts,
  tab: () => props.tab,
  goToLine: (line) => editor.value?.goToLine(line),
})
const { answer, canKeep, keyringFailure } = useSudoAnswer(
  inject(sudoServiceKey, null),
  () => props.tab.hostId,
)
const textOf = useFailureText()
const shown = computed(() => store.shownIn(props.tab.tabId))
const name = computed(() => shownText(nameOf(shown.value?.path ?? '')))
const closing = ref<OpenFile | null>(null)

// The field for the password had the focus, which goes nowhere with it.
watch(
  () => shown.value?.question,
  (asked) => {
    if (!asked && document.activeElement === document.body) editor.value?.focus()
  },
  { flush: 'post' },
)

function onSave(): void {
  if (shown.value?.isChanged) void texts.save(shown.value)
}

function onClose(file: OpenFile): void {
  if (file.isChanged) closing.value = file
  else store.close(file)
}

async function onSaveAndClose(file: OpenFile): Promise<void> {
  closing.value = null
  await texts.save(file)
  if (!file.isChanged && !file.trouble) store.close(file)
}

function onDiscard(file: OpenFile): void {
  closing.value = null
  store.close(file)
}
</script>

<template>
  <EditorFrame>
    <EditorTabs :files="files" :shown="shown" @show="store.show" @close="onClose" @save="onSave" />
    <template v-if="shown">
      <EditorPath :file="shown" :user="tab.user" />
      <p v-if="keyringFailure" class="failure keyring" role="alert">
        {{ textOf(keyringFailure) }}
      </p>
      <SudoQuestionCard
        v-if="shown.question"
        :key="shown.id"
        :holder="shown"
        :name="name"
        :user="tab.user"
        :can-keep="canKeep()"
        @answer="(typed) => shown && answer(shown, typed)"
        @cancel="shown.question = null"
      />
      <FileTroubleCard
        v-else-if="shown.trouble"
        :file="shown"
        :user="tab.user"
        :action-failure="troubleOfAction"
        @act="(action) => shown && run(shown, action)"
      />
      <p v-else-if="!shown.buffer" class="reading" role="status">{{ t('files.editor.reading') }}</p>
      <EditorText
        v-if="shown.buffer"
        ref="editor"
        :buffer="shown.buffer"
        :label="t('files.editor.text', { name })"
        :active="active"
        :load-kit="loadKit"
        @save="onSave"
      />
    </template>
    <DifferenceDialog v-model:difference="difference" :load-kit="loadKit" />
    <SaveCopyDialog v-model:file="copied" :texts="texts" />
    <UnsavedFileDialog v-model:file="closing" @save="onSaveAndClose" @discard="onDiscard" />
  </EditorFrame>
</template>

<style scoped>
.keyring {
  padding: 0 14px 6px;
}

.reading {
  padding: 8px 14px;
  color: var(--text-muted);
}
</style>
