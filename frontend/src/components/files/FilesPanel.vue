<script setup lang="ts">
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useEditorKit } from '../../composables/files/useEditorKit'
import { useEntryActions } from '../../composables/files/useEntryActions'
import { useEntryDeletion } from '../../composables/files/useEntryDeletion'
import { useEntryNaming } from '../../composables/files/useEntryNaming'
import { useFilesPanelStart } from '../../composables/files/useFilesPanelStart'
import { useFileTexts } from '../../composables/files/useFileTexts'
import { useFolderTree } from '../../composables/files/useFolderTree'
import { useFolderUnlock } from '../../composables/files/useFolderUnlock'
import { useSavedSizes } from '../../composables/files/useSavedSizes'
import { useSudoAnswer } from '../../composables/files/useSudoAnswer'
import type { LoadEditorKit } from '../../services/files/editorKit'
import { folderOf, isWithin, nameOf } from '../../services/files/filePath'
import type { FilesService } from '../../services/files/filesService'
import { shownText } from '../../services/files/shownText'
import { injectRequired } from '../../services/injectRequired'
import { sudoServiceKey } from '../../services/sudo/sudoService'
import { terminalClipboardKey } from '../../services/terminal/terminalClipboard'
import type { EntryRow } from '../../types/files/folderTree'
import type { SessionTab } from '../../types/tabs/tab'
import CopyList from './CopyList.vue'
import DeleteEntryDialog from './DeleteEntryDialog.vue'
import EntryMenu from './EntryMenu.vue'
import EntryNameDialog from './EntryNameDialog.vue'
import FilesHeading from './FilesHeading.vue'
import FilesNoticeLine from './FilesNoticeLine.vue'
import FilesUnavailable from './FilesUnavailable.vue'
import FileTree from './FileTree.vue'
import FolderMenu from './FolderMenu.vue'
import PathParts from './PathParts.vue'
import SudoQuestionCard from './SudoQuestionCard.vue'
import UploadQuestion from './UploadQuestion.vue'

const props = defineProps<{
  tab: SessionTab
  service: FilesService
  loadKit: LoadEditorKit
}>()

const tab = () => props.tab
const { service } = props
const clipboard = injectRequired(terminalClipboardKey)
const texts = useFileTexts(service, useEditorKit(props.loadKit))
const reader = useFolderTree(service, tab)
const { tree } = reader
const actions = useEntryActions({ service, clipboard, texts, reader, tab })
const { notice, offer } = actions
const naming = useEntryNaming({ service, texts, reader, tab })
const deletion = useEntryDeletion({ service, reader, tab })
const { failure, terminalFolder, start } = useFilesPanelStart(reader, tab)
onMounted(start)
const { unlock, openAsRoot } = useFolderUnlock(reader, actions.explain)
const { answer, canKeep, keyringFailure } = useSudoAnswer(
  inject(sudoServiceKey, null),
  () => props.tab.hostId,
)
watch(keyringFailure, (reason) => reason && actions.explain(reason))
useSavedSizes(reader, tab)

const host = computed(() => props.tab.label || props.tab.address)
const menu = ref<{ row: EntryRow; x: number; y: number } | null>(null)
const folderMenu = ref<{ folder: string; x: number; y: number } | null>(null)

/** Where something new goes: the folder that is current, or that the current entry is in. */
function chosenFolder(): string {
  const { current, root, folders } = tree.value
  // The folder at the top can change and leave what is current outside.
  if (!current || !isWithin(current, root)) return root
  return folders.has(current) ? current : folderOf(current)
}

async function onRootPicked(path: string): Promise<void> {
  actions.explain(await reader.openRoot(path))
}

async function onTerminalFolderClick(): Promise<void> {
  actions.explain(await reader.reveal(terminalFolder.value))
}

async function onRefresh(): Promise<void> {
  await Promise.all([reader.refresh(), texts.refresh(props.tab.tabId)])
}

function askNew(kind: 'file' | 'folder', folder: string): void {
  naming.ask({ kind, folder, path: '' })
}

function askRename({ path }: EntryRow): void {
  naming.ask({ kind: 'rename', folder: folderOf(path), path })
}
</script>

<template>
  <section class="files">
    <FilesHeading
      :host="host"
      :disabled="!tree.root"
      @new-file="askNew('file', chosenFolder())"
      @new-folder="askNew('folder', chosenFolder())"
      @upload="actions.upload(chosenFolder())"
      @refresh="onRefresh"
    />
    <FilesUnavailable v-if="failure" :host="host" :failure="failure" @retry="start" />
    <template v-else>
      <PathParts
        :path="tree.root"
        :terminal-folder="terminalFolder"
        @pick="onRootPicked"
        @terminal="onTerminalFolderClick"
      />
      <FileTree
        :tree="tree"
        :host="host"
        :user="tab().user"
        :terminal-folder="terminalFolder"
        :naming="naming"
        @select="(path) => (tree.current = path)"
        @open="actions.open"
        @toggle="reader.toggle"
        @rename="askRename"
        @remove="deletion.ask"
        @unlock="openAsRoot"
        @menu="(row, x, y) => (menu = { row, x, y })"
        @folder-menu="(folder, x, y) => (folderMenu = { folder, x, y })"
      />
      <SudoQuestionCard
        v-if="unlock.question"
        :holder="unlock"
        :name="shownText(nameOf(unlock.path))"
        :user="tab().user"
        :can-keep="canKeep()"
        @answer="(typed) => answer(unlock, typed)"
        @cancel="unlock.question = null"
      />
    </template>
    <FilesNoticeLine v-if="notice" :notice="notice" @dismiss="notice = null" />
    <CopyList :session-id="tab().sessionId" :service="service" @arrived="reader.refreshFolder" />
    <EntryMenu
      v-if="menu"
      v-bind="menu"
      @close="menu = null"
      @new-file="(folder) => askNew('file', folder)"
      @new-folder="(folder) => askNew('folder', folder)"
      @open="actions.open"
      @go-to-folder="actions.goToFolder"
      @copy-path="(row) => actions.copyPath(row.path)"
      @download="(row) => actions.download(row.path)"
      @rename="askRename"
      @remove="deletion.ask"
    />
    <FolderMenu
      v-if="folderMenu"
      v-bind="folderMenu"
      @close="folderMenu = null"
      @new-file="(folder) => askNew('file', folder)"
      @new-folder="(folder) => askNew('folder', folder)"
    />
    <EntryNameDialog :naming="naming" />
    <DeleteEntryDialog :deletion="deletion" />
    <UploadQuestion :offer="offer" @answer="actions.answerOffer" />
  </section>
</template>

<style scoped>
.files {
  display: flex;
  flex: 1 1 0;
  flex-direction: column;
  min-height: 200px;
}
</style>
