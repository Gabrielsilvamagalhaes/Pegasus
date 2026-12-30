import { type ComputedRef, computed, type Ref, ref, shallowRef, watch } from 'vue'
import type { ChatSkill } from '../../types/chat/chatSkill'
import { matchingSkills } from './matchingSkills'

/** What the menu shows: skills to choose from, or why there are none. */
export type SkillMenuState = 'choosing' | 'reading' | 'unread' | 'empty' | 'unmatched'

/** The skills that show while the user writes a slash and a name. */
export interface SkillMenu {
  isOpen: ComputedRef<boolean>
  state: ComputedRef<SkillMenuState>
  /** Those that fit, in the order they show. */
  found: ComputedRef<readonly ChatSkill[]>
  /** The one Enter takes, or null. */
  current: ComputedRef<ChatSkill | null>
  /** Whether nothing but the slash is there, so that all skills show. */
  isWhole: ComputedRef<boolean>
  /** What the chosen skill takes, as long as nothing stands after its name. */
  hint: ComputedRef<string>
  pick(skill: ChatSkill): void
  read(): Promise<void>
  /** Closes the menu until something else is typed. */
  close(): void
  /** Takes the keys of the menu, and says whether this was one. */
  takeKey(event: KeyboardEvent): boolean
}

const steps: Partial<Record<string, number>> = { ArrowDown: 1, ArrowUp: -1 }

/** Reads the skills. The last ones stay while they are read again. */
function useReadSkills(load: () => Promise<readonly ChatSkill[]>) {
  const skills = shallowRef<readonly ChatSkill[] | null>(null)
  const isUnread = ref(false)
  let isReading = false

  async function read(): Promise<void> {
    if (isReading) return
    isReading = true
    isUnread.value = false
    try {
      skills.value = await load()
    } catch (error) {
      isUnread.value = true
      console.info(JSON.stringify({ event: 'skills_unread', reason: String(error) }))
    }
    isReading = false
  }
  return { skills, isUnread, read }
}

/**
 * Offers the skills of the user while the draft is a slash and the beginning of a name.
 * They are read each time the menu opens, as they change outside of Pegasus.
 *
 * @example const { isOpen, found, takeKey } = useSkillMenu(draft, () => service.skills())
 */
export function useSkillMenu(
  draft: Ref<string>,
  load: () => Promise<readonly ChatSkill[]>,
): SkillMenu {
  const { skills, isUnread, read } = useReadSkills(load)
  const isClosed = ref(false)
  const currentName = ref('')
  /** Null when no name is being written: a path has another slash, a message has a space. */
  const typed = computed(() => /^\/([^\s/]*)$/.exec(draft.value)?.[1] ?? null)
  const isOpen = computed(() => typed.value !== null && !isClosed.value)
  const found = computed(() => matchingSkills(skills.value ?? [], typed.value ?? ''))
  const current = computed(
    () => found.value.find(({ name }) => name === currentName.value) ?? found.value[0] ?? null,
  )
  const state = computed<SkillMenuState>(() => {
    if (found.value.length) return 'choosing'
    if (skills.value?.length) return 'unmatched'
    if (isUnread.value) return 'unread'
    return skills.value ? 'empty' : 'reading'
  })
  const hint = computed(
    () => skills.value?.find(({ name }) => draft.value === `/${name} `)?.argumentHint ?? '',
  )

  watch(draft, () => {
    isClosed.value = false
    currentName.value = ''
  })
  watch(isOpen, (opens) => opens && void read(), { immediate: true })

  function pick({ name }: ChatSkill): void {
    draft.value = `/${name} `
  }
  function move(step: number): void {
    const { length } = found.value
    const at = current.value ? found.value.indexOf(current.value) : 0
    currentName.value = found.value[(at + step + length) % length]?.name ?? ''
  }
  function close(): void {
    isClosed.value = true
  }
  function takeKey(event: KeyboardEvent): boolean {
    if (!isOpen.value || event.isComposing || event.shiftKey) return false
    const step = steps[event.key]
    if (event.key === 'Escape') close()
    else if (step && current.value) move(step)
    else if (['Enter', 'Tab'].includes(event.key) && current.value) pick(current.value)
    // A slash alone is no message.
    else if (event.key !== 'Enter' || typed.value !== '') return false
    event.preventDefault()
    return true
  }

  const isWhole = computed(() => typed.value === '')
  return { isOpen, state, found, current, isWhole, hint, pick, read, close, takeKey }
}
