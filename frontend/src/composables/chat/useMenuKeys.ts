import type { Ref } from 'vue'

const steps: Partial<Record<string, (at: number, count: number) => number>> = {
  ArrowDown: (at, count) => (at + 1) % count,
  ArrowUp: (at, count) => (at - 1 + count) % count,
  Home: () => 0,
  End: (_, count) => count - 1,
}

/**
 * Moves the focus among the buttons of a menu with the arrows, Home and End.
 *
 * @example const onMenuKeydown = useMenuKeys(useTemplateRef('menu'))
 */
export function useMenuKeys(
  menu: Readonly<Ref<HTMLElement | null>>,
): (event: KeyboardEvent) => void {
  return (event) => {
    const step = steps[event.key]
    const buttons = [...(menu.value?.querySelectorAll('button') ?? [])]
    if (!step || !buttons.length) return
    event.preventDefault()
    const at = buttons.findIndex((button) => button.matches(':focus'))
    buttons[step(at, buttons.length)]?.focus()
  }
}
