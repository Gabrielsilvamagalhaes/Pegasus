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
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'
import type { ChatContextUse, ChatTurn } from '../../types/chat/chat'
import type { ChatSkill } from '../../types/chat/chatSkill'
import DictatedWords from '../dictation/DictatedWords.vue'
import DictationPanel from '../dictation/DictationPanel.vue'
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
}>()
const emit = defineEmits<{ send: []; stop: [] }>()
/** What else is chosen for the next message, beside its tab, and what answers it. */
defineSlots<{ default?(): unknown; engine?(): unknown }>()
const draft = defineModel<string>('draft', { required: true })
const choice = defineModel<ChatPlaceChoice>('choice', { required: true })

const { t } = useI18n()
const noteId = useId()
const skillsId = useId()
const field = useTemplateRef<HTMLTextAreaElement>('field')
useGrowingField(field, () => draft.value)
useChatFieldFocus(field)
// Optional: without the service, or a speech model, the chat has no microphone.
const { isOffered, isOpen: isDictating, panel: dictation, checks, ...voice } = useComposerDictation(
  inject(dictationServiceKey, null),
  inject(dictationPreferencesStorageKey, null),
  draft,
  field,
)
const shortcuts = useShortcutStore()
const dictateTitle = computed(() => {
  const [keys] = shortcuts.bindings.dictate
  return keys ? t('dictation.startKeys', { keys }) : t('dictation.start')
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
const canSend = computed(
  () =>
    draft.value.trim() !== '' && !isAnswering.value && !props.isSending && !obstacleText.value,
)

function onFieldKeydown(event: KeyboardEvent): void {
  if (skillMenu.takeKey(event) || event.key !== 'Enter') return
  // An input method ends a word with Enter, and Shift makes a line.
  if (event.shiftKey || event.isComposing) return
  event.preventDefault()
  if (canSend.value && !event.repeat) emit('send')
}
function onRoundButtonClick(): void {
  if (isAnswering.value) emit('stop')
  else if (canSend.value) emit('send')
}
const roundButton = computed(() =>
  isAnswering.value
    ? { icon: 'haltAnswer' as const, label: t('chat.stop'), off: props.turn === 'stopping' }
    : { icon: 'send' as const, label: t('chat.send'), off: !canSend.value },
)
</script>

<template>
  <div class="around">
    <p v-if="note" :id="noteId" role="status" :class="{ failure: failureText }">{{ note }}</p>
    <form class="composer" @submit.prevent>
      <DictationPanel
        v-if="isDictating"
        v-bind="dictation"
        @finish="voice.finish"
        @cancel="voice.cancel"
        @again="voice.start"
      />
      <!-- Hidden and not gone: the field keeps its text and its place in it. -->
      <div v-show="!isDictating">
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
        <textarea
          ref="field"
          v-model="draft"
          name="chat-message"
          rows="2"
          :placeholder="placeholder || t('chat.placeholder')"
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
        <DictatedWords v-if="checks.length" :words="checks" @select="voice.select" />
        <div class="under">
          <ChatTabChoice
            v-model="choice"
            class="tab"
            :options="options"
            :current="current"
          />
          <slot />
          <span class="break" />
          <slot name="engine" />
          <div class="end">
            <ChatContextRing v-if="context" :use="context" />
            <button
              v-if="isOffered"
              type="button"
              class="microphone"
              name="start-dictation"
              :aria-label="t('dictation.start')"
              :title="dictateTitle"
              @click="voice.start"
            >
              <WindowIcon name="microphone" :size="18" />
            </button>
            <!-- One button in one place: it keeps the focus when its meaning changes. -->
            <button
              type="button"
              class="round"
              name="chat-send"
              :class="{ answering: isAnswering }"
              :aria-disabled="roundButton.off"
              :aria-label="roundButton.label"
              :title="roundButton.label"
              @click="onRoundButtonClick"
            >
              <WindowIcon :name="roundButton.icon" />
            </button>
          </div>
        </div>
      </div>
    </form>
  </div>
</template>

<style scoped>
.around {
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

/* The frame shows the focus. Above its limit the field scrolls. */
textarea {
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

/* Where it works, then what answers. In a wide chat all of it fits in one line. It is a
   line without height, so the gap above and below it counts twice. */
.break {
  flex-basis: 100%;
}

@container composer (min-width: 440px) {
  .break {
    display: none;
  }
}

/* It gives way to the mode: a name can be cut, whether the agent asks cannot. */
.tab {
  flex: 1 1 0;
}

.end {
  display: flex;
  gap: 6px;
  margin-left: auto;
}

.microphone {
  width: 30px;
  min-height: 30px;
  padding: 0;
  border-color: transparent;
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

.round.answering {
  border-color: var(--field-border);
  background: var(--surface-selected);
  color: var(--text);
}

.round[aria-disabled="true"] {
  opacity: 0.6;
}
</style>
