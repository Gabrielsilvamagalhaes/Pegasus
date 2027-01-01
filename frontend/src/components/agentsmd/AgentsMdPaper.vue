<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AgentsMdEditor } from '../../composables/agentsmd/useAgentsMdEditor'
import { useFailureText } from '../../composables/useFailureText'
import type { AgentsMdService } from '../../services/agentsmd/agentsMdService'
import type { EditorKit } from '../../services/files/editorKit'
import { longSize } from '../../services/files/fileSize'
import type { AgentsMdHost } from '../../types/agentsmd/agentsMdFile'
import EditorText from '../files/EditorText.vue'
import AgentsMdUnread from './AgentsMdUnread.vue'
import AgentsMdWarning from './AgentsMdWarning.vue'

/** The text of an AGENTS.md with what the user has to know about it. */
const props = defineProps<{
  host: AgentsMdHost
  service: AgentsMdService
  editor: AgentsMdEditor
  loadKit: () => Promise<EditorKit>
}>()
const emit = defineEmits<{ save: [] }>()

const { t } = useI18n()
const textOf = useFailureText()
const textField = useTemplateRef<InstanceType<typeof EditorText>>('textField')
const { file, buffer, bytes, isTooLong, isBusy, isConflict, failure } = props.editor
const failureText = computed(() =>
  failure.value && buffer.value && !isConflict.value ? textOf(failure.value) : '',
)
const size = computed(() => t('agentsmd.editor.size', { size: longSize(bytes.value) }))

function onExampleClick(): void {
  buffer.value?.write(t('agentsmd.editor.example', { name: props.host.name }))
  // The button goes away, and the user writes on.
  textField.value?.focus()
}
</script>

<template>
  <div class="paper">
    <p class="about">{{ t('agentsmd.editor.about') }}</p>
    <AgentsMdWarning
      v-if="isConflict"
      :title="t('agentsmd.conflict.title')"
      :text="t('agentsmd.conflict.text')"
    >
      <button type="button" class="small" name="keep-mine" :disabled="isBusy" @click="editor.keepMine">
        {{ t('agentsmd.conflict.mine') }}
      </button>
      <button type="button" class="small" name="load-file" :disabled="isBusy" @click="editor.loadTheirs">
        {{ t('agentsmd.conflict.theirs') }}
      </button>
    </AgentsMdWarning>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <div v-if="buffer" class="frame">
      <EditorText
        ref="textField"
        :buffer="buffer"
        :label="t('agentsmd.editor.text', { name: host.name })"
        :load-kit="loadKit"
        active
        @save="emit('save')"
      />
      <div v-if="bytes === 0" class="blank">
        <p>{{ t('agentsmd.editor.blank') }}</p>
        <button type="button" name="use-example" @click="onExampleClick">
          {{ t('agentsmd.editor.useExample') }}
        </button>
      </div>
    </div>
    <AgentsMdUnread
      v-else-if="failure"
      :service="service"
      :host-id="host.id"
      :failure="failure"
      @retry="editor.read"
    />
    <p v-else class="about" role="status">{{ t('agentsmd.editor.reading') }}</p>
    <div v-if="file" class="facts">
      <p>{{ t('agentsmd.editor.place') }} <span class="path">{{ file.path }}</span></p>
      <p class="size" :class="{ failure: isTooLong }">{{ size }}</p>
    </div>
  </div>
</template>

<style scoped>
.paper {
  display: flex;
  flex: 1 1 0;
  flex-direction: column;
  gap: 10px;
  min-height: 0;
  padding: 14px 18px 12px;
}

.about {
  flex: none;
  max-width: 74ch;
  color: var(--text-muted);
}

.frame {
  position: relative;
  display: flex;
  flex: 1 1 0;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
  border: 1px solid var(--field-border);
  border-radius: var(--radius);
}

.frame:focus-within {
  border-color: var(--you);
}

/* Beside the line numbers. A click between its parts goes to the text. */
.blank {
  position: absolute;
  top: 34px;
  right: 16px;
  left: 48px;
  display: grid;
  gap: 14px;
  justify-items: start;
  pointer-events: none;
}

.blank p {
  color: var(--text-muted);
  font: 400 13px / 1.6 var(--font-terminal);
}

.blank button {
  pointer-events: auto;
}

.facts {
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 4px 16px;
  justify-content: space-between;
  color: var(--text-muted);
  font-size: 12px;
}

.facts p {
  min-width: 0;
}

.path {
  color: var(--text);
  font-family: var(--font-terminal);
}

.size {
  white-space: nowrap;
}
</style>
