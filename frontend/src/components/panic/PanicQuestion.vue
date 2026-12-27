<script setup lang="ts">
defineProps<{ question: string; accept: string; refuse: string }>()
const emit = defineEmits<{ accept: []; refuse: [] }>()
</script>

<template>
  <fieldset class="question" :aria-label="question">
    <span>{{ question }}</span>
    <!-- mousedown.prevent: the focus stays in the terminal or the field it is in. -->
    <button type="button" name="panic-refuse" @mousedown.prevent @click="emit('refuse')">
      {{ refuse }}
    </button>
    <button type="button" name="panic-accept" @mousedown.prevent @click="emit('accept')">
      {{ accept }}
    </button>
  </fieldset>
</template>

<style scoped>
.question {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  justify-content: flex-end;
  margin: 0;
  padding: 0;
  border: 0;
}

button {
  padding: 2px 10px;
  border: 1px solid var(--border);
  border-radius: 4px;
  background: var(--surface-raised);
  cursor: pointer;
}
</style>
