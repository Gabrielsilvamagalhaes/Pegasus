<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AgentTeam } from '../../composables/chatagents/useAgentViews'
import {
  type AgentsBarChoice,
  type AgentsBarLook,
  agentsBarLooks,
} from '../../types/chatagents/chatAgent'
import ChatChipMenu from '../chat/ChatChipMenu.vue'
import ChatModeOption from '../chat/ChatModeOption.vue'
import WindowIcon from '../icons/WindowIcon.vue'

/** In the header of the chat: hides the bar of the agents and chooses how it looks. */
const props = defineProps<{ team: AgentTeam; bar: AgentsBarChoice }>()
const emit = defineEmits<{ toggle: []; chooseLook: [look: AgentsBarLook] }>()

const { t } = useI18n()
/** The request of the agent in front shows in the chat itself. */
const asking = computed(() =>
  props.bar.isShown
    ? undefined
    : props.team.views.find(({ state, isFront }) => state === 'asking' && !isFront),
)
const unread = computed(() =>
  props.bar.isShown ? undefined : props.team.views.find(({ news }) => news),
)
const label = computed(() => {
  if (asking.value) return t('chatagents.showAsking', { name: asking.value.name })
  if (unread.value) return t('chatoutcome.showAnswer', { name: unread.value.name })
  return t(props.bar.isShown ? 'chatagents.hide' : 'chatagents.show')
})

function onLookPick(look: AgentsBarLook, close: () => void): void {
  emit('chooseLook', look)
  close()
}
</script>

<template>
  <button
    type="button"
    class="icon toggle"
    name="toggle-agents-bar"
    :aria-pressed="bar.isShown"
    :aria-label="label"
    :title="label"
    @click="emit('toggle')"
  >
    <WindowIcon name="agents" :size="17" />
    <span v-if="asking || unread" class="dot" :class="asking ? 'asking' : unread?.news" />
  </button>
  <ChatChipMenu
    name="agents-bar-look"
    icon="agentRows"
    :label="t('chatagents.look.title')"
    :menu-label="t('chatagents.look.title')"
  >
    <template #heading>
      {{ t('chatagents.bar') }}
      <span class="badge">{{ t('chatagents.experimental') }}</span>
    </template>
    <template #default="{ close }">
      <ChatModeOption
        v-for="look in agentsBarLooks"
        :key="look"
        :title="t(`chatagents.look.${look}.name`)"
        :note="t(`chatagents.look.${look}.note`)"
        :checked="bar.look === look"
        @pick="onLookPick(look, close)"
      />
    </template>
  </ChatChipMenu>
</template>

<style scoped>
.toggle {
  position: relative;
}

.toggle[aria-pressed="true"] {
  background: var(--surface-selected);
  color: var(--text);
}

.dot {
  position: absolute;
  top: 4px;
  right: 4px;
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

.dot.asking {
  background: var(--agent);
}

.dot.answer {
  background: var(--success);
}

.dot.failure {
  background: var(--danger);
}

.badge {
  border-color: var(--field-border);
}
</style>
