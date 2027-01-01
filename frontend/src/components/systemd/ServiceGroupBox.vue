<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ServiceGroup } from '../../composables/systemd/serviceGroups'
import WindowIcon from '../icons/WindowIcon.vue'

/** Services that come from the same place, which fold together. */
const props = defineProps<{ group: ServiceGroup; open: boolean }>()
const emit = defineEmits<{ toggle: [] }>()
defineSlots<{ default(): unknown }>()

const { t } = useI18n()
const name = computed(() => t(`systemd.groups.${props.group.id}`))
const count = computed(() => {
  const { id, running, all } = props.group
  return id === 'failed' ? String(all) : t('systemd.groups.running', { running, all })
})
</script>

<template>
  <section class="group" :aria-label="name">
    <div class="head">
      <button
        type="button"
        class="quiet fold"
        :name="`toggle-${group.id}`"
        :aria-expanded="open"
        @click="emit('toggle')"
      >
        <WindowIcon :name="open ? 'chevronDown' : 'chevronRight'" />
        <span class="title">
          <strong>{{ name }}</strong>
          <small>{{ count }}</small>
        </span>
      </button>
    </div>
    <div v-show="open"><slot /></div>
  </section>
</template>

<style scoped src="../docker/containerGroup.css"></style>
<style scoped>
.head {
  min-height: 40px;
}
</style>
