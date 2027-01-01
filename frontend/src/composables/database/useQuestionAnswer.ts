import { type Ref, ref, watch } from 'vue'
import { readCallFailure } from '../../services/callFailure'
import { useQueryBookStore } from '../../stores/database/useQueryBookStore'
import { useFailureText } from '../useFailureText'

/** The answer to a question about saved queries or the history. */
export interface QuestionAnswer {
  isBusy: Ref<boolean>
  /** Why the last answer did not work, as text. */
  failure: Ref<string>
  /** Does what the user answered and closes the dialog, which stays if that fails. */
  answer(work: () => Promise<void>): Promise<void>
}

/**
 * Carries out the answer of a dialog of the query book.
 *
 * @example const { answer, failure } = useQuestionAnswer(); await answer(() => saved.remove(link, query))
 */
export function useQuestionAnswer(): QuestionAnswer {
  const store = useQueryBookStore()
  const textOf = useFailureText()
  const isBusy = ref(false)
  const failure = ref('')
  watch(
    () => store.question,
    () => {
      failure.value = ''
    },
  )
  const answer = async (work: () => Promise<void>) => {
    if (isBusy.value) return
    isBusy.value = true
    failure.value = ''
    try {
      await work()
      store.question = null
    } catch (error) {
      failure.value = textOf(readCallFailure(error))
    } finally {
      isBusy.value = false
    }
  }
  return { isBusy, failure, answer }
}
