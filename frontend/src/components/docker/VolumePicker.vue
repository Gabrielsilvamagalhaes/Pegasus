<script setup lang="ts">
import { computed, onMounted, reactive, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useVolumeText } from '../../composables/docker/useVolumeText'
import { isNamedVolume } from '../../composables/docker/volumeNames'
import type { DockerVolume } from '../../types/docker/docker'

/**
 * Asks which of the unused volumes go. Those with a name are not ticked: a project that is down
 * leaves its volumes without a container, with its data in them.
 */
const props = defineProps<{ volumes: readonly DockerVolume[] }>()
const emit = defineEmits<{ confirm: [volumes: readonly DockerVolume[]]; cancel: [] }>()

const { t } = useI18n()
const text = useVolumeText()
/** What the user ticked or unticked, by name. */
const choices = reactive(new Map<string, boolean>())
const isPicked = ({ name }: DockerVolume) => choices.get(name) ?? !isNamedVolume(name)
const picked = computed(() => props.volumes.filter(isPicked))
const confirmText = computed(() => {
  const count = picked.value.length
  if (!count) return t('docker.volumes.pick.none')
  const size = text.size(picked.value)
  const key = size ? 'docker.volumes.pick.confirmSize' : 'docker.volumes.pick.confirm'
  return t(key, { count, size }, count)
})
const keep = useTemplateRef<HTMLButtonElement>('keep')
// On the harmless one: an Enter too many deletes nothing.
onMounted(() => keep.value?.focus())
</script>

<template>
  <div
    class="box"
    role="alertdialog"
    :aria-label="t('docker.volumes.pick.title')"
    @keydown.esc.stop="emit('cancel')"
  >
    <div class="about">
      <strong>{{ t('docker.volumes.pick.title') }}</strong>
      <span>{{ t('docker.volumes.pick.text') }}</span>
    </div>
    <label v-for="volume in volumes" :key="volume.name">
      <input
        type="checkbox"
        name="pick-volume"
        :checked="isPicked(volume)"
        @change="choices.set(volume.name, !isPicked(volume))"
      />
      <span class="words">
        <strong :title="volume.name">{{ text.title(volume) }}</strong>
        <span>{{ text.origin(volume) }}</span>
      </span>
      <span class="size">{{ text.size([volume]) }}</span>
    </label>
    <div class="buttons">
      <button
        type="button"
        class="danger small"
        name="confirm-volumes"
        :disabled="!picked.length"
        @click="emit('confirm', picked)"
      >
        {{ confirmText }}
      </button>
      <button ref="keep" type="button" class="small" name="cancel-volumes" @click="emit('cancel')">
        {{ t('docker.volumes.keepAll') }}
      </button>
    </div>
  </div>
</template>

<style scoped src="./dockerList.css"></style>
<style scoped>
.about,
.words {
  display: grid;
  min-width: 0;
}

.about {
  gap: 3px;
  padding: 10px 12px;
}

.about span,
.words span {
  color: var(--text-muted);
}

label {
  display: flex;
  gap: 10px;
  align-items: center;
  min-height: 40px;
  padding: 3px 12px;
}

label:hover {
  background: var(--surface-selected);
}

.words {
  flex: 1;
}

.words > * {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.words span {
  font-size: 12px;
}

.size {
  flex: none;
  font: 400 12px / 1.5 var(--font-terminal);
}

.buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding: 10px 12px 12px;
}
</style>
