<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ChatItem } from '../../types/chat/chat'
import PegasusMark from '../icons/PegasusMark.vue'
import ChatRunRow from './ChatRunRow.vue'

/** A command of the agent, which leads to the terminal it ran in. */
const props = defineProps<{ item: ChatItem; canShow: boolean }>()
const emit = defineEmits<{ show: [] }>()

const { t } = useI18n()
const hasFailed = computed(() => props.item.state === 'done' && props.item.exitCode !== 0)
/** Nothing is said about a command that went well. */
const note = computed(() => {
  const { state, exitCode } = props.item
  if (state !== 'done') return t(`chat.states.${state}`)
  return hasFailed.value ? t('chat.command.exitCode', { code: exitCode ?? '?' }) : ''
})
const command = computed(() => props.item.text.replace(/\s+/g, ' '))
</script>

<template>
  <ChatRunRow
    name="show-command"
    :text="item.text"
    :note="note"
    :has-failed="hasFailed"
    :can-show="canShow"
    :aria-label="t('chat.command.show', { command, note })"
    @show="emit('show')"
  >
    <PegasusMark :size="13" simple />
  </ChatRunRow>
</template>
