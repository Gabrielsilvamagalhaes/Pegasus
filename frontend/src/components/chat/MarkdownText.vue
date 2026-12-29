<script setup lang="ts">
import { computed, inject } from 'vue'
import { readMarkdown } from '../../composables/chat/markdownBlocks'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import { linkOpenerKey } from '../../services/window/linkOpener'
import MarkdownBlocks from './MarkdownBlocks.vue'

/** What the agent wrote, safe to show: see readMarkdown. */
const props = defineProps<{ text: string; clipboard: TerminalClipboard }>()

// Optional: without it the address of a link can still be read.
const links = inject(linkOpenerKey, null)
const blocks = computed(() => readMarkdown(props.text))

function openLink(address: string): void {
  links?.open(address).catch((error: unknown) => {
    console.info(JSON.stringify({ event: 'link_open_failed', reason: String(error) }))
  })
}
</script>

<template>
  <div class="text">
    <MarkdownBlocks :blocks="blocks" :clipboard="clipboard" :open-link="openLink" />
  </div>
</template>

<style scoped>
.text {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 8px;
  line-height: 1.5;
  user-select: text;
}
</style>
