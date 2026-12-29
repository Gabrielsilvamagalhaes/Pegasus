<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useHostIconChoice } from '../../composables/hosticons/useHostIconChoice'
import { useHostFormSection } from '../../composables/hosts/useHostForm'
import { hostIconServiceKey } from '../../services/hosticons/hostIconService'
import { injectRequired } from '../../services/injectRequired'
import { useHostIconStore } from '../../stores/hosticons/useHostIconStore'
import type { Host } from '../../types/hosts/host'
import HostIconMark from './HostIconMark.vue'
import HostIconPicker from './HostIconPicker.vue'

/** The button before the name of a host, which opens the icons to choose from. */
const props = defineProps<{ host: Host | null }>()

const { t } = useI18n()
const store = useHostIconStore()
const choice = useHostIconChoice(
  injectRequired(hostIconServiceKey),
  useHostFormSection(),
  props.host?.id ?? null,
)
const system = computed(() => store.iconOf(props.host?.id ?? null).system)
const isOpen = ref(false)
const root = useTemplateRef<HTMLElement>('root')
const opener = useTemplateRef<HTMLButtonElement>('opener')

async function onOpenerClick(): Promise<void> {
  isOpen.value = !isOpen.value
  await nextTick()
  root.value?.querySelector<HTMLElement>('[role=dialog] [aria-pressed=true]')?.focus()
}
function close(): void {
  isOpen.value = false
  opener.value?.focus()
}
/** The dialog of the system takes the focus from the window, and gives no other element. */
function onFocusout({ relatedTarget }: FocusEvent): void {
  if (relatedTarget instanceof Node && !root.value?.contains(relatedTarget)) isOpen.value = false
}
</script>

<template>
  <!-- biome-ignore lint/a11y/noStaticElementInteractions: the events are those of the buttons in it -->
  <div ref="root" class="icon-field" @focusout="onFocusout" @keydown.esc.stop="isOpen && close()">
    <span>{{ t('hosticons.field') }}</span>
    <button
      ref="opener"
      type="button"
      name="choose-host-icon"
      :aria-label="t('hosticons.choose')"
      :title="t('hosticons.choose')"
      aria-haspopup="dialog"
      :aria-expanded="isOpen"
      @click="onOpenerClick"
    >
      <HostIconMark :shown="{ icon: choice.icon.value, system }" :size="20" />
    </button>
    <HostIconPicker v-if="isOpen" :choice="choice" :system="system" />
  </div>
</template>

<style scoped>
.icon-field {
  display: grid;
  gap: 6px;
  color: var(--text-muted);
}

button {
  width: 44px;
  padding: 0;
  background: var(--surface);
}
</style>
