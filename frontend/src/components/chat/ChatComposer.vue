<script setup lang="ts">
import { computed, inject, useId, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useChatFieldFocus } from '../../composables/chat/useChatFieldFocus'
import type { ChatPlaceOption } from '../../composables/chat/useChatPlace'
import { useGrowingField } from '../../composables/chat/useGrowingField'
import { useSkillMenu } from '../../composables/chat/useSkillMenu'
import { useComposerDictation } from '../../composables/dictation/useComposerDictation'
import { dictationPreferencesStorageKey } from '../../services/dictation/dictationPreferencesStorage'
import { dictationServiceKey } from '../../services/dictation/dictationService'
import type { ChatPlaceChoice } from '../../stores/chat/useChatStore'
import type { ChatContextUse, ChatTurn } from '../../types/chat/chat'
import type { ChatSkill } from '../../types/chat/chatSkill'
import CorrectedWords from '../dictation/CorrectedWords.vue'
import DictateButton from '../dictation/DictateButton.vue'
import DictatedWords from '../dictation/DictatedWords.vue'
import DictationNotice from '../dictation/DictationNotice.vue'
import FormingWords from '../dictation/FormingWords.vue'
import WindowIcon from '../icons/WindowIcon.vue'
import ChatContextRing from './ChatContextRing.vue'
import ChatSkillHint from './ChatSkillHint.vue'
import ChatSkillMenu from './ChatSkillMenu.vue'
import ChatTabChoice from './ChatTabChoice.vue'

/** Where the user writes to the agent, says where it works, and stops it. */
const props = defineProps<{
  turn: ChatTurn
  /** Null until it is known. */
  context: ChatContextUse | null
  /** Whether a message is on its way. */
  isSending: boolean
  options: readonly ChatPlaceOption[]
  current: ChatPlaceOption | null
  /** Why the last message was not sent, or empty. */
  failureText: string
  readSkills: () => Promise<readonly ChatSkill[]>
  placeholder?: string
  /** Whether files wait to be sent, with a text or without. */
  hasFiles?: boolean
  /** Whether files are on their way to the message, which waits for them. */
  isAttaching?: boolean
}>()
const emit = defineEmits<{ send: []; stop: []; paste: [event: ClipboardEvent] }>()
/**
 * What else is chosen for the next message, beside its tab, what answers it, the files above
 * the text, the button that attaches some, and what waits from before.
 */
defineSlots<{
  default?(): unknown
  engine?(): unknown
  files?(): unknown
  /** What floats above the field, over the end of the chat. */
  above?(): unknown
  attach?(): unknown
}>()
const draft = defineModel<string>('draft', { required: true })
const choice = defineModel<ChatPlaceChoice>('choice', { required: true })

const { t } = useI18n()
const noteId = useId()
const skillsId = useId()
const field = useTemplateRef<HTMLTextAreaElement>('field')
useGrowingField(field, () => draft.value)
useChatFieldFocus(field)
// Optional: without the service, or a speech model, the chat has no microphone.
const { isOffered, isHearing, isSendWanted, voice, checks, corrected, ...dictation } =
  useComposerDictation(
    inject(dictationServiceKey, null),
    inject(dictationPreferencesStorageKey, null),
    draft,
    field,
  )
const spokenHint = computed(() => {
  if (voice.value.step === 'starting') return t('dictation.starting')
  return t(voice.value.spoken === null ? 'dictation.speakFirst' : 'dictation.speakNow')
})
const {
  isOpen: isChoosingSkill,
  state: skillState,
  found: foundSkills,
  current: currentSkill,
  isWhole: isEverySkillShown,
  hint: skillHint,
  ...skillMenu
} = useSkillMenu(draft, () => props.readSkills())

const isAnswering = computed(() => props.turn !== 'idle')
const obstacleText = computed(() =>
  props.current?.obstacle
    ? t('chat.place.obstacle', { reason: t(`chat.place.${props.current.obstacle}`) })
    : '',
)
const note = computed(() => props.failureText || obstacleText.value)
/** Where nothing is written before the end, only the end tells whether there is a text. */
const hasSpoken = computed(() => voice.value.step === 'listening' && voice.value.spoken !== '')
const isFree = computed(
  () => props.turn !== 'stopping' && !props.isSending && !props.isAttaching && !obstacleText.value,
)
const hasContent = computed(() => draft.value.trim() !== '' || props.hasFiles)
const canSend = computed(
  () => (hasContent.value || hasSpoken.value) && isFree.value && !isSendWanted.value,
)
const sendDraft = () => {
  if (hasContent.value && isFree.value) emit('send')
}

function onFieldKeydown(event: KeyboardEvent): void {
  if (skillMenu.takeKey(event) || event.key !== 'Enter') return
  // An input method ends a word with Enter, and Shift makes a line.
  if (event.shiftKey || event.isComposing) return
  event.preventDefault()
  if (canSend.value && !event.repeat) dictation.sendAll(sendDraft)
}
function onSendClick(): void {
  if (canSend.value) dictation.sendAll(sendDraft)
}
function onEscape(event: KeyboardEvent): void {
  if (voice.value.step === 'idle' || event.defaultPrevented) return
  event.stopPropagation()
  dictation.cancel()
}
const invitation = computed(
  () => props.placeholder || t(isAnswering.value ? 'chat.placeholderWorking' : 'chat.placeholder'),
)
</script>

