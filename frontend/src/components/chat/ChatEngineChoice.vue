<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useEngineText } from '../../composables/chat/useEngineText'
import { useFailureText } from '../../composables/useFailureText'
import type { ChatService } from '../../services/chat/chatService'
import { useChatEngineStore } from '../../stores/chat/useChatEngineStore'
import type { ChatEngine } from '../../types/chat/chatEngine'
import ChatChipMenu from './ChatChipMenu.vue'
import ChatEffortChoice from './ChatEffortChoice.vue'
import ChatModeOption from './ChatModeOption.vue'

/** The model that answers and its effort, and a menu to change both. */
const props = defineProps<{ service: ChatService; engine: ChatEngine }>()
const emit = defineEmits<{ choose: [change: Partial<ChatEngine>] }>()

const { t } = useI18n()
const textOf = useFailureText()
const engineText = useEngineText()
const engines = useChatEngineStore()

const efforts = computed(() => engines.modelOf(props.engine)?.efforts ?? [])
const text = computed(() => engineText(props.engine) || t('chat.engine.unknown'))
const options = computed(() =>
  engines.models.map(({ value, name, note }) => ({
    value,
    title: value ? name : t('chat.engine.default.name'),
    note: value ? note : t('chat.engine.default.note', { model: name }),
  })),
)
const failureText = computed(() => (engines.failure ? textOf(engines.failure) : ''))
const load = () => engines.load(props.service)
onMounted(load)
</script>

<template>
  <ChatChipMenu
    name="chat-engine"
    :text="text"
    :label="t('chat.engine.label', { engine: text })"
    :menu-label="t('chat.engine.menu')"
  >
    <ChatModeOption
      v-for="option in options"
      :key="option.value"
      name="chat-model-option"
      :title="option.title"
      :note="option.note"
      :checked="option.value === engine.model"
      @pick="emit('choose', { model: option.value })"
    />
    <template #below>
      <ChatEffortChoice
        v-if="efforts.length"
        :efforts="efforts"
        :chosen="engine.effort"
        @choose="emit('choose', { effort: $event })"
      />
      <div v-else-if="!options.length" class="unread">
        <p role="status">{{ failureText || t('chat.engine.loading') }}</p>
        <button v-if="failureText" type="button" class="small" name="load-models" @click="load">
          {{ t('chat.engine.reload') }}
        </button>
      </div>
    </template>
  </ChatChipMenu>
</template>

<style scoped>
.unread {
  display: grid;
  gap: 8px;
  justify-items: start;
  padding: 6px 8px;
  color: var(--text-muted);
}
</style>
