<script setup lang="ts">
import { onBeforeUnmount, onMounted, useTemplateRef } from 'vue'
import { useTerminalStream } from '../../composables/terminal/useTerminalStream'
import { injectRequired } from '../../services/injectRequired'
import { terminalScreenKey } from '../../services/terminal/terminalScreen'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import type { TerminalSessionId } from '../../types/terminal/terminal'

const props = defineProps<{ sessionId: TerminalSessionId }>()

const container = useTemplateRef<HTMLElement>('container')
const stream = useTerminalStream(
  injectRequired(terminalServiceKey),
  injectRequired(terminalScreenKey),
)
let detach = () => {}

onMounted(() => {
  if (container.value) detach = stream.attach(container.value, props.sessionId)
})
onBeforeUnmount(() => detach())
</script>

<template>
  <div class="pane">
    <div ref="container" class="screen" />
  </div>
</template>

<style scoped>
/* The padding sits outside the element the terminal measures itself against. */
.pane {
  height: 100%;
  padding: 6px 0 6px 8px;
}

.screen {
  height: 100%;
  overflow: hidden;
}
</style>
