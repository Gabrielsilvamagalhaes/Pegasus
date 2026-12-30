<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { promptColorsOf } from '../../services/themes/themeTones'
import { useThemeStore } from '../../stores/themes/useThemeStore'

/** Letters that some fonts draw alike, in what a few commands print. */
const { t } = useI18n()
const themes = useThemeStore()
const prompt = computed(() => promptColorsOf(themes.shown))
const colors = computed(() => themes.shown.terminal)
const commits = [
  { hash: '0f1l8O', kind: 'fix', title: 'retry when i != 0' },
  { hash: 'a7I1c0', kind: 'feat', title: 'cart => checkout' },
]
</script>

<template>
  <!-- A sample of what a terminal shows, so not a text of the interface. -->
  <div class="sample" role="img" :aria-label="t('fonts.preview')">
    <div v-for="command in ['git log --oneline -2', 'systemctl is-active web', '']" :key="command">
      <span :style="{ color: prompt.login }">deploy@web-prod-1</span>:<span
        :style="{ color: prompt.folder }"
        >~/app</span
      >$ {{ command }}<i v-if="!command" class="cursor" />
      <template v-if="command.startsWith('git')">
        <div v-for="{ hash, kind, title } in commits" :key="hash">
          <span :style="{ color: colors.yellow }">{{ hash }}</span> <b>{{ kind }}</b>: {{ title }}
        </div>
      </template>
      <div v-else-if="command" :style="{ color: colors.green }">active</div>
    </div>
  </div>
</template>

<style scoped>
.sample {
  padding: 12px 14px;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
  font: 400 13px / 1.55 var(--font-terminal);
  /* A terminal draws each letter by itself, so != and => are never one sign. */
  font-variant-ligatures: none;
  white-space: nowrap;
}

.cursor {
  display: inline-block;
  width: 0.6em;
  height: 1.25em;
  vertical-align: -0.25em;
  background: var(--you);
}
</style>
