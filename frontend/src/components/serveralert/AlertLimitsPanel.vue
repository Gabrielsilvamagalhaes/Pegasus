<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ServerLimitsEditing } from '../../composables/serveralert/useServerLimits'
import { useFailureText } from '../../composables/useFailureText'
import GlassPlate from '../glass/GlassPlate.vue'
import WindowIcon from '../icons/WindowIcon.vue'
import LimitField from './LimitField.vue'

/** The limits of a server and where they count. Every change is saved at once. */
const props = defineProps<{ name: string; editing: ServerLimitsEditing }>()
const emit = defineEmits<{ close: [] }>()

const metrics = ['cpu', 'memory', 'storage'] as const

const { t } = useI18n()
const textOf = useFailureText()
const panel = useTemplateRef<HTMLElement>('panel')
const limits = computed(() => props.editing.limits.value)
const failureText = computed(() => {
  const failure = props.editing.failure.value
  return failure ? textOf(failure) : ''
})

onMounted(() => panel.value?.querySelector('input')?.focus())
</script>

<template>
  <div
    v-if="limits"
    ref="panel"
    class="limits"
    role="dialog"
    data-glass="over"
    :aria-label="t('serveralert.title')"
    @keydown.esc.stop="emit('close')"
  >
    <GlassPlate />
    <div class="scrolled">
      <div class="heading">
        <h2>{{ t('serveralert.title') }}</h2>
        <button
          type="button"
          class="icon"
          name="close-alert-limits"
          :aria-label="t('serveralert.close')"
          @click="emit('close')"
        >
          <WindowIcon name="close" :size="15" />
        </button>
      </div>
      <div class="fields">
        <LimitField
          v-for="metric in metrics"
          :key="metric"
          :metric="metric"
          :limit="limits[metric]"
          @change="editing.setLimit(metric, $event)"
        />
      </div>
      <div class="scope" role="radiogroup" :aria-label="t('serveralert.scope.label')">
        <label>
          <input type="radio" name="alert-scope" value="shared" :checked="!limits.isOwn" @change="editing.setOwn(false)" />
          <span>
            {{ t('serveralert.scope.shared') }}
            <small>{{ t('serveralert.scope.sharedNote') }}</small>
          </span>
        </label>
        <label>
          <input type="radio" name="alert-scope" value="own" :checked="limits.isOwn" @change="editing.setOwn(true)" />
          <span>
            {{ t('serveralert.scope.own', { name }) }}
            <small>{{ t('serveralert.scope.ownNote') }}</small>
          </span>
        </label>
      </div>
      <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
      <p class="pace">{{ t('serveralert.pace') }}</p>
    </div>
  </div>
</template>

<style scoped>
.limits {
  position: absolute;
  z-index: 2;
  top: calc(100% + 6px);
  right: 0;
  width: min(344px, calc(100vw - 32px));
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface-raised);
  box-shadow: 0 12px 32px rgb(18 22 31 / 60%);
}

/* Not the panel itself: its glass must not scroll. */
.scrolled {
  display: grid;
  gap: 14px;
  max-height: calc(100vh - 190px);
  padding: 14px 16px 16px;
  overflow-y: auto;
}

/* The numbers under it must not show through the glass: WebKitGTK does not blur them here. */
.limits :deep(.glass-frost) {
  background: var(--solid-raised);
}

.heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin: -4px -6px -6px 0;
}

.fields {
  display: grid;
  gap: 4px;
}

.scope {
  display: grid;
  gap: 10px;
}

.scope,
.pace {
  padding-top: 14px;
  border-top: 1px solid var(--border);
}

label {
  display: grid;
  grid-template-columns: 16px minmax(0, 1fr);
  gap: 10px;
}

label span {
  overflow-wrap: anywhere;
}

small {
  display: block;
}

small,
.pace {
  color: var(--text-muted);
  font-size: 12px;
}
</style>
