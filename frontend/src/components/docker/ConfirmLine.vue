<script setup lang="ts">
import { onMounted, useTemplateRef } from 'vue'

/** Asks before something stops or goes, under what it is about. */
defineProps<{ question: string; yes: string; no: string }>()
const emit = defineEmits<{ confirm: []; cancel: [] }>()

const keep = useTemplateRef<HTMLButtonElement>('keep')
// On the harmless one: an Enter too many stops nothing.
onMounted(() => keep.value?.focus())
</script>

<template>
  <div class="confirm" role="alertdialog" :aria-label="question" @keydown.esc.stop="emit('cancel')">
    <span>{{ question }}</span>
    <button type="button" class="danger small" name="confirm-docker" @click="emit('confirm')">
      {{ yes }}
    </button>
    <button ref="keep" type="button" class="small" name="cancel-docker" @click="emit('cancel')">
      {{ no }}
    </button>
  </div>
</template>

<style scoped>
.confirm {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  padding: 4px 10px 10px var(--confirm-start, 27px);
}

span {
  flex: 1 0 100%;
  overflow-wrap: anywhere;
}
</style>
