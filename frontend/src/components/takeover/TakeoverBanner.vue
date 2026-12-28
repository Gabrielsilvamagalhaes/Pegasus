<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHandBack } from '../../composables/takeover/useHandBack'
import { useTerminalControl } from '../../composables/takeover/useTerminalControl'
import { useFailureText } from '../../composables/useFailureText'
import { injectRequired } from '../../services/injectRequired'
import { takeoverServiceKey } from '../../services/takeover/takeoverService'
import type { TerminalSessionId } from '../../types/terminal/terminal'
import PegasusMark from '../icons/PegasusMark.vue'
import WindowIcon from '../icons/WindowIcon.vue'
import StopSharingButton from '../share/StopSharingButton.vue'

const props = defineProps<{ sessionId: TerminalSessionId; shared: boolean }>()

const { t } = useI18n()
const textOf = useFailureText()
const service = injectRequired(takeoverServiceKey)
const control = useTerminalControl(service, props.sessionId, props.shared ? 'user' : 'agent')
const { handingBack, failure, handBack } = useHandBack(service, props.sessionId)

const isOpen = ref(false)

const holder = computed(() => (control.value.agentGone ? 'gone' : control.value.controller))
const blocked = computed(() => (holder.value === 'user' ? control.value.blocked : ''))
const detail = computed(() => {
  if (blocked.value) return t(`takeover.blocked.${blocked.value}`)
  if (failure.value) return textOf(failure.value)
  const isShared = props.shared && holder.value !== 'gone'
  return t(isShared ? `share.banner.${holder.value}` : `takeover.${holder.value}.detail`)
})
</script>

<template>
  <!--
    It never takes the focus and has no shortcut: only a gesture on the button
    itself gives the terminal back, and never a key typed in the terminal.
  -->
  <section class="takeover" :class="{ open: isOpen }" :data-holder="holder">
    <PegasusMark v-if="holder === 'agent'" simple class="holder" :size="18" />
    <WindowIcon v-else name="user" class="holder" :size="18" />
    <p role="status">
      <strong>{{ t(`takeover.${holder}.title`) }}</strong> {{ detail }}
    </p>
    <!-- The text can be longer than its two lines, and says what the agent gets. -->
    <button
      v-if="holder === 'user'"
      type="button"
      class="link"
      name="takeover-details"
      :aria-expanded="isOpen"
      @mousedown.prevent
      @click="isOpen = !isOpen"
    >
      {{ t(isOpen ? 'takeover.showLess' : 'takeover.showMore') }}
    </button>
    <button
      v-if="holder === 'user'"
      type="button"
      class="primary"
      name="hand-back"
      :disabled="handingBack || blocked !== ''"
      @click="handBack"
    >
      {{ t(shared ? 'share.banner.handOver' : 'takeover.handBack') }}
    </button>
    <StopSharingButton v-if="shared" :session-id="sessionId" />
  </section>
</template>

<style scoped>
strong {
  color: var(--text);
}

/*
 * One height for every state: another one would resize the remote terminal under
 * the first key of the user. All of a longer text covers the terminal instead.
 */
.takeover {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  display: flex;
  gap: 12px;
  align-items: center;
  height: 56px;
  padding: 0 10px 0 18px;
  border-bottom: 1px solid var(--border);
  background: var(--surface-raised);
}

/* The buttons stay where they were. */
.open {
  align-items: flex-start;
  height: auto;
  min-height: 56px;
  max-height: 100%;
  padding-block: 10px;
  overflow-y: auto;
}

.holder {
  color: var(--text-muted);
}

[data-holder='agent'] .holder {
  color: var(--agent);
}

.takeover[data-holder='user'] {
  border-bottom-color: var(--you);
}

[data-holder='user'] .holder,
[data-holder='user'] strong {
  color: var(--you);
}

/* The terminal makes room, so the banner covers none of its lines. */
:global(.terminal:has(> .overlays > .takeover)) {
  padding-top: 56px;
}

p {
  display: -webkit-box;
  flex: 1;
  overflow: hidden;
  color: var(--text-muted);
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
}

.open p {
  display: block;
}

.link {
  color: var(--text-muted);
}

/* The width of narrowWindow in useSidebarStore.ts. Who controls it stays readable. */
@media (max-width: 760px) {
  .takeover {
    gap: 8px;
    padding-left: 12px;
  }

  [data-holder='user'] .holder {
    display: none;
  }

  .takeover :deep(button:not(.link)) {
    padding: 0 8px;
    font-size: 12px;
  }

  .open {
    flex-wrap: wrap;
  }

  .open p {
    flex: 1 0 100%;
    order: 1;
  }

  .open .link {
    margin-left: auto;
  }
}

/* The smallest window: one line, and the rest behind its button. */
@media (max-height: 460px) {
  .takeover:not(.open) {
    height: 34px;
  }

  .takeover :deep(button) {
    min-height: 28px;
  }

  p {
    -webkit-line-clamp: 1;
    line-clamp: 1;
  }

  :global(.terminal:has(> .overlays > .takeover)) {
    padding-top: 34px;
  }
}
</style>
