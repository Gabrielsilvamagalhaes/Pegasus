import type { LastTabs } from '../../../types/lasttabs/lastTab'
import type { LastTabsStorage } from '../lastTabsStorage'

export const noTabs: LastTabs = { tabs: [], splits: [], activeTabId: null }

/** Keeps the tabs in memory. A test reads `kept`, and every save in `saves`. */
export class FakeLastTabsStorage implements LastTabsStorage {
  readonly saves: LastTabs[] = []
  on = true
  explained = false

  constructor(public kept: LastTabs = noTabs) {}

  load(): LastTabs {
    return this.kept
  }

  save(tabs: LastTabs): void {
    this.kept = tabs
    this.saves.push(tabs)
  }

  isOn(): boolean {
    return this.on
  }

  saveChoice(isOn: boolean): void {
    this.on = isOn
  }

  wasExplained(): boolean {
    return this.explained
  }

  noteExplained(): void {
    this.explained = true
  }
}
