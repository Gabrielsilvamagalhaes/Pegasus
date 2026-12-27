<script setup lang="ts">
import { useHostSession } from '../../composables/hosts/useHostSession'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import HostPasswordPrompt from './HostPasswordPrompt.vue'

defineProps<{ inert: boolean }>()

const { requested, connecting, failure, connectWith, cancel } = useHostSession(
  injectRequired(terminalServiceKey),
)
</script>

<template>
  <div v-if="requested" class="host-layer" :inert="inert">
    <HostPasswordPrompt
      :key="requested.id"
      :host="requested"
      :connecting="connecting"
      :failure="failure"
      @connect="connectWith"
      @cancel="cancel"
    />
  </div>
</template>
