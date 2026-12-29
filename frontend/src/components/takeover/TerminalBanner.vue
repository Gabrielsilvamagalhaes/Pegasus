<script setup lang="ts">
/** The line over a terminal that says who uses it. `holder` gives it the color. */
withDefaults(defineProps<{ holder: string; open?: boolean }>(), { open: false })
</script>

<template>
  <section class="terminal-banner" :class="{ open }" :data-holder="holder">
    <span class="holder"><slot name="symbol" /></span>
    <p role="status"><slot /></p>
    <slot name="actions" />
  </section>
</template>

<style scoped>
/*
 * One height for every state: another one would resize the remote terminal under
 * the first key of the user. All of a longer text covers the terminal instead.
 */
.terminal-banner {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  display: flex;
  gap: 10px;
  align-items: center;
  height: 40px;
  padding: 0 10px 0 14px;
  background: var(--surface-raised);
}

/* The buttons stay where they were. */
.open {
  align-items: flex-start;
  height: auto;
  min-height: 40px;
  max-height: 100%;
  padding-block: 5px;
  overflow-y: auto;
}

.holder {
  display: flex;
  flex: none;
  color: var(--text-muted);
}

[data-holder='agent'] .holder {
  color: var(--agent);
}

[data-holder='user'] .holder {
  color: var(--you);
}

.open .holder {
  padding-top: 6px;
}

p {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  color: var(--text-muted);
  text-overflow: ellipsis;
  white-space: nowrap;
}

p :slotted(strong) {
  color: var(--text);
}

.open p {
  padding-block: 5px;
  white-space: normal;
}

.terminal-banner :slotted(button) {
  flex: none;
  min-height: 30px;
}

/* The terminal makes room, so the banner covers none of its lines. */
:global(.terminal:has(> .overlays > .terminal-banner)) {
  padding-top: 40px;
}

/* The smallest window. */
@media (max-height: 460px) {
  .terminal-banner:not(.open) {
    height: 34px;
  }

  .terminal-banner :slotted(button) {
    min-height: 28px;
  }

  :global(.terminal:has(> .overlays > .terminal-banner)) {
    padding-top: 34px;
  }
}
</style>
