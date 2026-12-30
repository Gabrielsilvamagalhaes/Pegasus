<script setup lang="ts">
import type { ChatSkill } from '../../types/chat/chatSkill'

/** One skill in the menu. The current one shows its whole description. */
defineProps<{ skill: ChatSkill; current: boolean }>()
</script>

<template>
  <div class="skill" role="option" tabindex="-1" :aria-selected="current">
    <span class="top">
      <span class="name">/{{ skill.name }}</span>
      <span class="hint">{{ skill.argumentHint }}</span>
    </span>
    <span class="about">{{ skill.description }}</span>
  </div>
</template>

<style scoped>
.skill {
  display: grid;
  gap: 1px;
  padding: 6px 8px;
  border-radius: 7px;
  cursor: pointer;
}

.skill:hover {
  background: color-mix(in srgb, var(--surface-selected) 50%, transparent);
}

.skill[aria-selected="true"] {
  background: var(--surface-selected);
}

.top {
  display: flex;
  gap: 8px;
  min-width: 0;
  font: 400 12px / 1.5 var(--font-terminal);
  white-space: nowrap;
}

.name,
.hint,
.about {
  overflow: hidden;
  text-overflow: ellipsis;
}

.name {
  flex: none;
  max-width: 100%;
  font-weight: 600;
}

.hint,
.about {
  color: var(--text-muted);
}

.about {
  font-size: 12px;
  white-space: nowrap;
}

/* Some descriptions are as long as a page. */
[aria-selected="true"] .about {
  display: -webkit-box;
  color: var(--text);
  white-space: normal;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 4;
}
</style>
