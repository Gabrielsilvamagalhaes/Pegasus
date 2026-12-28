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
    <div class="panic" :class="{ 'over-modal': dialog }">
      <PanicBar :service="service" />
    </div>
  </Teleport>
  <!-- Its room in the header stays, so nothing there moves behind the dialog. -->
  <div v-if="service && dialog" class="room" />
</template>

<style scoped>
/* What is in it takes its places in the header. */
.panic {
  display: contents;
}

.room {
  flex: none;
  width: 116px;
}

.over-modal {
  position: fixed;
  inset: 8px 8px auto auto;
  z-index: 60;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  justify-content: flex-end;
  max-width: calc(100% - 16px);
  color: var(--text);
}
</style>
