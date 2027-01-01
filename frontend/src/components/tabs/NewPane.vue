<script setup lang="ts">
import { computed, onMounted, ref, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useNewPaneOptions } from '../../composables/tabs/useNewPaneOptions'
import { useOpenSessionTab } from '../../composables/tabs/useOpenSessionTab'
import { useTerminalConnection } from '../../composables/terminal/useTerminalConnection'
import { isFieldInUse } from '../../services/credentials/fieldInUse'
import { injectRequired } from '../../services/injectRequired'
import { terminalServiceKey } from '../../services/terminal/terminalService'
import { useHostStore } from '../../stores/hosts/useHostStore'
import { useSplitStore } from '../../stores/tabs/useSplitStore'
import { useTabStore } from '../../stores/tabs/useTabStore'
import type { PickerOption } from '../../types/picker/pickerOption'
import WindowIcon from '../icons/WindowIcon.vue'
import OptionPicker from '../picker/OptionPicker.vue'
import TypedServerLogin from '../terminal/TypedServerLogin.vue'
import PaneHeading from './PaneHeading.vue'

/** The empty place of a split, where the user chooses what opens. */

const { t } = useI18n()
const tabs = useTabStore()
const hosts = useHostStore()
const split = useSplitStore()
const typed = ref('')
const { options, target, emptyText, pick } = useNewPaneOptions(typed)
const openTab = useOpenSessionTab(injectRequired(terminalServiceKey))
const { connecting, failure, connect } = useTerminalConnection(openTab, split.arrive)
const picker = useTemplateRef<InstanceType<typeof OptionPicker>>('picker')
const login = useTemplateRef<InstanceType<typeof TypedServerLogin>>('login')
const hint = computed(() => t(target.value ? 'terminal.form.toPassword' : 'split.newPane.toOpen'))

// The user just asked for this pane, so it takes the keyboard from the terminal.
onMounted(() => picker.value?.focus())
// A connection that did not work out leaves the user here again.
watch(
  () => tabs.covered,
  (isCovered) => {
    if (!isCovered && !isFieldInUse()) picker.value?.focus()
  },
  { flush: 'post' },
)
// Another terminal on a server that is not saved: only its password is missing.
watch(target, (_, before) => !before && onTargetTyped(), { flush: 'post' })
let isPasswordNext = false
function onTargetTyped(): void {
  if (isPasswordNext) login.value?.focus()
  isPasswordNext = false
}
function onOptionPick(option: PickerOption): void {
  isPasswordNext = true
  pick(option)
}
</script>

<template>
  <section
    class="new-pane"
    :aria-label="t('split.newPane.title')"
    @keydown.esc.stop="split.cancelNewPane()"
  >
    <PaneHeading :name="t('split.newPane.title')" focused>
      <button
        type="button"
        class="icon"
        name="cancel-new-pane"
        :aria-label="t('split.newPane.cancel')"
        :title="t('split.newPane.cancel')"
        @click="split.cancelNewPane()"
      >
        <WindowIcon name="close" :size="14" />
      </button>
    </PaneHeading>
    <!-- Hidden under the connection that it waits for, which lies over it. -->
    <div v-show="!hosts.requested" class="choice">
      <OptionPicker
        ref="picker"
        v-model="typed"
        name="new-pane-choice"
        :label="t('split.newPane.find')"
        :options="options"
        :empty="emptyText"
        :hint="hint"
        @pick="onOptionPick"
        @submit="login?.focus()"
      >
        <TypedServerLogin
          v-if="target"
          ref="login"
          :target="target"
          :connecting="connecting"
          :failure="failure"
          @connect="connect"
          @save="hosts.openEditor(null, target)"
        />
      </OptionPicker>
    </div>
  </section>
</template>

<style scoped>
.new-pane {
  position: absolute;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  pointer-events: auto;
}

.choice {
  display: flex;
  flex: 1;
  flex-direction: column;
  width: min(460px, 100% - 28px);
  min-height: 0;
  margin: 0 auto;
  padding: 14px 0;
}

.choice > :deep(.picker) {
  container: new-pane-picker / inline-size;
  flex: 0 1 auto;
}

/* The name of a server says more than its address in little room. */
@container new-pane-picker (max-width: 330px) {
  .choice :deep(:is(.field, [role="option"])) {
    gap: 8px;
    padding: 0 10px;
  }

  .choice :deep([role="option"] .title) {
    max-width: none;
  }

  .choice :deep([role="option"] .detail) {
    display: none;
  }
}
</style>
