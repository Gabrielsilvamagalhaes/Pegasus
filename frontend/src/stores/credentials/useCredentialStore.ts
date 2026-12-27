import { defineStore } from 'pinia'
import { type ComputedRef, computed, type ShallowRef, shallowRef } from 'vue'
import type {
  CredentialNotSaved,
  CredentialQuestionId,
  OpenCredentialQuestion,
} from '../../types/credentials/credential'
import type { HostId } from '../../types/hosts/host'
import { useSecretEntryStore } from './useSecretEntryStore'

/** A question as it arrives. `takesFocus` is whether the keyboard is free. */
export type AskedQuestion = Omit<OpenCredentialQuestion, 'previous'>

/** The questions waiting for the user. No state or action ever holds a secret. */
export interface CredentialStore {
  questions: ShallowRef<OpenCredentialQuestion[]>
  /** The one on screen. It stays there while others arrive. */
  current: ComputedRef<OpenCredentialQuestion | null>
  notSaved: ShallowRef<CredentialNotSaved | null>
  /** Whose question the user answered last. A new object each time. */
  lastAnswered: ShallowRef<{ hostId: HostId } | null>
  ask(question: AskedQuestion): void
  settle(id: CredentialQuestionId): void
  /** Brings the question of a host the user picked to the screen, if it has one. */
  showHost(id: HostId): void
  /** The user asked for the question on screen, so it may take the focus. */
  focusCurrent(): void
  /** Questions of a host that was left are not for the screen. */
  leaveHost(id: HostId): void
  returnToHost(id: HostId): void
  hasLeft(id: HostId): boolean
  noteAnswer(id: HostId): void
  reportNotSaved(notSaved: CredentialNotSaved | null): void
}

type QuestionList = ShallowRef<OpenCredentialQuestion[]>

/** Which question is on screen: the one picked, or else the oldest. */
function useCurrentQuestion(questions: QuestionList) {
  const picked = shallowRef<CredentialQuestionId | null>(null)
  const current = computed(() => {
    const shown = questions.value.find((question) => question.questionId === picked.value)
    return shown ?? questions.value[0] ?? null
  })
  function changeCurrent(changes: Partial<OpenCredentialQuestion>): void {
    const changed = current.value
    questions.value = questions.value.map((question) =>
      question === changed ? { ...question, ...changes } : question,
    )
  }
  return { picked, current, changeCurrent }
}

function useQuestionList(questions: QuestionList) {
  const entries = useSecretEntryStore()
  const { picked, current, changeCurrent } = useCurrentQuestion(questions)
  return {
    current,
    ask: ({ takesFocus, ...question }: AskedQuestion) => {
      const known = questions.value.some((other) => other.questionId === question.questionId)
      if (known) return
      // One that waits its turn would appear in the middle of the typing.
      const appearsNow = current.value === null && entries.held === null
      const opened = { ...question, takesFocus: takesFocus && appearsNow, previous: null }
      questions.value = [...questions.value, opened]
    },
    settle: (id: CredentialQuestionId) => {
      entries.close(id)
      const settled = current.value
      questions.value = questions.value.filter((question) => question.questionId !== id)
      if (settled?.questionId !== id || settled.hostId === current.value?.hostId) return
      changeCurrent({ previous: settled.label })
    },
    showHost: (id: HostId) => {
      const wanted = questions.value.find((question) => question.hostId === id)
      if (!wanted) return
      picked.value = wanted.questionId
      changeCurrent({ takesFocus: true })
    },
    focusCurrent: () => changeCurrent({ takesFocus: true }),
  }
}

/** The hosts the user walked away from while they were still connecting. */
function useLeftHosts(): Pick<CredentialStore, 'leaveHost' | 'returnToHost' | 'hasLeft'> {
  const left = new Set<HostId>()
  return {
    leaveHost: (id) => left.add(id),
    returnToHost: (id) => left.delete(id),
    hasLeft: (id) => left.has(id),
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
    ...useLeftHosts(),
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
