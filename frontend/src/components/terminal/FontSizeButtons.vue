<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useTerminalFontSize } from '../../composables/terminal/useTerminalFontSize'
import type { FontShortcut } from '../../composables/terminal/useTerminalStream'
import { injectRequired } from '../../services/injectRequired'
import { fontSizeStorageKey } from '../../services/terminal/fontSizeStorage'

const changes = [
  { name: 'font-smaller', change: 'fontSmaller' },
  { name: 'font-larger', change: 'fontLarger' },
] as const satisfies readonly { name: string; change: FontShortcut }[]

defineSlots<{ default?(): unknown }>()
const { t } = useI18n()
const fontSize = useTerminalFontSize(injectRequired(fontSizeStorageKey))
</script>

<template>
  <template v-for="{ name, change } in changes" :key="name">
    <button
      type="button"
      class="quiet small"
      :name="name"
      :aria-label="t(`terminal.session.${change}`)"
      :title="t(`terminal.session.${change}`)"
      @click="fontSize.apply(change)"
    >
      {{ t(`terminal.session.${change}Symbol`) }}
    </button>
    <!-- Between the two, for a place that also shows the size. -->
    <slot v-if="change === 'fontSmaller'" />
  </template>
</template>
