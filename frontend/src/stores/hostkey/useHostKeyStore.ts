import { defineStore } from 'pinia'
import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { HostKeyService } from '../../services/hostkey/hostKeyService'
import type { HostKeyQuestion } from '../../types/hostkey/hostKey'

/** The code of an answer that came after the connection stopped waiting. */
const notWaitingCode = 'hostkey.not_waiting'

interface HostKeyQuestionState {
  question: ShallowRef<HostKeyQuestion | null>
  answering: Ref<boolean>
  /** Why the answer did not reach the backend. */
  failure: ShallowRef<CallFailure | null>
}

/** The calls that keep the question in step with the backend. */
export interface HostKeyStoreActions {
  /** Shows questions as they are asked, and returns the function that stops. */
  follow(service: HostKeyService): () => void
  answer(service: HostKeyService, trusted: boolean): Promise<void>
}

function show(state: HostKeyQuestionState, question: HostKeyQuestion | null): void {
  state.question.value = question
  state.failure.value = null
}

/** The window may have loaded after the question was asked. */
async function catchUp(state: HostKeyQuestionState, service: HostKeyService): Promise<void> {
  try {
    const pending = await service.pendingQuestion()
    // An event that arrived meanwhile is newer than this reply.
    if (pending && !state.question.value) show(state, pending)
  } catch (error) {
    console.error(
      JSON.stringify({ event: 'host_key_question_unavailable', ...readCallFailure(error) }),
    )
  }
}

function followQuestions(state: HostKeyQuestionState, service: HostKeyService): () => void {
  const stopAsked = service.onAsked((question) => show(state, question))
  const stopSettled = service.onSettled((id) => {
    if (state.question.value?.id === id) show(state, null)
  })
  void catchUp(state, service)
  return () => {
    stopAsked()
    stopSettled()
  }
}

/** The question stays until the backend settles it, so a lost answer can be repeated. */
async function answerQuestion(
  state: HostKeyQuestionState,
  service: HostKeyService,
  trusted: boolean,
): Promise<void> {
  const answered = state.question.value
  if (!answered || state.answering.value) return
  state.answering.value = true
  try {
    await service.answer(answered.id, trusted)
  } catch (error) {
    const failure = readCallFailure(error)
    if (state.question.value?.id !== answered.id) return
    if (failure.code === notWaitingCode) show(state, null)
    else state.failure.value = failure
  } finally {
    state.answering.value = false
  }
}

/**
 * The open question about a new host key. The backend asks one at a time,
 * whoever opened the connection.
 *
 * @example const store = useHostKeyStore(); onUnmounted(store.follow(service))
 */
export const useHostKeyStore = defineStore(
  'hostKeys',
  (): HostKeyQuestionState & HostKeyStoreActions => {
    const state: HostKeyQuestionState = {
      question: shallowRef(null),
      answering: ref(false),
      failure: shallowRef(null),
    }
    return {
      ...state,
      follow: (service) => followQuestions(state, service),
      answer: (service, trusted) => answerQuestion(state, service, trusted),
    }
  },
)
