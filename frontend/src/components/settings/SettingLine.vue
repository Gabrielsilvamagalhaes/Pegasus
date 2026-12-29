<script setup lang="ts">
/** A setting whose name is on the left and whose control is on the right. */
defineSlots<{ name(): unknown; default(): unknown }>()
</script>

<template>
  <div class="line">
    <div class="name"><slot name="name" /></div>
    <slot />
  </div>
</template>

<style scoped>
.line {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 16px;
  align-items: center;
}

.name {
  flex: 1 1 160px;
}
</style>
