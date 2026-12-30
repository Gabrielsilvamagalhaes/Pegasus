<script setup lang="ts">
import { computed, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { defaultGlassLook, glassLookStorageKey } from '../../services/glass/glassLookStorage'
import { injectRequired } from '../../services/injectRequired'
import { useGlassLookStore } from '../../stores/glass/useGlassLookStore'
import { type GlassLook, glassMotions } from '../../types/glass/glassLook'
import SettingLine from '../settings/SettingLine.vue'
import SettingSwitch from '../settings/SettingSwitch.vue'
import GlassWallpaperChoice from './GlassWallpaperChoice.vue'

/** How the glass looks and moves. Each change counts at once, for every theme of glass. */
const { t } = useI18n()
const id = useId()
const storage = injectRequired(glassLookStorageKey)
const store = useGlassLookStore()
store.load(storage)

const percents = ['tint', 'bend'] as const
const hasDefaults = computed(
  () => JSON.stringify(store.look) === JSON.stringify(defaultGlassLook),
)
const change = (wanted: Partial<GlassLook>) => store.change(storage, wanted)

function onPercentInput(name: (typeof percents)[number], { target }: Event): void {
  change({ [name]: Number((target as HTMLInputElement).value) })
}
</script>

<template>
  <section :aria-labelledby="`${id}-title`">
    <div class="heading">
      <h2 :id="`${id}-title`">
        {{ t('themes.look.title') }}
        <span class="badge">{{ t('themes.experimental') }}</span>
      </h2>
      <button
        type="button"
        class="quiet small"
        name="reset-glass"
        :disabled="hasDefaults"
        @click="change(defaultGlassLook)"
      >
        {{ t('themes.look.reset') }}
      </button>
    </div>
    <p v-if="store.effort !== 'full'" class="note" role="status">
      {{ t(`themes.look.effort.${store.effort}`) }}
    </p>
    <GlassWallpaperChoice
      :chosen="store.look.wallpaper"
      @choose="change({ wallpaper: $event })"
    />
    <SettingLine v-for="name in percents" :key="name">
      <template #name>
        <label :for="`${id}-${name}`">{{ t(`themes.look.${name}`) }}</label>
        <p :id="`${id}-${name}-note`" class="note">{{ t(`themes.look.${name}Note`) }}</p>
      </template>
      <input
        :id="`${id}-${name}`"
        type="range"
        min="0"
        max="100"
        :name="`glass-${name}`"
        :aria-describedby="`${id}-${name}-note`"
        :value="store.look[name]"
        @input="onPercentInput(name, $event)"
      />
      <output :for="`${id}-${name}`">{{ store.look[name] }}</output>
    </SettingLine>
    <SettingLine>
      <template #name>
        <span :id="`${id}-motion`">{{ t('themes.look.motion') }}</span>
      </template>
      <fieldset class="motions" data-glass-thumb :aria-labelledby="`${id}-motion`">
        <button
          v-for="motion in glassMotions"
          :key="motion"
          type="button"
          class="quiet"
          :name="`glass-motion-${motion}`"
          :aria-pressed="store.look.motion === motion"
          @click="change({ motion })"
        >
          {{ t(`themes.look.motions.${motion}`) }}
        </button>
      </fieldset>
    </SettingLine>
    <SettingSwitch
      name="glass-drifts"
      :label="t('themes.look.drifts')"
      :note="t('themes.look.driftsNote')"
      :checked="store.look.drifts"
      @change="change({ drifts: $event })"
    />
  </section>
</template>

<style scoped src="./glassLookFields.css"></style>
