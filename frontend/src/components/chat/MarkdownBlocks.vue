<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { MarkdownBlock } from '../../composables/chat/markdownBlocks'
import type { TerminalClipboard } from '../../services/terminal/terminalClipboard'
import CommandToCopy from '../claudecode/CommandToCopy.vue'
import { MarkdownSpans } from './MarkdownSpans'

/** The blocks of a text, and those in its lists and quotes. */
defineProps<{
  blocks: readonly MarkdownBlock[]
  clipboard: TerminalClipboard
  openLink: (address: string) => void
}>()

const { t } = useI18n()
</script>

<template>
  <template v-for="(block, index) in blocks" :key="index">
    <p v-if="block.type === 'paragraph'">
      <MarkdownSpans :spans="block.spans" :open-link="openLink" />
    </p>
    <h3 v-else-if="block.type === 'heading'">
      <MarkdownSpans :spans="block.spans" :open-link="openLink" />
    </h3>
    <CommandToCopy
      v-else-if="block.type === 'code'"
      :command="block.text"
      :clipboard="clipboard"
      :copy-label="t('chat.copyCode')"
    />
    <component
      :is="block.start === null ? 'ul' : 'ol'"
      v-else-if="block.type === 'list'"
      :start="block.start ?? undefined"
    >
      <li v-for="(item, line) in block.items" :key="line">
        <MarkdownBlocks :blocks="item" :clipboard="clipboard" :open-link="openLink" />
      </li>
    </component>
    <blockquote v-else-if="block.type === 'quote'">
      <MarkdownBlocks :blocks="block.blocks" :clipboard="clipboard" :open-link="openLink" />
    </blockquote>
    <hr v-else />
  </template>
</template>

<style scoped>
p,
h3 {
  margin: 0;
  overflow-wrap: anywhere;
  white-space: pre-line;
}

h3 {
  font: 600 14px / 1.4 var(--font-ui);
}

ul,
ol {
  display: grid;
  gap: 4px;
  margin: 0;
  padding-left: 20px;
}

li > * + *,
blockquote > * + * {
  margin-top: 6px;
}

blockquote {
  margin: 0;
  padding-left: 10px;
  border-left: 2px solid var(--border);
  color: var(--text-muted);
}

hr {
  width: 100%;
  margin: 0;
  border: 0;
  border-top: 1px solid var(--border);
}

:deep(code) {
  font: 400 12px / 1.4 var(--font-terminal);
}
</style>
