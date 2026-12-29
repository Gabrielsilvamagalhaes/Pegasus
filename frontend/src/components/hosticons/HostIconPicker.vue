<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { HostIconChoice } from '../../composables/hosticons/useHostIconChoice'
import { useFailureText } from '../../composables/useFailureText'
import {
  automaticIcon,
  hostSymbols,
  type SymbolTint,
  symbolTints,
} from '../../types/hosticons/hostIcon'
import SystemLogo from '../icons/SystemLogo.vue'
import { isSystemName, type SystemName, systemLogos } from '../icons/systemLogos'
import WindowIcon from '../icons/WindowIcon.vue'
import HostIconMark from './HostIconMark.vue'

/** The icons a host can have. What is picked shows at once and is saved with the form. */
const props = defineProps<{ choice: HostIconChoice; system: string }>()

const systems = Object.keys(systemLogos) as SystemName[]
const tints = Object.entries(symbolTints) as [SymbolTint, string][]
const { t } = useI18n()
const textOf = useFailureText()
const picked = computed(() => props.choice.icon.value)
const tint = computed(() => props.choice.tint.value)
const automaticText = computed(() =>
  isSystemName(props.system)
    ? t('hosticons.readFrom', { system: t(`hosticons.systems.${props.system}`) })
    : t('hosticons.notReadYet'),
)
const failureText = computed(() => {
  const failure = props.choice.failure.value
  return failure ? textOf(failure) : ''
})
const isPicked = (kind: string, name: string) =>
  picked.value.kind === kind && picked.value.name === name
</script>

<template>
  <div class="picker" role="dialog" :aria-label="t('hosticons.choose')">
    <button
      type="button"
      class="automatic"
      name="icon-automatic"
      :aria-pressed="isPicked('automatic', '')"
      @click="choice.useAutomatic"
    >
      <HostIconMark :shown="{ icon: automaticIcon, system }" :size="20" />
      <span>
        <strong>{{ t('hosticons.automatic') }}</strong>
        <small>{{ automaticText }}</small>
      </span>
    </button>
    <h3>{{ t('hosticons.systemsTitle') }}</h3>
    <div class="grid">
      <button
        v-for="name in systems"
        :key="name"
        type="button"
        :name="`icon-${name}`"
        :aria-label="t(`hosticons.systems.${name}`)"
        :title="t(`hosticons.systems.${name}`)"
        :aria-pressed="isPicked('system', name)"
        @click="choice.useSystem(name)"
      >
        <SystemLogo :name="name" :size="18" />
      </button>
    </div>
    <h3>{{ t('hosticons.symbolsTitle') }}</h3>
    <div class="grid" :style="{ color: symbolTints[tint] }">
      <button
        v-for="name in hostSymbols"
        :key="name"
        type="button"
        class="symbol"
        :name="`icon-${name}`"
        :aria-label="t(`hosticons.symbols.${name}`)"
        :title="t(`hosticons.symbols.${name}`)"
        :aria-pressed="isPicked('symbol', name)"
        @click="choice.useSymbol(name)"
      >
        <WindowIcon :name="name" :size="18" />
      </button>
    </div>
    <fieldset class="tints" :aria-label="t('hosticons.tint')">
      <button
        v-for="[name, color] in tints"
        :key="name"
        type="button"
        :name="`tint-${name}`"
        :aria-label="t(`hosticons.tints.${name}`)"
        :title="t(`hosticons.tints.${name}`)"
        :aria-pressed="tint === name"
        @click="choice.useTint(name)"
      >
        <span :style="{ background: color }" />
      </button>
    </fieldset>
    <div class="own">
      <button type="button" class="small" name="choose-icon-image" @click="choice.chooseImage">
        <WindowIcon name="image" :size="15" />
        {{ t('hosticons.image') }}
      </button>
      <span>{{ t('hosticons.imageHint') }}</span>
    </div>
    <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
  </div>
</template>

<style scoped src="./hostIconPicker.css"></style>
