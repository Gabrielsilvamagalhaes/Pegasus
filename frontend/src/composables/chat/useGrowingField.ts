import { onMounted, type Ref, watch } from 'vue'

/**
 * Makes a text field as high as its text. The CSS of the field sets the limits, from
 * where on it scrolls.
 *
 * @example useGrowingField(useTemplateRef('field'), () => draft.value)
 */
export function useGrowingField(
  field: Readonly<Ref<HTMLTextAreaElement | null>>,
  text: () => string,
): void {
  function fit(): void {
    if (!field.value) return
    // Lower first: a field never says that it is higher than its text.
    field.value.style.height = 'auto'
    field.value.style.height = `${field.value.scrollHeight}px`
  }
  onMounted(fit)
  watch(text, fit, { flush: 'post' })
}
