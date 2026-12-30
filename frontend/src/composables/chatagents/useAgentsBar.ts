import { type ShallowRef, shallowRef } from 'vue'
import { type AgentsBarStorage, usualAgentsBar } from '../../services/chatagents/agentsBarStorage'
import type { AgentsBarChoice, AgentsBarLook } from '../../types/chatagents/chatAgent'

/** What the user chose for the agents bar, and how they change it. */
export interface AgentsBarControls {
  bar: Readonly<ShallowRef<AgentsBarChoice>>
  toggle(): void
  /** Whoever chooses a look wants to see it, so this also shows a hidden bar. */
  chooseLook(look: AgentsBarLook): void
}

/**
 * The look of the agents bar, kept between runs. Without a storage it lasts as long as
 * the panel.
 *
 * @example const { bar, toggle, chooseLook } = useAgentsBar(storage)
 */
export function useAgentsBar(storage: AgentsBarStorage | null): AgentsBarControls {
  const bar = shallowRef(storage?.load() ?? usualAgentsBar)
  function change(choice: AgentsBarChoice): void {
    bar.value = choice
    storage?.save(choice)
  }
  return {
    bar,
    toggle: () => change({ ...bar.value, isShown: !bar.value.isShown }),
    chooseLook: (look) => change({ look, isShown: true }),
  }
}
