<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import type { UpdateState } from '../../types/update/update'
import WindowIcon from '../icons/WindowIcon.vue'
import DialogBody from '../window/DialogBody.vue'
import UpdateStep from './UpdateStep.vue'
import VersionNewsSection from './VersionNewsSection.vue'

/** What is new, and under it the step of the update, which stays while the rest scrolls. */
const props = defineProps<{ state: UpdateState; failure: CallFailure | null }>()
const emit = defineEmits<{ install: []; cancel: []; restart: []; close: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const failureText = computed(() => (props.failure ? textOf(props.failure) : ''))
const note = computed(() => {
  const { current, available, checked, news } = props.state
  if (!current) return t('update.row.development')
  if (!available) return t(checked ? 'update.dialog.latest' : 'update.dialog.current', { current })
  if (news.length < 2) return t('update.dialog.current', { current })
  return t('update.dialog.skipped', { current, count: news.length })
})

onMounted(() => dialog.value?.showModal())
</script>

<template>
  <!-- Only a click of the user opens it. Whatever they still type then goes to the
       button in the header, the first one, which installs nothing. -->
  <dialog ref="dialog" data-glass="over" aria-labelledby="update-title" @close="emit('close')">
    <DialogBody>
      <header>
        <div>
          <h2 id="update-title">{{ t('update.dialog.title') }}</h2>
          <p class="note">{{ note }}</p>
        </div>
        <button
          type="button"
          class="quiet icon"
          name="dismiss-update"
          :aria-label="t('update.dialog.close')"
          :title="t('update.dialog.close')"
          @click="dialog?.close()"
        >
          <WindowIcon name="close" />
        </button>
      </header>
      <!-- biome-ignore lint/a11y/noNoninteractiveTabindex: focusable, so that the keys scroll it. -->
      <section class="changes" tabindex="0" :aria-label="t('update.dialog.changes')">
        <VersionNewsSection v-for="news in state.news" :key="news.version" :news="news" />
        <p v-if="!state.news.length" class="none">{{ t('update.dialog.none') }}</p>
      </section>
      <footer>
        <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
        <UpdateStep
          :state="state"
          @install="emit('install')"
          @cancel="emit('cancel')"
          @restart="emit('restart')"
          @close="dialog?.close()"
        />
      </footer>
    </DialogBody>
  </dialog>
</template>

<style scoped>
dialog {
  width: 600px;
  max-width: min(600px, 100% - 32px);
  max-height: min(660px, 100% - 32px);
}

header {
  display: flex;
  flex: none;
  gap: 12px;
  align-items: center;
  justify-content: space-between;
}

h2 {
  font-size: 16px;
}

.note,
.none {
  color: var(--text-muted);
}

/* From edge to edge of the dialog. It gives way to the footer, and keeps some lines in a
   low window, where DialogBody.vue scrolls. */
.changes {
  flex: 0 1 auto;
  min-height: 96px;
  margin: 0 -20px;
  overflow: auto;
}

.changes:focus-visible {
  outline-offset: -2px;
}

.none {
  padding: 0 20px;
}

footer {
  display: grid;
  flex: none;
  gap: 10px;
  padding: 14px 20px 0;
  margin: -14px -20px 0;
  border-top: 1px solid var(--border);
}

/* The lines of apt stay apart, and leave room for the buttons. */
.failure {
  max-height: 30vh;
  overflow: auto;
  white-space: pre-line;
}
</style>
