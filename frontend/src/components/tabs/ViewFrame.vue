<script setup lang="ts">
/**
 * The heading of a view and, under it, what scrolls. The `actions` stand in the
 * heading, and `more` under the detail.
 */
defineProps<{ title: string; detail: string }>()
</script>

<template>
  <section class="view" :aria-label="title">
    <header>
      <div class="titles">
        <h1>{{ title }}</h1>
        <p>{{ detail }}</p>
        <slot name="more" />
      </div>
      <slot name="actions" />
    </header>
    <div class="content"><slot /></div>
  </section>
</template>

<style scoped>
.view {
  display: flex;
  flex-direction: column;
  height: 100%;
}

/* What opens from the actions is over the content. */
header {
  position: relative;
  z-index: 1;
  display: flex;
  flex: none;
  flex-wrap: wrap;
  gap: 8px 16px;
  align-items: center;
  padding: 14px 20px 12px;
  border-bottom: 1px solid var(--surface-selected);
}

.titles {
  flex: 1 1 220px;
  min-width: 0;
}

h1 {
  font-size: 17px;
}

p {
  color: var(--text-muted);
}

.content {
  flex: 1;
  min-height: 0;
  padding: 16px 20px 20px;
  overflow-y: auto;
}

/* The width of narrowWindow in useSidebarStore.ts. */
@media (max-width: 760px) {
  header {
    padding: 12px 14px 10px;
  }

  .content {
    padding: 12px 14px 16px;
  }
}
</style>
