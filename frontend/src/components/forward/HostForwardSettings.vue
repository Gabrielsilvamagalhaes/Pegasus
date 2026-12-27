<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useForwardForm } from '../../composables/forward/useForwardForm'
import { useHostForwards } from '../../composables/forward/useHostForwards'
import { useFailureText } from '../../composables/useFailureText'
import { forwardServiceKey } from '../../services/forward/forwardService'
import { injectRequired } from '../../services/injectRequired'
import { useForwardStore } from '../../stores/forward/useForwardStore'
import type { Host } from '../../types/hosts/host'
import ForwardFields from './ForwardFields.vue'
import ForwardRow from './ForwardRow.vue'

const props = defineProps<{ host: Host }>()

const { t } = useI18n()
const textOf = useFailureText()
const service = injectRequired(forwardServiceKey)
const store = useForwardStore()
const list = useHostForwards(service, store, props.host.id)
const form = useForwardForm(list.save)
const { forwards, failure } = list
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))

onMounted(() => Promise.all([store.follow(service), list.load()]))
</script>

<template>
  <section>
    <h2>{{ t('forward.list.title') }}</h2>
    <p class="hint">{{ t('forward.list.hint') }}</p>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
    <ul>
      <ForwardRow
        v-for="forward in forwards"
        :key="forward.id"
        :forward="forward"
        :status="store.statuses[forward.id] ?? null"
        @start="list.start(forward.id)"
        @stop="list.stop(forward.id)"
        @edit="form.edit(forward)"
        @remove="list.remove(forward.id)"
      />
    </ul>
    <ForwardFields :form="form" />
  </section>
</template>

<style scoped>
section {
  margin-top: 28px;
}

h2 {
  margin: 0;
  font-size: 16px;
}

ul {
  margin: 0 0 14px;
  padding: 0;
  list-style: none;
}

.hint {
  color: var(--text-muted);
}

.failure {
  color: var(--danger);
}
</style>
