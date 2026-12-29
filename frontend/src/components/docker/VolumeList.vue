<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDockerRead } from '../../composables/docker/useDockerRead'
import type { DockerService } from '../../services/docker/dockerService'
import DockerList from './DockerList.vue'
import DockerRow from './DockerRow.vue'

const props = defineProps<{ service: DockerService; sessionId: string; refreshes: number }>()

const { t } = useI18n()
const { value: volumes, failure } = useDockerRead(
  () => props.service.volumes(props.sessionId),
  [() => props.refreshes],
)
const summary = computed(() => {
  if (!volumes.value) return ''
  const count = volumes.value.length
  if (!count) return t('docker.volumes.empty')
  const unused = volumes.value.filter(({ usedBy }) => !usedBy.length).length
  return `${t('docker.volumes.count', { count }, count)} ${t('docker.unused', { count: unused }, unused)}`
})
</script>

<template>
  <DockerList :summary="summary" :failure="failure">
    <div v-if="volumes?.length" class="box">
      <DockerRow
        v-for="volume in volumes"
        :key="volume.name"
        :name="volume.name"
        :line="volume.folder"
        :fact="volume.usedBy.join(', ') || t('docker.notUsed')"
        :detail="volume.driver"
      />
    </div>
  </DockerList>
</template>

<style scoped src="./dockerList.css"></style>
