<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSuggestedCommands } from '../../composables/commandhistory/useSuggestedCommands'
import { useFailureText } from '../../composables/useFailureText'
import type { CommandHistoryService } from '../../services/commandhistory/commandHistoryService'
import { useShortcutStore } from '../../stores/shortcuts/useShortcutStore'
import type { Host } from '../../types/hosts/host'
import AddCommandForm from './AddCommandForm.vue'
import RanCommands from './RanCommands.vue'
import SuggestedCommandList from './SuggestedCommandList.vue'

const props = defineProps<{ host: Host; service: CommandHistoryService }>()

const { t } = useI18n()
const textOf = useFailureText()
const { commands, failure, add, replace, remove, forget } = useSuggestedCommands(
  props.service,
  props.host.id,
)
const shortcuts = useShortcutStore()
const hint = computed(() => {
  const [keys, other] = shortcuts.bindings.takeSuggestion
  const how = keys && t('commandhistory.keys', { keys, other }, other ? 2 : 1)
  return [t('commandhistory.hint'), how].filter(Boolean).join(' ')
})
/** The command that is being changed, in either list. */
const edited = ref<string | null>(null)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))

function onEdit(command: string | null): void {
  edited.value = command
  failure.value = null
}

async function onSave(old: string, command: string): Promise<void> {
  if (await replace(old, command)) edited.value = null
}
</script>

<template>
  <section>
    <h2>{{ t('commandhistory.title') }}</h2>
    <p>{{ hint }}</p>
    <AddCommandForm :add="add" @typed="failure = null" />
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <h3>
      {{ t('commandhistory.added') }}
      <span>{{ t('commandhistory.addedCount', { count: commands.added.length }) }}</span>
    </h3>
    <SuggestedCommandList
      name="added"
      :commands="commands.added"
      :edited="edited"
      @edit="onEdit"
      @save="onSave"
      @remove="remove"
    />
    <RanCommands
      :commands="commands.ran"
      :edited="edited"
      @edit="onEdit"
      @save="onSave"
      @remove="remove"
      @add="add"
      @forget="forget"
    />
    <p>{{ t('commandhistory.privacy') }}</p>
  </section>
</template>

<style scoped>
section {
  display: grid;
  gap: 10px;
  min-width: 0;
}

p:not(.failure),
h3 span {
  color: var(--text-muted);
}

h3 {
  margin: 0;
  font: 600 13px / 1.4 var(--font-ui);
}

h3 span {
  margin-left: 4px;
  font-weight: 400;
}
</style>
