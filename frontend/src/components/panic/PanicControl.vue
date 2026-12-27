<script setup lang="ts">
import { inject } from 'vue'
import { useTopModalDialog } from '../../composables/panic/useTopModalDialog'
import { panicServiceKey } from '../../services/panic/panicService'
import PanicBar from './PanicBar.vue'

// Optional: a window built without the service shows no button and still works.
const service = inject(panicServiceKey, null)
const dialog = useTopModalDialog()
</script>

<template>
  <!-- A modal dialog makes all outside it inert, so the panic button moves in. It
       keeps its place on screen, and no dialog has to know of it (issue #17). -->
  <Teleport v-if="service" :to="dialog ?? 'body'" :disabled="!dialog">
    <div :class="{ 'over-modal': dialog }">
      <PanicBar :service="service" />
    </div>
  </Teleport>
</template>

<style scoped>
.over-modal {
  position: fixed;
  inset: 0 0 auto;
  background: var(--surface);
  color: var(--text);
}
</style>
