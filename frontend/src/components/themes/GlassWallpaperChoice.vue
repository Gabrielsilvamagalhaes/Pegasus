<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { wallpaperColors } from '../../services/glass/wallpapers'
import { type GlassWallpaper, glassWallpapers } from '../../types/glass/glassLook'
import ChoiceCard from './ChoiceCard.vue'

/** What is behind the glass, each with a picture of its waves. */
defineProps<{ chosen: GlassWallpaper }>()
const emit = defineEmits<{ choose: [wallpaper: GlassWallpaper] }>()

const { t } = useI18n()

function pictureOf(wallpaper: GlassWallpaper): string {
  const [ground, first, second, third, fourth] = wallpaperColors[wallpaper]
  return [
    `radial-gradient(70% 90% at 12% 118%, ${fourth} 60%, transparent 61%)`,
    `radial-gradient(80% 100% at 88% 122%, ${third} 62%, transparent 63%)`,
    `radial-gradient(90% 110% at 34% 128%, ${second} 72%, transparent 73%)`,
    `linear-gradient(${ground}, ${first})`,
  ].join(', ')
}
</script>

<template>
  <fieldset :aria-label="t('themes.look.wallpaper')">
    <ChoiceCard
      v-for="wallpaper in glassWallpapers"
      :key="wallpaper"
      :name="`wallpaper-${wallpaper}`"
      :title="t(`themes.look.wallpapers.${wallpaper}`)"
      :is-chosen="wallpaper === chosen"
      @click="emit('choose', wallpaper)"
    >
      <span class="picture" aria-hidden="true" :style="{ background: pictureOf(wallpaper) }" />
    </ChoiceCard>
  </fieldset>
</template>

<style scoped>
fieldset {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}

.picture {
  height: 46px;
  border-radius: 7px;
}

@media (max-width: 760px) {
  fieldset {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
