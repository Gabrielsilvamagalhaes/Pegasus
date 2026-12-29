<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { sizeText } from '../../composables/docker/sizeText'
import { useDockerRead } from '../../composables/docker/useDockerRead'
import type { DockerService } from '../../services/docker/dockerService'
import type { DockerImage } from '../../types/docker/docker'
import DockerList from './DockerList.vue'
import DockerRow from './DockerRow.vue'

const props = defineProps<{ service: DockerService; sessionId: string; refreshes: number }>()

const { t } = useI18n()
const { value: found, failure } = useDockerRead(
  () => props.service.images(props.sessionId),
  [() => props.refreshes],
)
const images = computed(() => found.value?.images ?? [])
const summary = computed(() => {
  if (!found.value) return ''
  const count = images.value.length
  if (!count) return t('docker.images.empty')
  const size = sizeText(found.value.size)
  const total = t(size ? 'docker.images.countAndSize' : 'docker.images.count', { count, size }, count)
  const unused = images.value.filter(({ usedBy }) => !usedBy).length
  return `${total} ${t('docker.unused', { count: unused }, unused)}`
})
const known = (text: string) => (text === '<none>' ? '' : text)
const usage = ({ usedBy }: DockerImage) =>
  usedBy ? t('docker.usedBy', { count: usedBy }, usedBy) : t('docker.notUsed')
</script>

<template>
  <DockerList :summary="summary" :failure="failure">
    <div v-if="images.length" class="box">
      <DockerRow
        v-for="image in images"
        :key="`${image.id} ${image.repository}:${image.tag}`"
        :name="known(image.repository) || t('docker.images.unnamed')"
        :line="known(image.tag) || t('docker.images.untagged')"
        :fact="sizeText(image.size)"
        :detail="usage(image)"
      />
    </div>
  </DockerList>
</template>

<style scoped src="./dockerList.css"></style>
