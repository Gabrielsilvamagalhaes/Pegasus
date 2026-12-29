<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import SuggestedCommandList from './SuggestedCommandList.vue'

/** How many of the latest show before the user asks for all. */
const shownAtFirst = 4

const props = defineProps<{ commands: readonly string[]; edited: string | null }>()
const emit = defineEmits<{
  edit: [command: string | null]
  save: [old: string, command: string]
  remove: [command: string]
  add: [command: string]
  forget: []
}>()

const { t } = useI18n()
const showsAll = ref(false)
const shown = computed(() =>
  showsAll.value ? props.commands : props.commands.slice(0, shownAtFirst),
)
</script>

<template>
  <div class="heading">
    <h3>
      {{ t('commandhistory.ran') }}
      <span class="count">{{ commands.length }}</span>
    </h3>
    <button
      v-if="commands.length > shownAtFirst"
      type="button"
      name="show-all-commands"
      class="quiet small"
      :aria-expanded="showsAll"
      @click="showsAll = !showsAll"
    >
      {{ showsAll ? t('commandhistory.showFewer') : t('commandhistory.showAll') }}
    </button>
  </div>
  <SuggestedCommandList
    name="ran"
    :commands="shown"
    :edited="edited"
    can-add
    @edit="(command) => emit('edit', command)"
    @save="(old, command) => emit('save', old, command)"
    @remove="(command) => emit('remove', command)"
    @add="(command) => emit('add', command)"
  />
  <div v-if="commands.length" class="forget">
    <button type="button" name="forget-commands" @click="emit('forget')">
      {{ t('commandhistory.forget') }}
    </button>
    <span>{{ t('commandhistory.addedStay') }}</span>
  </div>
</template>

<style scoped>
.heading,
.forget {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  align-items: center;
}

.heading {
  justify-content: space-between;
  min-height: 28px;
}

h3 {
  margin: 0;
  font: 600 13px / 1.4 var(--font-ui);
}

.count {
  margin-left: 4px;
  font-weight: 400;
}

.count,
.forget span {
  color: var(--text-muted);
}
</style>
