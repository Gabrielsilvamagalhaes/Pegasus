<script setup lang="ts">
import { computed, nextTick, onMounted, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { partsOf } from '../../services/files/filePath'
import { shownText } from '../../services/files/shownText'
import WindowIcon from '../icons/WindowIcon.vue'

/** The folder at the top of the tree. Each part of its path puts that folder there. */
const props = defineProps<{ path: string; terminalFolder: string }>()
const emit = defineEmits<{ pick: [path: string]; terminal: [] }>()

const { t } = useI18n()
const parts = computed(() => (props.path ? partsOf(props.path) : []))
const list = useTemplateRef<HTMLElement>('list')

/** The end of a long path says most. */
async function showEnd(): Promise<void> {
  await nextTick()
  if (list.value) list.value.scrollLeft = list.value.scrollWidth
}
onMounted(showEnd)
watch(() => props.path, showEnd)
</script>

<template>
  <div class="line">
    <nav ref="list" :aria-label="t('files.panel.path')">
      <template v-for="(part, index) in parts" :key="part.path">
        <WindowIcon v-if="index" name="chevronRight" :size="12" />
        <button
          type="button"
          name="pick-root"
          :aria-current="index === parts.length - 1 ? 'location' : undefined"
          :aria-label="index ? undefined : t('files.panel.root')"
          :title="shownText(part.path)"
          @click="emit('pick', part.path)"
        >
          {{ shownText(part.name) }}
        </button>
      </template>
    </nav>
    <button
      type="button"
      class="icon"
      name="go-to-terminal-folder"
      :disabled="!terminalFolder"
      :aria-label="t('files.panel.goToTerminal')"
      :title="t('files.panel.goToTerminal')"
      @click="emit('terminal')"
    >
      <WindowIcon name="promptLine" :size="16" />
    </button>
  </div>
</template>

<style scoped>
.line {
  display: flex;
  flex: none;
  align-items: center;
  min-height: 28px;
  padding-left: 11px;
}

nav {
  display: flex;
  flex: 1;
  align-items: center;
  min-width: 0;
  overflow-x: auto;
  color: var(--text-muted);
  scrollbar-width: none;
}

nav button {
  min-height: 24px;
  padding: 0 5px;
  border: 0;
  border-radius: 5px;
  color: var(--text-muted);
  font: 12px var(--font-terminal);
  white-space: pre;
}

nav button:focus-visible {
  outline-offset: -2px;
}

nav button[aria-current] {
  color: var(--text);
}

.icon {
  width: 28px;
  min-height: 28px;
}
</style>
