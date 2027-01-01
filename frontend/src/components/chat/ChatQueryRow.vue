<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChatItem } from '../../types/chat/chat'
import WindowIcon from '../icons/WindowIcon.vue'
import ChatRunRow from './ChatRunRow.vue'

/** A query of the agent, which opens in Databases and does not run there by itself. */
const props = defineProps<{ item: ChatItem; canShow: boolean }>()
const emit = defineEmits<{ show: [] }>()

const { t } = useI18n()
const note = computed(() => {
  const { state, rowCount } = props.item
  return state === 'done' && rowCount !== null
    ? t('chat.query.rows', rowCount)
    : t(`chat.states.${state}`)
})
const query = computed(() => props.item.text.replace(/\s+/g, ' '))
</script>

<template>
  <ChatRunRow
    name="open-query"
    :text="item.text"
    :note="note"
    :has-failed="item.state === 'failed'"
    :can-show="canShow"
    :aria-label="t('chat.query.open', { query, note })"
    @show="emit('show')"
  >
    <WindowIcon name="database" :size="13" />
  </ChatRunRow>
</template>
