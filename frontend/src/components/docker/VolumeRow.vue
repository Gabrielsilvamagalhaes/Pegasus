<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useVolumeText } from '../../composables/docker/useVolumeText'
import type { DockerVolume } from '../../types/docker/docker'
import ConfirmLine from './ConfirmLine.vue'
import DockerButton from './DockerButton.vue'
import DockerRow from './DockerRow.vue'

/** One volume, and deleting it after a question when no container has it. */
const props = defineProps<{ volume: DockerVolume; deleting: boolean }>()
const emit = defineEmits<{ delete: [] }>()

const { t } = useI18n()
const text = useVolumeText()
const isAsking = ref(false)
const name = computed(() => text.title(props.volume))
const size = computed(() => text.size([props.volume]))
const users = computed(() => props.volume.usedBy.join(', '))
const detail = computed(() => {
  if (props.deleting) return t('docker.volumes.deleting')
  return users.value || t('docker.notUsed')
})
const buttonLabel = computed(() => {
  if (!users.value) return t('docker.volumes.delete', { name: name.value })
  return t('docker.volumes.inUse', { names: users.value }, props.volume.usedBy.length)
})
const question = computed(() => {
  const isBlank = props.volume.size === 0
  const kind = isBlank ? 'blank' : size.value ? 'sized' : 'unsized'
  return t(`docker.volumes.ask.${kind}`, { name: name.value, size: size.value })
})

function onConfirm(): void {
  isAsking.value = false
  emit('delete')
}
</script>

<template>
  <div :data-volume="volume.name">
    <DockerRow
      :name="name"
      :line="text.origin(volume)"
      :hint="volume.folder"
      :fact="size"
      :detail="detail"
      prose
    >
      <DockerButton
        v-if="!deleting"
        class="delete"
        name="delete-volume"
        icon="trash"
        :label="buttonLabel"
        :disabled="volume.usedBy.length > 0"
        @click="isAsking = !isAsking"
      />
    </DockerRow>
    <ConfirmLine
      v-if="isAsking && !deleting && !volume.usedBy.length"
      class="ask"
      :question="question"
      :yes="t('docker.volumes.confirm')"
      :no="t('docker.volumes.keep')"
      @confirm="onConfirm"
      @cancel="isAsking = false"
    />
  </div>
</template>

<style scoped>
.delete {
  margin-right: -6px;
}

.delete:disabled {
  opacity: 0.38;
}

.ask {
  --confirm-start: 12px;
}
</style>
