<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { imageKey, imageTitle } from '../../composables/docker/imageNames'
import { sizeText } from '../../composables/docker/sizeText'
import { useDockerRead } from '../../composables/docker/useDockerRead'
import { useDockerRemoval } from '../../composables/docker/useDockerRemoval'
import type { DockerService } from '../../services/docker/dockerService'
import type { DockerImage } from '../../types/docker/docker'
import DockerFailure from './DockerFailure.vue'
import DockerList from './DockerList.vue'
import ImageRow from './ImageRow.vue'
import UnusedImagesQuestion from './UnusedImagesQuestion.vue'

/** The images of a server, and removing those that no container uses. */
const props = defineProps<{ service: DockerService; sessionId: string; refreshes: number }>()

const { t } = useI18n()
const {
  value: found,
  failure,
  read,
} = useDockerRead(() => props.service.images(props.sessionId), [() => props.refreshes])
const { removing, failed, remove } = useDockerRemoval<DockerImage>({
  keyOf: imageKey,
  run: (chosen) => props.service.removeImages(props.sessionId, chosen),
  refresh: read,
})
const isAsking = ref(false)
const images = computed(() => found.value?.images ?? [])
const unused = computed(() => images.value.filter(({ usedBy }) => !usedBy))
const removable = computed(() => unused.value.filter((image) => !removing.has(imageKey(image))))
const summary = computed(() => {
  if (!found.value) return ''
  const count = images.value.length
  if (!count) return t('docker.images.empty')
  const size = sizeText(found.value.size)
  const total = t(size ? 'docker.images.countAndSize' : 'docker.images.count', { count, size }, count)
  const left = unused.value.length
  return `${total} ${t('docker.unused', { count: left }, left)}`
})
const failedTitle = computed(() => {
  const [first, ...others] = failed.value?.items ?? []
  if (!first || others.length) return t('docker.images.failedSome')
  return t('docker.failed.remove', { name: imageTitle(first) })
})
const hasOtherTags = ({ id }: DockerImage) =>
  images.value.filter((image) => image.id === id).length > 1

function onUnusedConfirm(): void {
  isAsking.value = false
  remove(removable.value)
}
</script>

<template>
  <DockerList :summary="summary" :failure="failure">
    <template #action>
      <button
        v-if="removable.length"
        type="button"
        class="small"
        name="remove-unused-images"
        :aria-expanded="isAsking"
        @click="isAsking = !isAsking"
      >
        {{ t('docker.images.removeUnused') }}
      </button>
    </template>
    <UnusedImagesQuestion
      v-if="isAsking && removable.length"
      :count="removable.length"
      @confirm="onUnusedConfirm"
      @cancel="isAsking = false"
    />
    <DockerFailure
      v-if="failed"
      :title="failedTitle"
      :failure="failed.failure"
      @dismiss="failed = null"
    />
    <div v-if="images.length" class="box">
      <ImageRow
        v-for="image in images"
        :key="imageKey(image)"
        :image="image"
        :has-other-tags="hasOtherTags(image)"
        :removing="removing.has(imageKey(image))"
        @remove="remove([image])"
      />
    </div>
  </DockerList>
</template>

<style scoped src="./dockerList.css"></style>
