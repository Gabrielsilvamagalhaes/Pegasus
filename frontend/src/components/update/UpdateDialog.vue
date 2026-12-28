<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { CallFailure } from '../../services/callFailure'
import type { UpdateState } from '../../types/update/update'
import UpdateStep from './UpdateStep.vue'

const props = defineProps<{ state: UpdateState; failure: CallFailure | null }>()
const emit = defineEmits<{
  check: []
  install: []
  cancel: []
  restart: []
  automatic: [automatic: boolean]
  close: []
}>()

const { t } = useI18n()
const textOf = useFailureText()
const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const failureText = computed(() => (props.failure ? textOf(props.failure) : ''))

function onAutomaticChange(event: Event): void {
  const box = event.target as HTMLInputElement
  const wanted = box.checked
  // The box shows what is saved, which is not this yet and may never be.
  box.checked = props.state.automatic
  emit('automatic', wanted)
}

onMounted(() => dialog.value?.showModal())
</script>

<template>
  <!-- Only a click of the user opens it. Whatever they still type then goes to the
       button that installs nothing. -->
  <dialog ref="dialog" aria-labelledby="update-title" @close="emit('close')">
    <h2 id="update-title">{{ t('update.dialog.title') }}</h2>
    <dl>
      <dt>{{ t('update.dialog.current') }}</dt>
      <dd>{{ state.current }}</dd>
      <template v-if="state.available">
        <dt>{{ t('update.dialog.available') }}</dt>
        <dd class="news">{{ state.available }}</dd>
      </template>
    </dl>
    <UpdateStep
      :state="state"
      @check="emit('check')"
      @install="emit('install')"
      @cancel="emit('cancel')"
      @restart="emit('restart')"
    />
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <div class="automatic">
      <label>
        <input type="checkbox" name="automatic-update-checks" :checked="state.automatic" @change="onAutomaticChange" />
        {{ t('update.dialog.automatic') }}
      </label>
      <p>{{ t('update.dialog.automaticNote') }}</p>
    </div>
    <div class="actions">
      <button type="button" name="close-update" autofocus @click="dialog?.close()">
        {{ t('update.dialog.close') }}
      </button>
    </div>
  </dialog>
</template>

<style scoped>
dialog {
  width: 460px;
}

/* Not a grid: WebKitGTK 2.52 makes a modal grid as tall as the window allows. */
dialog[open] {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

h2,
p,
dl,
dd {
  margin: 0;
}

h2 {
  font-size: 16px;
}

dl {
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: 4px 16px;
}

dt,
.automatic p {
  color: var(--text-muted);
}

.news {
  color: var(--you);
}

/* The lines of apt stay apart. */
.failure {
  color: var(--danger);
  overflow-wrap: anywhere;
  white-space: pre-line;
}

.automatic {
  display: grid;
  gap: 4px;
  padding-top: 16px;
  border-top: 1px solid var(--border);
}

label {
  display: flex;
  gap: 8px;
  align-items: center;
}

.actions {
  display: flex;
  justify-content: flex-end;
}
</style>
