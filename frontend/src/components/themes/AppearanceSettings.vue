<script setup lang="ts">
import { nextTick, useTemplateRef, watch } from 'vue'
import { useThemeStore } from '../../stores/themes/useThemeStore'
import FontChoice from '../fonts/FontChoice.vue'
import OpeningChoice from '../opening/OpeningChoice.vue'
import FileIconChoice from './FileIconChoice.vue'
import GlassLookFields from './GlassLookFields.vue'
import ThemeEditor from './ThemeEditor.vue'
import ThemeGallery from './ThemeGallery.vue'

/** How the window looks. A theme that is being edited takes the place of the rest. */
const store = useThemeStore()
const content = useTemplateRef<HTMLElement>('content')

// The button that was clicked is gone with what it was in, and the focus with it.
watch(
  () => store.draft === null,
  async (isGallery) => {
    await nextTick()
    const name = isGallery ? 'edit-theme' : 'theme-name'
    content.value?.querySelector<HTMLElement>(`[name=${name}]`)?.focus()
  },
)
</script>

<template>
  <div ref="content">
    <ThemeEditor v-if="store.draft" :draft="store.draft" />
    <div v-else class="gallery">
      <ThemeGallery />
      <GlassLookFields v-if="store.chosen.material === 'glass'" />
      <FontChoice />
      <FileIconChoice />
      <OpeningChoice />
    </div>
  </div>
</template>

<style scoped>
.gallery {
  display: grid;
  gap: 22px;
}

.gallery > :not(:first-child) {
  padding-top: 20px;
  border-top: 1px solid var(--border);
}
</style>
