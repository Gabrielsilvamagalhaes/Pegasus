<script setup lang="ts">
import { computed } from 'vue'
import { sqlPieces } from '../../services/database/sqlPieces'

/** SQL in the colors of the editor, for a text that has to stay as it is. */
const props = defineProps<{ text: string }>()

const pieces = computed(() => sqlPieces(props.text))
</script>

<template>
  <!-- biome-ignore format: a line end between the pieces would be part of the query -->
  <span v-for="(piece, index) in pieces" :key="index" :class="piece.kind">{{ piece.text }}</span>
</template>

<style scoped>
.keyword {
  color: var(--you);
}

.string {
  color: var(--code-string);
}

.number {
  color: var(--code-value);
}

.comment {
  color: var(--text-muted);
}
</style>
