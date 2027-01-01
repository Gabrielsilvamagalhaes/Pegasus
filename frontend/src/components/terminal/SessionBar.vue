<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { programFeature } from '../../composables/tabs/programFeature'
import { useLostTabStore } from '../../stores/reconnect/useLostTabStore'
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'
import { useSessionDirectoryStore } from '../../stores/terminal/useSessionDirectoryStore'
import type { SessionTab } from '../../types/tabs/tab'
import SystemLogo from '../icons/SystemLogo.vue'
import WindowIcon from '../icons/WindowIcon.vue'
import SplitButton from '../tabs/SplitButton.vue'
import { type TabExtension, tabActionEntries } from '../tabs/tabExtensions'
import FontSizeButtons from './FontSizeButtons.vue'

const props = withDefaults(defineProps<{ tab: SessionTab; actions?: readonly TabExtension[] }>(), {
  actions: () => tabActionEntries,
})
const emit = defineEmits<{ disconnect: []; closeTab: [] }>()

const { t } = useI18n()
const shortcuts = useShortcutStore()
const target = computed(() => t('terminal.session.target', { ...props.tab }))
// Another port than the usual one can be another server, so it is said.
const address = computed(() =>
  props.tab.port === 22 ? t('terminal.session.address', { ...props.tab }) : target.value,
)
const losses = useLostTabStore()
const directories = useSessionDirectoryStore()
const directory = computed(() =>
  props.tab.endReason
    ? (props.tab.waiting?.directory ?? '')
    : directories.directoryOf(props.tab.sessionId),
)
const targetTitle = computed(() => {
  const [copy, paste] = [shortcuts.bindings.copy[0], shortcuts.bindings.paste[0]]
  return [
    t('terminal.session.connectedAs', { target: target.value }),
    copy && t('terminal.session.copyKeys', { keys: copy }),
    paste && t('terminal.session.pasteKeys', { keys: paste }),
  ]
    .filter(Boolean)
    .join(' ')
})
/** The strip above the bar says why there is nothing to switch here. */
const isCaredFor = computed(() => losses.shownOf(props.tab.tabId) !== null)
const endedText = computed(() => {
  if (isCaredFor.value) return ''
  const { program, endReason } = props.tab
  if (program && endReason === 'exited') {
    return t(`${programFeature(program)}.tab.ended.${program.kind}`)
  }
  return endReason && endReason !== 'not_opened' ? t(`terminal.ended.${endReason}`) : ''
})
const programTitle = computed(() => {
  const { program } = props.tab
  return program && t(`${programFeature(program)}.tab.program`)
})
</script>

<template>
  <div class="bar">
    <span v-if="tab.program" class="fact program" :title="programTitle">
      <WindowIcon v-if="tab.program.kind === 'service-logs'" name="server" :size="14" />
      <SystemLogo v-else name="docker" :size="14" />
      <span class="value">{{ tab.program.name }}</span>
    </span>
    <span class="fact" :title="targetTitle">
      <WindowIcon name="user" :size="14" />
      <span class="value">{{ address }}</span>
    </span>
    <span v-if="directory" class="fact directory" :title="t('terminal.session.directory')">
      <WindowIcon name="folder" :size="14" />
      <span class="value">{{ directory }}</span>
    </span>
    <span v-if="endedText" class="ended" role="status">{{ endedText }}</span>
    <span class="space" />
    <!-- There is nothing to act on until it is connected. -->
    <template v-if="!isCaredFor && !tab.waiting">
      <component :is="action" v-for="(action, index) in actions" :key="index" :tab="tab" />
      <SplitButton />
      <FontSizeButtons />
      <button
        v-if="tab.endReason"
        type="button"
        class="quiet small"
        name="close-session-tab"
        @click="emit('closeTab')"
      >
        {{ t('terminal.session.closeTab') }}
      </button>
      <button
        v-else
        type="button"
        class="icon leave"
        name="disconnect"
        :aria-label="t('terminal.session.disconnect')"
        :title="t('terminal.session.disconnect')"
        @click="emit('disconnect')"
      >
        <WindowIcon name="leave" :size="17" />
      </button>
    </template>
  </div>
</template>

<style scoped>
.bar {
  container: session-bar / inline-size;
  /* The list of ports stands on it. */
  position: relative;
  display: flex;
  flex: none;
  gap: 4px 6px;
  align-items: center;
  min-height: var(--session-bar);
  padding: 6px 10px;
  border-top: 1px solid var(--border);
  background: var(--surface-raised);
}

.fact {
  display: flex;
  gap: 7px;
  align-items: center;
  flex: 0 1 auto;
  min-width: 58px;
  height: 28px;
  padding: 0 10px;
  border-radius: 7px;
  background: var(--surface-selected);
}

/* Who is connected gives way before what runs here. */
.program {
  flex-shrink: 0.2;
}

.leave {
  flex: none;
  width: 28px;
  min-height: 28px;
}

.value {
  overflow: hidden;
  font: 400 12px / 1.4 var(--font-terminal);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ended {
  overflow: hidden;
  color: var(--text-muted);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.space {
  flex: 1;
}

/* The chat makes the bar narrow, and so does the window. The tab names the folder too,
   and Ctrl with plus or minus changes the font. */
@container session-bar (max-width: 620px) {
  .directory {
    display: none;
  }
}

@container session-bar (max-width: 440px) {
  .bar :deep([name^="font-"]) {
    display: none;
  }
}

/* It is lower there: see --session-bar. */
@media (max-height: 460px) {
  .bar {
    padding: 2px 6px;
  }
}
</style>
