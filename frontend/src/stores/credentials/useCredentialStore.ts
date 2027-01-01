import { defineStore } from 'pinia'
import { type ComputedRef, computed, type ShallowRef, shallowRef } from 'vue'
import type {
  CredentialNotSaved,
  CredentialQuestion,
  CredentialQuestionId,
  OpenCredentialQuestion,
} from '../../types/credentials/credential'
import type { HostId } from '../../types/hosts/host'
import type { TabId } from '../../types/tabs/tab'

/** The questions waiting for the user. No state or action ever holds a secret. */
export interface CredentialStore {
  questions: ShallowRef<OpenCredentialQuestion[]>
  /** The one on screen. It stays there while others arrive. */
  current: ComputedRef<OpenCredentialQuestion | null>
  /** The question that a tab of the last time shows in its own place. */
  questionOfTab(tabId: TabId): OpenCredentialQuestion | null
  notSaved: ShallowRef<CredentialNotSaved | null>
  /** Whose question the user answered last. A new object each time. */
  lastAnswered: ShallowRef<{ hostId: HostId } | null>
  /** Generic: a caller may pass fields this store does not know. */
  ask<Question extends CredentialQuestion>(question: Question): void
  settle(id: CredentialQuestionId): void
  /** Brings the question of a host the user picked to the screen, if it has one. */
  showHost(id: HostId): void
  /** Questions of a host that was left leave the screen at once, and no more appear. */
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
    const waiting = questions.value.filter((question) => !question.left)
    return waiting.find(({ questionId }) => questionId === picked.value) ?? waiting[0] ?? null
  })
  /** Tells the question that takes the place of another host's that it did. */
  function changeQuestions(changed: OpenCredentialQuestion[]): void {
    const gone = current.value
    questions.value = changed
    const next = current.value
    if (!gone || !next || gone.hostId === next.hostId) return
    const announced = { ...next, previous: gone.label }
    questions.value = changed.map((question) => (question === next ? announced : question))
  }
  return { picked, current, changeQuestions }
}

/** The questions of the agent are not for the user to leave. */
function leftBehind(question: OpenCredentialQuestion, id: HostId): OpenCredentialQuestion {
  const left = question.hostId === id && question.opener === 'user'
  return left ? { ...question, left } : question
}

function useQuestionList(questions: QuestionList) {
  const { picked, current, changeQuestions } = useCurrentQuestion(questions)
  return {
    current,
    leaveQuestions: (id: HostId) =>
      changeQuestions(questions.value.map((question) => leftBehind(question, id))),
    ask: (question: CredentialQuestion) => {
      const known = questions.value.some((other) => other.questionId === question.questionId)
      if (known) return
      questions.value = [...questions.value, { ...question, previous: null, left: false }]
    },
    settle: (id: CredentialQuestionId) =>
      changeQuestions(questions.value.filter((question) => question.questionId !== id)),
    showHost: (id: HostId) => {
      const wanted = questions.value.find((question) => question.hostId === id && !question.left)
      if (wanted) picked.value = wanted.questionId
    },
  }
}

/** The questions asked inside tabs, which never take the screen from each other. */
function useTabQuestions() {
  const asked = shallowRef<OpenCredentialQuestion[]>([])
  return {
    questionOfTab: (tabId: TabId) => asked.value.find((one) => one.tabId === tabId) ?? null,
    askInTab: (question: CredentialQuestion) => {
      asked.value = [...asked.value, { ...question, previous: null, left: false }]
    },
    settleInTab: (id: CredentialQuestionId) => {
      asked.value = asked.value.filter(({ questionId }) => questionId !== id)
    },
  }
}

/** The hosts the user walked away from while they were still connecting. */
function useLeftHosts(
  leaveQuestions: (id: HostId) => void,
): Pick<CredentialStore, 'leaveHost' | 'returnToHost' | 'hasLeft'> {
  const left = new Set<HostId>()
  return {
    leaveHost: (id) => {
      left.add(id)
      leaveQuestions(id)
    },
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
  const { leaveQuestions, ...list } = useQuestionList(questions)
  const { questionOfTab, askInTab, settleInTab } = useTabQuestions()
  return {
    questions,
    ...list,
    questionOfTab,
    ask: (question) => (question.tabId ? askInTab(question) : list.ask(question)),
    settle: (id) => {
      settleInTab(id)
      list.settle(id)
    },
    ...useLeftHosts(leaveQuestions),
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
