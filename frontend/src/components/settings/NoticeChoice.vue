<script setup lang="ts">
import { computed } from 'vue'
import { type NoticeService, useNoticeSetting } from '../../composables/settings/useNoticeSetting'
import { useFailureText } from '../../composables/useFailureText'
import SettingSwitch from './SettingSwitch.vue'

/** Whether the desktop tells of one kind of news. */
const props = defineProps<{ service: NoticeService; name: string; label: string }>()

const textOf = useFailureText()
const { isEnabled, failure, choose } = useNoticeSetting(props.service)
const failureText = computed(() => (failure.value ? textOf(failure.value) : ''))
</script>

<template>
  <SettingSwitch
    v-if="isEnabled !== null"
    :name="name"
    :label="label"
    :checked="isEnabled"
    @change="choose"
  />
  <p v-if="failureText" class="failure" role="alert">{{ failureText }}</p>
</template>