<template>
  <div class="around">
    <slot name="above" />
    <p v-if="note" :id="noteId" role="status" :class="{ failure: failureText }">{{ note }}</p>
    <form
      class="composer"
      @submit.prevent
      @keydown.esc="onEscape"
      @paste="emit('paste', $event)"
    >
        <slot name="files" />
        <ChatSkillMenu
          v-if="isChoosingSkill"
          :id="skillsId"
          :state="skillState"
          :found="foundSkills"
          :current="currentSkill"
          :is-grouped="isEverySkillShown"
          :draft="draft"
          @pick="skillMenu.pick"
          @retry="skillMenu.read"
        />
        <ChatSkillHint v-if="skillHint" :draft="draft" :hint="skillHint" />
        <FormingWords
          v-if="isHearing"
          :typed="draft.trimEnd()"
          :spoken="voice.spoken ?? ''"
          :hint="spokenHint"
        />
        <!-- Hidden and not gone: the field keeps its text and its place in it. With v-show it
           would come back only after useGrowingField measured it. -->
        <div :style="{ display: isHearing ? 'none' : undefined }" class="written">
        <CorrectedWords v-if="corrected.length" :parts="corrected" :field="field" />
        <textarea
          ref="field"
          v-model="draft"
          name="chat-message"
          rows="2"
          :placeholder="invitation"
          :aria-label="placeholder || t('chat.field')"
          :aria-describedby="note ? noteId : undefined"
          aria-autocomplete="list"
          :aria-controls="isChoosingSkill ? skillsId : undefined"
          :aria-activedescendant="
            isChoosingSkill && currentSkill ? `${skillsId}-${currentSkill.name}` : undefined
          "
          @keydown="onFieldKeydown"
          @blur="skillMenu.close"
        />
        </div>
        <DictationNotice
          v-if="voice.failureText || voice.waitText"
          :failure-text="voice.failureText"
          :wait-text="voice.waitText"
          @cancel="dictation.cancel"
          @again="dictation.start"
        />
        <DictatedWords v-if="checks.length" :words="checks" @select="dictation.select" />
        <div class="under">
          <ChatTabChoice
            v-model="choice"
            class="tab"
            :options="options"
            :current="current"
          />
          <slot />
          <div class="second">
            <slot name="engine" />
            <div class="end">
              <slot name="attach" />
              <ChatContextRing v-if="context" :use="context" />
              <DictateButton
                v-if="isOffered"
                :step="voice.step"
                :level="voice.level"
                :animation="voice.animation"
                @start="dictation.start"
                @finish="dictation.finish"
              />
              <button
                v-if="isAnswering"
                type="button"
                class="round halt"
                name="chat-stop"
                :aria-disabled="turn === 'stopping'"
                :aria-label="t('chat.stop')"
                :title="t('chat.stop')"
                @click="emit('stop')"
              >
                <WindowIcon name="haltAnswer" />
              </button>
              <button
                type="button"
                class="round"
                name="chat-send"
                :aria-disabled="!canSend"
                :aria-label="t('chat.send')"
                :title="t('chat.send')"
                @click="onSendClick"
              >
                <WindowIcon name="send" />
              </button>
            </div>
          </div>
        </div>
    </form>
  </div>
</template>

<style scoped>
.around {
  position: relative;
  display: grid;
  flex: none;
  gap: 8px;
  margin: 0 10px 10px;
  container: composer / inline-size;
}

.around > p {
  padding-top: 8px;
}

.around > p:not(.failure) {
  color: var(--text-approval);
}

.composer {
  position: relative;
  border: 1px solid var(--field-border);
  border-radius: 10px;
  background: var(--surface-raised);
}

.composer:focus-within {
  border-color: var(--you);
}

.written {
  position: relative;
}

/* The frame shows the focus. Above its limit the field scrolls. FormingWords.vue and
   CorrectedWords.vue have the same measures. */
textarea {
  position: relative;
  display: block;
  min-height: 56px;
  max-height: min(200px, 30vh);
  padding: 10px 12px 4px;
  border: 0;
  outline: none;
  background: transparent;
  font: 400 13px / 1.5 var(--font-ui);
  resize: none;
}

.under {
  display: flex;
  flex-wrap: wrap;
  gap: 3px 6px;
  align-items: center;
  padding: 4px 6px 6px;
}

/* What answers, below where it works. The name of the model is cut before a button goes to
   a line of its own. In a wide chat all of it fits in one line. */
.second {
  display: flex;
  flex: 1 0 100%;
  gap: 4px;
  align-items: center;
  min-width: 0;
}

@container composer (min-width: 440px) {
  .second {
    flex: 0 1 auto;
  }
}

/* It gives way to the mode: a name can be cut, whether the agent asks cannot. */
.tab {
  flex: 1 1 0;
}

.end {
  position: relative;
  display: flex;
  flex: none;
  gap: 4px;
  margin-left: auto;
}

/* Narrower than high, so that there is room to stop beside sending. */
.end > :deep(button:not(.round)),
.end > :deep(.context > button) {
  width: 26px;
}

.round {
  width: 30px;
  min-height: 30px;
  padding: 0;
  border-color: var(--you);
  background: var(--you);
  color: var(--text-on-color);
}

.round:hover {
  background: color-mix(in srgb, var(--you) 85%, var(--text));
}

.round.halt {
  border-color: var(--field-border);
  background: var(--surface-selected);
  color: var(--text);
}

.round[aria-disabled="true"] {
  opacity: 0.6;
}
</style>
