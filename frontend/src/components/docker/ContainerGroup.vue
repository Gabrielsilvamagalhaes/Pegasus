<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ContainerGroup } from '../../composables/docker/containerGroups'
import type { Container, ContainerAction } from '../../types/docker/docker'
import WindowIcon from '../icons/WindowIcon.vue'
import ConfirmLine from './ConfirmLine.vue'
import DockerButton from './DockerButton.vue'

/** The containers of one project, which start and stop together, and what they use in one line. */
const props = defineProps<{ group: ContainerGroup; open: boolean; usage?: string }>()
const emit = defineEmits<{ toggle: []; change: [ContainerAction, readonly Container[]] }>()
defineSlots<{ default(): unknown }>()

const { t } = useI18n()
const isAsking = ref(false)
const name = computed(() => props.group.project || t('docker.containers.alone'))
const counts = computed(() => {
  const { up, down } = props.group
  return { up: up.length, all: up.length + down.length }
})

function onStopConfirm(): void {
  isAsking.value = false
  emit('change', 'stop', props.group.up)
}
</script>

<template>
  <section class="group" :aria-label="name">
    <div class="head">
      <button
        type="button"
        class="quiet fold"
        name="toggle-project"
        :aria-expanded="open"
        @click="emit('toggle')"
      >
        <WindowIcon :name="open ? 'chevronDown' : 'chevronRight'" />
        <span class="words">
          <span class="title">
            <strong>{{ name }}</strong>
            <small>{{ t('docker.containers.running', counts) }}</small>
          </span>
          <span v-if="usage && group.project" class="usage">{{ usage }}</span>
          <span v-if="group.folder" class="folder">{{ group.folder }}</span>
        </span>
      </button>
      <template v-if="group.project && group.up.length">
        <DockerButton
          name="restart-project"
          icon="refresh"
          :label="t('docker.group.restart', { name })"
          @click="emit('change', 'restart', group.up)"
        />
        <DockerButton
          name="stop-project"
          icon="stopBox"
          :label="t('docker.group.stop', { name })"
          @click="isAsking = !isAsking"
        />
      </template>
      <DockerButton
        v-else-if="group.project"
        name="start-project"
        icon="play"
        :label="t('docker.group.start', { name })"
        @click="emit('change', 'start', group.down)"
      />
    </div>
    <ConfirmLine
      v-if="isAsking && group.up.length"
      :question="t('docker.group.askStop', { count: group.up.length, name }, group.up.length)"
      :yes="t('docker.group.confirmStop')"
      :no="t('docker.keepRunning')"
      @confirm="onStopConfirm"
      @cancel="isAsking = false"
    />
    <div v-show="open"><slot /></div>
  </section>
</template>

<style scoped>
.group {
  border: 1px solid var(--border);
  border-radius: 10px;
  background: color-mix(in srgb, var(--surface-raised) 40%, var(--surface));
}

.head {
  display: flex;
  align-items: center;
  min-height: 46px;
  padding: 0 6px;
}

.fold {
  flex: 1;
  gap: 6px;
  justify-content: start;
  min-width: 0;
  padding: 5px 6px 5px 0;
  font-weight: 400;
  text-align: left;
}

.words {
  display: grid;
  min-width: 0;
}

.title {
  display: flex;
  gap: 8px;
  align-items: baseline;
  min-width: 0;
}

strong,
.usage,
.folder {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

small {
  flex: none;
  color: var(--text-muted);
  font-size: 12px;
}

.usage {
  color: var(--text-muted);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

.folder {
  color: var(--text-muted);
  font: 400 12px / 1.4 var(--font-terminal);
}
</style>
