<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useThemeName } from '../../composables/themes/useThemeName'
import { injectRequired } from '../../services/injectRequired'
import { isOfGlassPair, withOneGlass } from '../../services/themes/glassPair'
import { themeStorageKey } from '../../services/themes/themeStorage'
import { useThemeStore } from '../../stores/themes/useThemeStore'
import WindowIcon from '../icons/WindowIcon.vue'
import ChoiceCard from './ChoiceCard.vue'
import GlassShadeChoice from './GlassShadeChoice.vue'
import ThemeMiniature from './ThemeMiniature.vue'

/** Every theme. The one that is clicked counts at once, for the whole window. */
const { t } = useI18n()
const storage = injectRequired(themeStorageKey)
const store = useThemeStore()
const nameOf = useThemeName()

const cards = computed(() => withOneGlass(store.themes, store.chosen.id))
const isOwn = computed(() => store.isOwn(store.chosen.id))
const note = computed(() =>
  isOwn.value
    ? t('themes.ownNote')
    : t('themes.copyNote', { name: nameOf(store.chosen) }),
)

function onEditClick(): void {
  store.edit(t('themes.copyName', { name: nameOf(store.chosen) }))
}
</script>

<template>
  <section aria-labelledby="themes-title">
    <div class="heading">
      <h2 id="themes-title">{{ t('themes.title') }}</h2>
      <button
        type="button"
        name="edit-theme"
        :title="isOwn ? undefined : t('themes.customizeNote')"
        @click="onEditClick"
      >
        <WindowIcon name="pencil" :size="15" />
        {{ t(isOwn ? 'themes.edit' : 'themes.customize') }}
      </button>
    </div>
    <fieldset class="cards" aria-labelledby="themes-title">
      <ChoiceCard
        v-for="theme in cards"
        :key="theme.id"
        :name="`theme-${theme.id}`"
        :title="nameOf(theme)"
        :is-chosen="theme.id === store.chosen.id"
        @click="store.choose(storage, theme.id)"
      >
        <ThemeMiniature :theme="theme" />
        <template v-if="store.isOwn(theme.id)" #aside>
          <span class="own">{{ t('themes.yours') }}</span>
        </template>
        <template v-else-if="theme.material === 'glass'" #note>
          <span class="badge experimental">{{ t('themes.experimental') }}</span>
        </template>
      </ChoiceCard>
    </fieldset>
    <GlassShadeChoice v-if="isOfGlassPair(store.chosen.id)" />
    <p class="note">{{ note }}</p>
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 12px;
}

.heading {
  display: flex;
  gap: 12px;
  align-items: center;
}

h2 {
  flex: 1;
}

.cards {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}

/* Under the name: beside it there is no room in a window of middle width. */
.experimental {
  justify-self: start;
  margin-left: 5px;
  color: var(--text-muted);
}

.own {
  color: var(--text-muted);
  font-weight: 400;
  font-size: 12px;
}

.note {
  color: var(--text-muted);
}

@media (max-width: 760px) {
  .cards {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
