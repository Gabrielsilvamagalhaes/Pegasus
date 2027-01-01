<script setup lang="ts">
/** One thing of a list: a name, a line under it, two facts, and a button at the end. */
defineProps<{
  name: string
  line: string
  fact: string
  /** Under the fact. */
  detail?: string
  /** A word after the name. */
  tag?: string
  /** What the line shows under the pointer, when not itself. */
  hint?: string
  /** The line is words, and not something of the server. */
  prose?: boolean
  /** The fact is something that went wrong. */
  bad?: boolean
}>()
defineSlots<{ default?(): unknown }>()
</script>

<template>
  <div class="row">
    <div class="words">
      <span class="title">
        <strong :title="name">{{ name }}</strong>
        <span v-if="tag" class="tag">{{ tag }}</span>
      </span>
      <span class="line" :class="{ prose }" :title="hint || line">{{ line }}</span>
    </div>
    <div class="facts">
      <span class="fact" :class="{ bad }">{{ fact }}</span>
      <span v-if="detail" class="detail">{{ detail }}</span>
    </div>
    <slot />
  </div>
</template>

<style scoped>
.row {
  display: flex;
  gap: 10px;
  align-items: center;
  min-height: 46px;
  padding: 5px 12px;
}

.words,
.facts {
  display: grid;
}

.words {
  flex: 1;
  min-width: 0;
}

.title {
  display: flex;
  gap: 8px;
  align-items: center;
  min-width: 0;
}

strong,
.line {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.line {
  color: var(--text-muted);
  font: 400 12px / 1.4 var(--font-terminal);
}

.prose {
  font-family: var(--font-ui);
}

.facts {
  flex: 0 1 auto;
  max-width: 50%;
  text-align: right;
  overflow-wrap: anywhere;
}

.fact {
  font: 400 12px / 1.5 var(--font-terminal);
}

.bad {
  color: var(--danger);
}

.detail {
  color: var(--text-muted);
  font-size: 12px;
}

.tag {
  flex: none;
  padding: 0 6px;
  border: 1px solid currentcolor;
  border-radius: 5px;
  color: var(--text-muted);
  font: 600 11px / 1.5 var(--font-ui);
}
</style>
