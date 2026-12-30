<script setup lang="ts">
import { computed, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SkillMenuState } from '../../composables/chat/useSkillMenu'
import type { ChatSkill } from '../../types/chat/chatSkill'
import GlassPlate from '../glass/GlassPlate.vue'
import ChatSkillOption from './ChatSkillOption.vue'

/** The skills over the composer. The field keeps the focus and moves among them. */
const props = defineProps<{
  /** Of the list, for the field that controls it. */
  id: string
  state: SkillMenuState
  found: readonly ChatSkill[]
  current: ChatSkill | null
  /** Whether each group has its heading: not among the results of a search. */
  isGrouped: boolean
  draft: string
}>()
const emit = defineEmits<{ pick: [skill: ChatSkill]; retry: [] }>()

const { t } = useI18n()
const list = useTemplateRef<HTMLElement>('list')

const headingOf = ({ plugin }: ChatSkill) =>
  plugin ? t('chat.skills.plugin', { plugin }) : t('chat.skills.own')
const rows = computed(() =>
  props.found.map((skill, at) => {
    const before = props.found[at - 1]
    const isFirst = !before || before.plugin !== skill.plugin
    return { skill, heading: props.isGrouped && isFirst ? headingOf(skill) : '' }
  }),
)

watch(
  () => props.current,
  () => list.value?.querySelector('[aria-selected=true]')?.scrollIntoView?.({ block: 'nearest' }),
  { flush: 'post' },
)
</script>

<template>
  <!-- A press would take the focus from the field, which closes the menu. -->
  <!-- biome-ignore lint/a11y/noStaticElementInteractions: it only keeps the focus where it is -->
  <div class="skills" data-glass="over" @mousedown.prevent>
    <GlassPlate />
    <div
      v-show="found.length"
      :id="id"
      ref="list"
      class="list"
      role="listbox"
      :aria-label="t('chat.skills.title')"
    >
      <template v-for="{ skill, heading } in rows" :key="skill.name">
        <div v-if="heading" class="heading" role="presentation">{{ heading }}</div>
        <ChatSkillOption
          :id="`${id}-${skill.name}`"
          :skill="skill"
          :current="skill === current"
          @click="emit('pick', skill)"
        />
      </template>
    </div>
    <p v-if="state === 'choosing'" class="keys">
      <span><kbd>{{ t('picker.move') }}</kbd> {{ t('picker.toMove') }}</span>
      <span><kbd>{{ t('picker.enter') }}</kbd> {{ t('chat.skills.use') }}</span>
      <span><kbd>{{ t('chat.skills.escape') }}</kbd> {{ t('chat.skills.close') }}</span>
    </p>
    <div v-else class="note">
      <p role="status" :class="{ failure: state === 'unread' }">
        {{ t(`chat.skills.${state}`, { draft }) }}
      </p>
      <button v-if="state === 'unread'" type="button" name="read-skills" @click="emit('retry')">
        {{ t('chat.skills.retry') }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.skills {
  position: absolute;
  z-index: 2;
  right: 0;
  bottom: calc(100% + 6px);
  left: 0;
  padding: 6px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface-raised);
  box-shadow: 0 8px 24px rgb(18 22 31 / 60%);
}

/* It scrolls and not the menu, which would cut off its glass. */
.list {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 2px;
  max-height: min(330px, 46vh);
  overflow-y: auto;
}

.heading {
  padding: 6px 8px 3px;
  color: var(--text-muted);
  font-size: 12px;
  font-weight: 600;
}

.note {
  display: grid;
  gap: 8px;
  justify-items: start;
  padding: 8px;
}

.note p:not(.failure) {
  color: var(--text-muted);
}

.keys {
  display: flex;
  flex-wrap: wrap;
  gap: 2px 12px;
  margin: 6px -6px -6px;
  padding: 6px 14px;
  border-top: 1px solid var(--border);
  color: var(--text-muted);
  font-size: 12px;
}

kbd {
  color: var(--text);
  font: 400 12px / 1.4 var(--font-terminal);
}

@media (max-height: 460px) {
  .keys {
    display: none;
  }
}
</style>
