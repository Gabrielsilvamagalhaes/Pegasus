<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { serviceName } from '../../composables/systemd/serviceGroups'
import type {
  ServiceCrash,
  ServiceQuestion,
  TypedSudoPassword,
} from '../../composables/systemd/useServiceActions'
import { useServiceLine } from '../../composables/systemd/useServiceLine'
import type { ServiceAction, SystemdUnit } from '../../types/systemd/systemd'
import ServiceButtons from './ServiceButtons.vue'
import ServiceDot from './ServiceDot.vue'
import ServiceFacts from './ServiceFacts.vue'
import ServiceQuestionBox from './ServiceQuestionBox.vue'

/** One service. `working` is what it is doing because the user asked. */
const props = defineProps<{
  service: SystemdUnit
  /** Who is logged in, whose password sudo wants. */
  user: string
  mayAct: boolean
  /** Whether there is a saved host to keep a password for. */
  maySave: boolean
  working?: ServiceAction
  crash?: ServiceCrash
  question: ServiceQuestion | null
}>()
const emit = defineEmits<{
  ask: [action: ServiceAction]
  answer: [typed: TypedSudoPassword]
  cancel: []
  logs: []
  copy: [text: string]
}>()

const { t } = useI18n()
const lineOf = useServiceLine()
const isOpen = ref(false)
const name = computed(() => serviceName(props.service))
const line = computed(() => lineOf(props.service, props.working, props.crash))
/** One that fails again and again can be up for the moment that it was read in. */
const dot = computed(() => {
  if (props.working) return 'working'
  return props.crash ? 'failed' : props.service.state
})
const hasFailed = computed(
  () => !props.working && (!!props.crash || ['failed', 'retrying'].includes(props.service.state)),
)
</script>

<template>
  <div class="row" :data-service="name">
    <div class="head">
      <button
        type="button"
        class="quiet about"
        name="service-details"
        :aria-expanded="isOpen"
        @click="isOpen = !isOpen"
      >
        <ServiceDot :state="dot" />
        <span class="words">
          <strong>{{ name }}</strong>
          <span class="line" :class="{ failed: hasFailed }">{{ line }}</span>
        </span>
      </button>
      <ServiceButtons
        :service="service"
        :name="name"
        :user="user"
        :may-act="mayAct"
        :working="!!working"
        @ask="(action) => emit('ask', action)"
        @logs="emit('logs')"
        @copy="(text) => emit('copy', text)"
      />
    </div>
    <ServiceQuestionBox
      v-if="question"
      :key="question.about"
      :question="question"
      :service="service"
      :user="user"
      :may-save="maySave"
      @answer="(typed) => emit('answer', typed)"
      @cancel="emit('cancel')"
    />
    <pre
      v-if="service.lastLines.length"
      :aria-label="t('systemd.lastLines', { name })"
    >{{ service.lastLines.join('\n') }}</pre>
    <ServiceFacts v-if="isOpen" :service="service" :line="line" />
  </div>
</template>

<style scoped src="../docker/containerRow.css"></style>
<style scoped>
.line {
  font-family: var(--font-ui);
}

.failed {
  color: var(--danger);
}

pre {
  max-height: 160px;
  margin: 0 12px 12px 27px;
  padding: 8px 10px;
  overflow: auto;
  border-radius: 7px;
  background: var(--surface);
  font: 400 12px / 1.5 var(--font-terminal);
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
</style>
