import { type Ref, ref } from 'vue'
import type { DropdownOption, DropdownValue } from '../../types/dropdown/dropdownOption'
import { typedOption } from './typedOption'

/** A list of options that opens, and the option in it that Enter chooses. */
export interface Dropdown {
  isOpen: Readonly<Ref<boolean>>
  /** The index of the option that Enter chooses, or -1. */
  current: Readonly<Ref<number>>
  /** Whether the pointer chose it, and not the keys. */
  isPointed: Readonly<Ref<boolean>>
  toggle(): void
  close(): void
  pointAt(index: number): void
  choose(index: number): void
  /** For the field, which keeps the focus while the list is open. */
  onKeydown(event: KeyboardEvent): void
}

const steps: Partial<Record<string, (at: number, last: number) => number>> = {
  ArrowDown: (at, last) => Math.min(last, at + 1),
  ArrowUp: (at) => Math.max(0, at - 1),
  Home: () => 0,
  End: (_, last) => last,
}
/** Letters closer together than this are of one word, in milliseconds. */
const wordPause = 700

/**
 * Opens a list and moves in it as the select of a browser does: arrows, Home, End and
 * the first letters move, Enter and Space choose, Escape closes.
 *
 * @example const { isOpen, onKeydown } = useDropdown(() => props.options, () => props.value, pick)
 */
export function useDropdown<Value extends DropdownValue>(
  options: () => readonly DropdownOption<Value>[],
  value: () => Value,
  pick: (value: Value) => void,
): Dropdown {
  const isOpen = ref(false)
  const current = ref(-1)
  const isPointed = ref(false)
  let typed = ''
  let typedAt = 0

  function moveTo(index: number): void {
    current.value = index
    isPointed.value = false
  }

  function open(): void {
    if (!options().length) return
    typed = ''
    moveTo(options().findIndex((option) => option.value === value()))
    isOpen.value = true
  }

  function close(): void {
    isOpen.value = false
  }

  function choose(index: number): void {
    const option = options()[index]
    close()
    if (option && option.value !== value()) pick(option.value)
  }

  function onLetter({ key, timeStamp }: KeyboardEvent): void {
    if (!isOpen.value) open()
    typed = timeStamp - typedAt < wordPause ? typed + key : key
    typedAt = timeStamp
    const texts = options().map(({ text }) => text)
    const found = typedOption(texts, typed, current.value)
    if (found >= 0) moveTo(found)
  }

  /** Returns whether the key was one of an open list. */
  function onOpenKey(event: KeyboardEvent): boolean {
    const step = steps[event.key]
    if (step) moveTo(step(current.value, options().length - 1))
    else if (event.key === 'Escape') close()
    else if (event.key !== 'Enter' && event.key !== ' ') return false
    // The Enter that opened the list must not choose in it while it is held.
    else if (!event.repeat) choose(current.value)
    return true
  }

  /** Enter and Space click the field by themselves, which opens the list. */
  function onClosedKey({ key }: KeyboardEvent): boolean {
    if (key !== 'ArrowDown' && key !== 'ArrowUp') return false
    open()
    return true
  }

  function onKeydown(event: KeyboardEvent): void {
    // A shortcut of the window can hide the field, and nothing would close the list then.
    if (event.ctrlKey || event.metaKey || event.altKey) {
      close()
      return
    }
    const isTaken = isOpen.value ? onOpenKey(event) : onClosedKey(event)
    const isLetter = !isTaken && event.key.length === 1 && event.key !== ' '
    if (isLetter) onLetter(event)
    if (!isTaken && !isLetter) return
    event.preventDefault()
    event.stopPropagation()
  }

  return {
    isOpen,
    current,
    isPointed,
    toggle: () => (isOpen.value ? close() : open()),
    close,
    pointAt: (index) => {
      current.value = index
      isPointed.value = true
    },
    choose,
    onKeydown,
  }
}
