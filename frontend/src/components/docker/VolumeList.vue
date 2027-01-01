<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDockerRead } from '../../composables/docker/useDockerRead'
import { useDockerRemoval } from '../../composables/docker/useDockerRemoval'
import { useVolumeText } from '../../composables/docker/useVolumeText'
import type { DockerService } from '../../services/docker/dockerService'
import type { DockerVolume } from '../../types/docker/docker'
import DockerFailure from './DockerFailure.vue'
import DockerList from './DockerList.vue'
import VolumePicker from './VolumePicker.vue'
import VolumeRow from './VolumeRow.vue'

/** The volumes of a server, and deleting those that no container has. */
const props = defineProps<{ service: DockerService; sessionId: string; refreshes: number }>()

const { t } = useI18n()
const text = useVolumeText()
const {
  value: volumes,
  failure,
  read,
} = useDockerRead(() => props.service.volumes(props.sessionId), [() => props.refreshes])
const { removing, failed, remove } = useDockerRemoval<DockerVolume>({
  keyOf: ({ name }) => name,
  run: (chosen) =>
    props.service.removeVolumes(
      props.sessionId,
      chosen.map(({ name }) => name),
    ),
  refresh: read,
})
const isPicking = ref(false)
const unused = computed(() => (volumes.value ?? []).filter(({ usedBy }) => !usedBy.length))
const removable = computed(() => unused.value.filter(({ name }) => !removing.has(name)))
const isPickerOpen = computed(() => isPicking.value && removable.value.length > 0)
const summary = computed(() => {
  if (!volumes.value) return ''
  const count = volumes.value.length
  if (!count) return t('docker.volumes.empty')
  const size = text.size(volumes.value)
  const total = t(
    size ? 'docker.volumes.countAndSize' : 'docker.volumes.count',
    { count, size },
    count,
  )
  const left = { count: unused.value.length, size: text.size(unused.value) }
  const unusedKey = left.size ? 'docker.volumes.unusedAndSize' : 'docker.volumes.unused'
  return `${total} ${t(unusedKey, left, left.count)}`
})
const failedTitle = computed(() => {
  const [first, ...others] = failed.value?.items ?? []
  if (!first || others.length) return t('docker.volumes.failedSome')
  return t('docker.volumes.failed', { name: text.title(first) })
})

function onPicked(chosen: readonly DockerVolume[]): void {
  isPicking.value = false
  remove(chosen)
}
</script>

<template>
  <DockerList :summary="summary" :failure="failure">
    <template #action>
      <button
        v-if="removable.length && !isPickerOpen"
        type="button"
        class="small"
        name="delete-unused-volumes"
        @click="isPicking = true"
      >
        {{ t('docker.volumes.deleteUnused') }}
      </button>
    </template>
    <DockerFailure
      v-if="failed"
      :title="failedTitle"
      :failure="failed.failure"
      @dismiss="failed = null"
    />
    <VolumePicker
      v-if="isPickerOpen"
      :volumes="removable"
      @confirm="onPicked"
      @cancel="isPicking = false"
    />
    <div v-else-if="volumes?.length" class="box">
      <VolumeRow
        v-for="volume in volumes"
        :key="volume.name"
        :volume="volume"
        :deleting="removing.has(volume.name)"
        @delete="remove([volume])"
      />
    </div>
  </DockerList>
</template>

<style scoped src="./dockerList.css"></style>
