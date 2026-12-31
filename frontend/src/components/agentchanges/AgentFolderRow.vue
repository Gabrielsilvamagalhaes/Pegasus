<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { type ChangedFolder, folderTurnsOf } from '../../composables/agentchanges/changeEntries'
import { fileNameOf, folderOf } from '../../composables/agentchanges/changeWords'
import { useMomentText } from '../../composables/agentchanges/useMomentText'
import type { AgentChange } from '../../types/agentchanges/agentChange'

/** One copied folder in the list. */
const props = defineProps<{ head: AgentChange; folder: ChangedFolder; selected: boolean }>()
const emit = defineEmits<{ select: [] }>()

const { t } = useI18n()
const momentOf = useMomentText()
/** Also when a file is left that cannot be undone. */
const isUndone = computed(() => {
  const { directions, undoneReplaced, undoneCreated } = folderTurnsOf(props.folder.files)
  return undoneReplaced + undoneCreated > 0 && !directions.includes('undo')
})
const place = computed(() => ({ host: props.head.hostName, moment: momentOf(props.head.at) }))
</script>

<template>
  <li>
    <button
      type="button"
      class="quiet row"
      :data-batch="folder.batch"
      :aria-current="selected"
      @click="emit('select')"
    >
      <span class="name" :class="{ undone: isUndone }">{{ fileNameOf(folder.path) }}</span>
      <span class="folder">{{ folderOf(folder.path) }}</span>
      <span class="line">
        <span>{{ t('agentchanges.place', place) }}</span>
        <span class="state">
          {{
            isUndone
              ? t('agentchanges.state.undone')
              : t('agentchanges.folder.count', folder.files.length)
          }}
        </span>
      </span>
    </button>
  </li>
</template>

<style scoped src="./changeRow.css"></style>
