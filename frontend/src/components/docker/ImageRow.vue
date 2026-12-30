<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { hasFullName, imageTitle, knownName } from '../../composables/docker/imageNames'
import { sizeText } from '../../composables/docker/sizeText'
import type { DockerImage } from '../../types/docker/docker'
import ConfirmLine from './ConfirmLine.vue'
import DockerButton from './DockerButton.vue'
import DockerRow from './DockerRow.vue'

/** One image. `hasOtherTags` means that it stays when this tag goes. */
const props = defineProps<{ image: DockerImage; hasOtherTags: boolean; removing: boolean }>()
const emit = defineEmits<{ remove: [] }>()

const { t } = useI18n()
const isAsking = ref(false)
const name = computed(() => imageTitle(props.image))
const usage = computed(() => {
  if (props.removing) return t('docker.working.remove')
  const { usedBy } = props.image
  return usedBy ? t('docker.usedBy', { count: usedBy }, usedBy) : t('docker.notUsed')
})
const buttonLabel = computed(() => {
  const { usedBy } = props.image
  if (usedBy) return t('docker.images.inUse', { count: usedBy }, usedBy)
  return t('docker.images.remove', { name: name.value })
})
const isOnlyTag = computed(() => props.hasOtherTags && hasFullName(props.image))
const question = computed(() => {
  if (isOnlyTag.value) return t('docker.images.ask.tag', { name: name.value })
  const kind = hasFullName(props.image) ? 'image' : 'unnamed'
  return t(`docker.images.ask.${kind}`, { name: name.value })
})
const confirmText = computed(() =>
  isOnlyTag.value ? t('docker.images.confirm.tag') : t('docker.images.confirm.image', 1),
)

function onConfirm(): void {
  isAsking.value = false
  emit('remove')
}
</script>

<template>
  <div :data-image="name">
    <DockerRow
      :name="knownName(image.repository) || t('docker.images.unnamed')"
      :line="knownName(image.tag) || t('docker.images.untagged')"
      :fact="sizeText(image.size)"
      :detail="usage"
    >
      <DockerButton
        v-if="!removing"
        class="remove"
        name="remove-image"
        icon="trash"
        :label="buttonLabel"
        :disabled="image.usedBy > 0"
        @click="isAsking = !isAsking"
      />
    </DockerRow>
    <ConfirmLine
      v-if="isAsking && !removing && !image.usedBy"
      class="ask"
      :question="question"
      :yes="confirmText"
      :no="t('docker.images.keep', 1)"
      @confirm="onConfirm"
      @cancel="isAsking = false"
    />
  </div>
</template>

<style scoped>
.remove {
  margin-right: -6px;
}

.remove:disabled {
  opacity: 0.38;
}

.ask {
  --confirm-start: 12px;
}
</style>
