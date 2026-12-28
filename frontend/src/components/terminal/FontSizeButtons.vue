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

const { t } = useI18n()
const fontSize = useTerminalFontSize(injectRequired(fontSizeStorageKey))
</script>

<template>
  <button
    v-for="{ name, change } in changes"
    :key="name"
    type="button"
    class="quiet small"
    :name="name"
    :aria-label="t(`terminal.session.${change}`)"
    :title="t(`terminal.session.${change}`)"
    @click="fontSize.apply(change)"
  >
    {{ t(`terminal.session.${change}Symbol`) }}
  </button>
</template>
