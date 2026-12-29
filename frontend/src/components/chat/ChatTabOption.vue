<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChatPlaceObstacle } from '../../composables/chat/useChatPlace'
import { shortDirectory } from '../../composables/tabs/shortDirectory'
import WindowIcon from '../icons/WindowIcon.vue'

/** One line of the menu. A tab the agent may not use says why instead of its directory. */
const props = defineProps<{
  title: string
  detail?: string
  obstacle?: ChatPlaceObstacle | null
  checked: boolean
}>()
const emit = defineEmits<{ pick: [] }>()

const { t } = useI18n()
const note = computed(() =>
  props.obstacle ? t(`chat.place.${props.obstacle}`) : shortDirectory(props.detail ?? ''),
)

function onOptionClick(): void {
  if (!props.obstacle) emit('pick')
}
</script>

<template>
  <button
    type="button"
    class="quiet"
    role="menuitemradio"
    name="chat-tab-option"
    :aria-checked="checked"
    :aria-disabled="obstacle ? true : undefined"
    @click="onOptionClick"
  >
    <span class="lines">
      <span class="title">{{ title }}</span>
      <span v-if="note" class="note" :class="{ path: !obstacle }">{{ note }}</span>
    </span>
    <WindowIcon v-if="checked" name="done" :size="14" />
  </button>
</template>

<style scoped>
button {
  justify-content: space-between;
  width: 100%;
  min-height: 32px;
  padding: 5px 8px;
  font-weight: 400;
  text-align: left;
}

button[aria-disabled="true"] {
  background: transparent;
  color: var(--text-muted);
}

.lines {
  display: grid;
  min-width: 0;
}

.title {
  overflow-wrap: anywhere;
}

.note {
  color: var(--text-muted);
  font-size: 12px;
}

.path {
  overflow: hidden;
  font: 400 12px / 1.4 var(--font-terminal);
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
