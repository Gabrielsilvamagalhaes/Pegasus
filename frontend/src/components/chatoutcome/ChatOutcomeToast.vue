<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { type ChatOutcomeServices, useChatOutcomes } from '../../composables/chatoutcome/useChatOutcomes'
import { useGoneAfterAWhile } from '../../composables/chatoutcome/useGoneAfterAWhile'
import { useChatOutcomeStore } from '../../stores/chatoutcome/useChatOutcomeStore'
import type { ChatOutcome } from '../../types/chatoutcome/chatOutcome'
import GlassPlate from '../glass/GlassPlate.vue'
import WindowIcon from '../icons/WindowIcon.vue'

/** Tells in a corner that an agent finished while its chat is closed. It never takes the focus. */
const props = defineProps<{ services: ChatOutcomeServices }>()

const secondsShown = 10

const { t } = useI18n()
const store = useChatOutcomeStore()
const { show } = useChatOutcomes(props.services)
const toast = useTemplateRef<HTMLElement>('toast')
const title = computed(() => (store.told ? titleOf(store.told) : ''))
const icon = computed(() => (store.told?.kind === 'finished' ? 'check' : 'warning'))
useGoneAfterAWhile(
  () => store.told,
  secondsShown,
  () => !!toast.value?.matches(':hover, :focus-within'),
  store.dismiss,
)

function titleOf({ kind, agent, isOneOfSeveral, hostName }: ChatOutcome): string {
  if (kind === 'paused') return t('chatoutcome.title.paused')
  const name = isOneOfSeveral ? t('chatagents.name', { number: agent }) : t('chatoutcome.one')
  if (!hostName) return t(`chatoutcome.title.${kind}Nowhere`, { name })
  return t(`chatoutcome.title.${kind}`, { name, host: hostName })
}

function textOf({ kind, failure, title }: ChatOutcome): string {
  if (kind === 'paused') return t('chatagents.pause.text')
  return failure ? t(`chat.failures.${failure.kind}`) : title
}
</script>

<template>
  <Teleport to="body">
    <!-- A screen reader hears of what changes in here, and it is there before that. -->
    <p class="said" role="status">{{ title }}</p>
    <section
      v-if="store.told"
      ref="toast"
      class="corner-toast chat-outcome-toast"
      data-glass="over"
      :aria-label="title"
    >
      <GlassPlate />
      <WindowIcon class="sign" :class="store.told.kind" :name="icon" :size="20" />
      <div class="content">
        <div class="text">
          <strong aria-hidden="true">{{ title }}</strong>
          <p :class="store.told.kind">{{ textOf(store.told) }}</p>
        </div>
        <div class="actions">
          <button type="button" class="small" name="open-outcome" @click="show(store.told.agent)">
            {{ t('chatoutcome.open') }}
          </button>
        </div>
      </div>
      <button
        type="button"
        class="icon quiet"
        name="dismiss-outcome"
        :aria-label="t('chatoutcome.dismiss')"
        :title="t('chatoutcome.dismiss')"
        @click="store.dismiss()"
      >
        <WindowIcon name="close" :size="16" />
      </button>
    </section>
  </Teleport>
</template>

<style scoped src="../window/cornerToast.css"></style>
<style scoped>
.chat-outcome-toast {
  grid-template-columns: 20px minmax(0, 1fr) auto;
}

.sign.finished {
  color: var(--success);
}

.sign.failed {
  color: var(--danger);
}

.sign.paused {
  color: var(--agent);
}

/* The question of the user: one line is enough to know it again. */
.text p.finished {
  -webkit-line-clamp: 1;
}

.icon {
  align-self: start;
  width: 26px;
  min-height: 26px;
  margin: -4px -4px 0 0;
}
</style>
