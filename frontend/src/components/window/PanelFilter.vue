<script setup lang="ts" generic="State extends string">
import WindowIcon from '../icons/WindowIcon.vue'

/** One state to choose. Null is all of them. */
export interface PanelFilterChoice<State extends string> {
  state: State | null
  text: string
  count: number
}

/** Finds rows of a panel by a text and by one state. The slot is the mark of a state. */
defineProps<{
  name: string
  label: string
  statesLabel: string
  choices: readonly PanelFilterChoice<State>[]
}>()
const text = defineModel<string>('text', { required: true })
const chosen = defineModel<State | null>('state', { required: true })
defineSlots<{ default(props: { state: State }): unknown }>()
</script>

<template>
  <div class="filter">
    <WindowIcon name="search" :size="14" />
    <input
      v-model="text"
      :name="name"
      :aria-label="label"
      :placeholder="label"
      spellcheck="false"
    />
  </div>
  <fieldset :aria-label="statesLabel">
    <button
      v-for="{ state, text: words, count } in choices"
      :key="state ?? 'all'"
      type="button"
      :name="`show-${state ?? 'all'}`"
      :aria-pressed="chosen === state"
      @click="chosen = state"
    >
      <slot v-if="state" :state="state" />
      {{ words }}
      <span>{{ count }}</span>
    </button>
  </fieldset>
</template>

<style scoped>
.filter {
  position: relative;
  display: flex;
  align-items: center;
  color: var(--text-muted);
}

svg {
  position: absolute;
  left: 10px;
}

input {
  min-height: 32px;
  padding-left: 32px;
}

fieldset {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

button {
  display: inline-flex;
  flex: none;
  gap: 6px;
  align-items: center;
  min-height: 28px;
  padding: 0 10px;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: transparent;
  color: var(--text-muted);
  font-size: 12px;
}

button[aria-pressed="true"] {
  border-color: var(--you);
  background: var(--surface-selected);
  color: var(--text);
}

button > span:last-child {
  font-weight: 400;
}

/* A short window gives its rows to what the panel lists. */
@media (max-height: 460px) {
  .filter {
    display: none;
  }
}
</style>
