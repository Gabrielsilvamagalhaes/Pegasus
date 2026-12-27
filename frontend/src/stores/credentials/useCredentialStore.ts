import { defineStore } from 'pinia'
import { type ComputedRef, computed, type ShallowRef, shallowRef } from 'vue'
import type {
  CredentialNotSaved,
  CredentialQuestionId,
  OpenCredentialQuestion,
} from '../../types/credentials/credential'
import type { HostId } from '../../types/hosts/host'

/** The questions waiting for the user. No state or action ever holds a secret. */
export interface CredentialStore {
  questions: ShallowRef<OpenCredentialQuestion[]>
  /** The one on screen. It stays there while others arrive. */
  current: ComputedRef<OpenCredentialQuestion | null>
  notSaved: ShallowRef<CredentialNotSaved | null>
  /** Whose question the user answered last. A new object each time. */
  lastAnswered: ShallowRef<{ hostId: HostId } | null>
  ask(question: OpenCredentialQuestion): void
  settle(id: CredentialQuestionId): void
  /** Brings the question of a host to the screen, if it has one. */
  showHost(id: HostId): void
  noteAnswer(id: HostId): void
  reportNotSaved(notSaved: CredentialNotSaved | null): void
}

type QuestionList = ShallowRef<OpenCredentialQuestion[]>

function useQuestionList(questions: QuestionList) {
  const picked = shallowRef<CredentialQuestionId | null>(null)
  const current = computed(() => {
    const shown = questions.value.find((question) => question.questionId === picked.value)
    return shown ?? questions.value[0] ?? null
  })
  return {
    current,
    ask: (question: OpenCredentialQuestion) => {
      const known = questions.value.some((other) => other.questionId === question.questionId)
      if (!known) questions.value = [...questions.value, question]
    },
    settle: (id: CredentialQuestionId) => {
      questions.value = questions.value.filter((question) => question.questionId !== id)
    },
    showHost: (id: HostId) => {
      const wanted = questions.value.find((question) => question.hostId === id)
      if (wanted) picked.value = wanted.questionId
    },
  }
}

/**
 * What the backend wants the user to type, and what came of saving it.
 *
 * @example const store = useCredentialStore(); store.current?.label
 */
export const useCredentialStore = defineStore('credentials', (): CredentialStore => {
  const questions: QuestionList = shallowRef([])
  const notSaved = shallowRef<CredentialNotSaved | null>(null)
  const lastAnswered = shallowRef<{ hostId: HostId } | null>(null)
  return {
    questions,
    ...useQuestionList(questions),
    notSaved,
    lastAnswered,
    noteAnswer: (hostId) => {
      lastAnswered.value = { hostId }
    },
    reportNotSaved: (reported) => {
      notSaved.value = reported
    },
  }
})
