<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRequestedChanges } from '../../composables/approval/useRequestedChanges'
import { readEditQuestion } from '../../composables/transfer/editQuestion'
import { useFailureText } from '../../composables/useFailureText'
import type { ApprovalRequest } from '../../types/approval/approval'
import ApprovalText from '../approval/ApprovalText.vue'
import RequestedChanges from '../approval/RequestedChanges.vue'
import ApprovalPath from './ApprovalPath.vue'

const props = defineProps<{ request: ApprovalRequest; shown: boolean }>()
/** Whether the path and the end of the changes were in view. Without them it stays false. */
const emit = defineEmits<{ read: [isRead: boolean] }>()

const { t } = useI18n()
const textOf = useFailureText()
const question = computed(() => readEditQuestion(props.request.parts))
const { comparison, failure } = useRequestedChanges(() => props.request)
const isPathRead = ref(false)
const areChangesRead = ref(false)
watch(comparison, () => {
  areChangesRead.value = false
})
watch([isPathRead, areChangesRead], ([path, changes]) => emit('read', path && changes))
</script>

<template>
  <ApprovalText v-if="!question" :request="request" :shown="shown" />
  <template v-else>
    <p data-field="host">{{ t('transfer.edit.host', { host: question.hostName }) }}</p>
    <ApprovalPath
      :request="request"
      :parts="question.path"
      field="path"
      :label="t(question.creates ? 'transfer.edit.create' : 'transfer.edit.change')"
      :shown="shown"
      @read="isPathRead = $event"
    />
    <ApprovalPath
      v-if="question.askedPath.length"
      :request="request"
      :parts="question.askedPath"
      field="askedPath"
      :label="t('transfer.askedRemote')"
      :shown="shown"
    />
  </template>
  <RequestedChanges
    v-if="comparison"
    :key="request.id"
    :comparison="comparison"
    :shown="shown"
    @read="areChangesRead = $event"
  />
  <p v-if="comparison && !areChangesRead" class="unread">{{ t('approval.unread') }}</p>
  <p v-if="failure" class="failure" role="alert">{{ textOf(failure) }}</p>
</template>

<style scoped>
.unread {
  flex: none;
  font-size: 12px;
  font-weight: 600;
}
</style>
