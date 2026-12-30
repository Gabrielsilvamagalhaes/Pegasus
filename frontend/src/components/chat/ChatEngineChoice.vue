<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useFailureText } from '../../composables/useFailureText'
import type { ChatService } from '../../services/chat/chatService'
import { useChatEngineStore } from '../../stores/chat/useChatEngineStore'
import ChatChipMenu from './ChatChipMenu.vue'
import ChatEffortChoice from './ChatEffortChoice.vue'
import ChatModeOption from './ChatModeOption.vue'

/** The model that answers and its effort, and a menu to change both. */
const props = defineProps<{ service: ChatService }>()

const { t, te } = useI18n()
const textOf = useFailureText()
const engines = useChatEngineStore()

const modelName = computed(
  () => engines.model?.name || engines.engine.model || t('chat.engine.unknown'),
)
const effortName = computed(() => {
  const { effort } = engines.engine
  const key = `chat.engine.efforts.${effort}.name`
  return effort && te(key) ? t(key) : effort
})
const text = computed(() => [modelName.value, effortName.value].filter(Boolean).join(' · '))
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
      :checked="option.value === engines.engine.model"
      @pick="engines.choose({ model: option.value })"
    />
    <template #below>
      <ChatEffortChoice
        v-if="engines.model?.efforts.length"
        :efforts="engines.model.efforts"
        :chosen="engines.engine.effort"
        @choose="engines.choose({ effort: $event })"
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
