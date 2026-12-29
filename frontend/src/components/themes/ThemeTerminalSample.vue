<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { isLightTheme } from '../../services/themes/themeTones'
import type { Theme } from '../../types/themes/theme'

/** What a few commands look like in a theme. */
const props = defineProps<{ theme: Theme }>()

const { t } = useI18n()
const prompt = computed(() => {
  const { green, blue, brightGreen, brightBlue } = props.theme.terminal
  const isLight = isLightTheme(props.theme)
  return { login: isLight ? green : brightGreen, folder: isLight ? blue : brightBlue }
})
</script>

<template>
  <!-- A sample of what a terminal shows, so not a text of the interface. -->
  <div class="sample" role="img" :aria-label="t('themes.editor.preview')">
    <div v-for="command in ['git diff --stat', 'systemctl is-active storefront']" :key="command">
      <span :style="{ color: prompt.login }">deploy@web-prod-1</span>:<span
        :style="{ color: prompt.folder }"
        >~/app</span
      >$ {{ command }}
      <div v-if="command.startsWith('git')">
        src/server.ts | 12 <span :style="{ color: theme.terminal.green }">+++++++++</span
        ><span :style="{ color: theme.terminal.red }">---</span>
      </div>
      <div v-else :style="{ color: theme.terminal.yellow }">activating</div>
    </div>
  </div>
</template>

<style scoped>
.sample {
  padding: 11px 14px;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  font: 400 12.5px / 1.55 var(--font-terminal);
  white-space: nowrap;
}
</style>
