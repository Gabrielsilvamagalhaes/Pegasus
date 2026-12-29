<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { TerminalPreferences } from '../../types/terminal/terminalPreferences'

/** A line of a terminal, to see the size and the cursor before going back to a real one. */
defineProps<{ fontSize: number; preferences: TerminalPreferences }>()

const { t } = useI18n()
</script>

<template>
  <!-- A sample of what a terminal shows, so not a text of the interface. -->
  <div
    class="preview"
    role="img"
    :aria-label="t('settings.terminal.preview')"
    :style="{ fontSize: `${fontSize}px` }"
  >
    <span class="login">deploy@web-prod-1</span>:<span class="folder">~</span>$ <span>git pull</span
    ><span
      class="cursor"
      :data-shape="preferences.cursorShape"
      :class="{ blinking: preferences.isCursorBlinking }"
    />
  </div>
</template>

<style scoped>
.preview {
  padding: 12px 14px;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  font-family: var(--font-terminal);
  line-height: 1.5;
  white-space: nowrap;
}

/* The colours of a usual prompt. */
.login {
  color: var(--success);
}

.folder {
  color: var(--you);
}

.cursor {
  display: inline-block;
  width: 0.6em;
  height: 1.25em;
  margin-left: 1px;
  vertical-align: -0.25em;
}

.cursor[data-shape="block"] {
  background: var(--you);
}

.cursor[data-shape="line"] {
  border-left: 2px solid var(--you);
}

.cursor[data-shape="underline"] {
  border-bottom: 2px solid var(--you);
}

.blinking {
  animation: cursor-blink 1.1s steps(1) infinite;
}

@keyframes cursor-blink {
  50% {
    opacity: 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .blinking {
    animation: none;
  }
}
</style>
