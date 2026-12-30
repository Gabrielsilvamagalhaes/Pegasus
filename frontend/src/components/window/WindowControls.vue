<script setup lang="ts">
import { computed, inject, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { windowFrameKey } from '../../services/window/windowFrame'
import WindowIcon from '../icons/WindowIcon.vue'
import AboveModal from './AboveModal.vue'
import { controlsWidth, headerEdge } from './headerPlaces'

// Optional: a window built without the service shows no button and still works.
const frame = inject(windowFrameKey, null)
const { t } = useI18n()
const isMaximised = ref(false)
const maximiseText = computed(() => t(isMaximised.value ? 'window.restore' : 'window.maximise'))
let stopListening: (() => void) | undefined

onMounted(async () => {
  if (!frame) return
  stopListening = frame.onMaximisedChange((now) => {
    isMaximised.value = now
  })
  isMaximised.value = await frame.isMaximised()
})
onBeforeUnmount(() => stopListening?.())
</script>

<template>
  <AboveModal v-if="frame" :width="controlsWidth" :right="headerEdge">
    <!-- mousedown.prevent: a click leaves the focus where it is, as in the terminal. -->
    <div class="controls" data-glass="cap" :style="{ width: `${controlsWidth}px` }">
      <button
        type="button"
        class="icon"
        name="minimise-window"
        :aria-label="t('window.minimise')"
        :title="t('window.minimise')"
        @mousedown.prevent
        @click="frame.minimise()"
      >
        <WindowIcon name="minimise" :size="15" />
      </button>
      <button
        type="button"
        class="icon"
        name="maximise-window"
        :aria-label="maximiseText"
        :title="maximiseText"
        @mousedown.prevent
        @click="frame.toggleMaximise()"
      >
        <WindowIcon :name="isMaximised ? 'restore' : 'maximise'" :size="15" />
      </button>
      <button
        type="button"
        class="icon close"
        name="close-window"
        :aria-label="t('window.close')"
        :title="t('window.close')"
        @mousedown.prevent
        @click="frame.close()"
      >
        <WindowIcon name="close" :size="15" />
      </button>
    </div>
  </AboveModal>
</template>

<style scoped>
.controls {
  display: flex;
  flex: none;
  justify-content: space-between;
}

button {
  width: 28px;
  min-height: 28px;
}

.close:hover {
  background: var(--danger);
  color: var(--text-on-color);
}
</style>
