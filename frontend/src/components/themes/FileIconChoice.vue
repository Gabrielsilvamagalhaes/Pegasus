<script setup lang="ts">
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { fileIconSetKey } from '../../services/files/icons/fileIconSet'
import { fileIconStorageKey } from '../../services/files/icons/fileIconStorage'
import { injectRequired } from '../../services/injectRequired'
import { isLightTheme } from '../../services/themes/themeTones'
import { useFileIconStore } from '../../stores/files/useFileIconStore'
import { useThemeStore } from '../../stores/themes/useThemeStore'
import { fileIconStyles } from '../../types/files/fileIcon'
import type { FileKind } from '../../types/files/files'
import WindowIcon from '../icons/WindowIcon.vue'
import ChoiceCard from './ChoiceCard.vue'

/** The icons of the Files tab and of the open files. */
const { t } = useI18n()
const storage = injectRequired(fileIconStorageKey)
const loadSet = inject(fileIconSetKey, null)
const icons = useFileIconStore()
const themes = useThemeStore()
icons.load(storage)
// To be seen here, also by who has the simple ones.
if (loadSet) void icons.need(loadSet)

const folders: FileKind[] = ['folder', 'folder']
const samples = ['src', 'docker', 'a.sh', 'nginx.conf', 'Dockerfile', 'a.py', 'a.yml', 'a.md']
const addresses = computed(() => {
  const isOnLight = isLightTheme(themes.shown)
  return samples.map((name, at) =>
    icons.set?.addressOf({ name, kind: folders[at] ?? 'file', isUnfolded: false }, isOnLight),
  )
})
</script>

<template>
  <section aria-labelledby="file-icons-title">
    <h2 id="file-icons-title">{{ t('themes.fileIcons.title') }}</h2>
    <fieldset class="styles" aria-labelledby="file-icons-title">
      <ChoiceCard
        v-for="style in fileIconStyles"
        :key="style"
        :name="`file-icons-${style}`"
        :title="t(`themes.fileIcons.${style}`)"
        :is-chosen="icons.style === style"
        @click="icons.choose(storage, style)"
      >
        <span v-if="style === 'material'" class="samples">
          <img v-for="address in addresses" :key="address" :src="address" alt="" width="19" height="19" />
        </span>
        <span v-else class="samples">
          <WindowIcon v-for="(_, at) in folders" :key="at" class="folder" name="folder" :size="18" />
          <WindowIcon v-for="at in 3" :key="`file-${at}`" name="file" :size="18" />
          <WindowIcon name="archive" :size="18" />
        </span>
        <template #note>
          <span class="note">{{ t(`themes.fileIcons.${style}Note`) }}</span>
        </template>
      </ChoiceCard>
    </fieldset>
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 12px;
}

.styles {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.samples {
  display: flex;
  gap: 9px;
  align-items: center;
  height: 34px;
  padding: 0 5px;
  overflow: hidden;
  color: var(--text-muted);
}

.folder {
  color: var(--you);
}

.note {
  padding: 0 5px 4px;
  color: var(--text-muted);
  font-weight: 400;
}

@media (max-width: 760px) {
  .styles {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
