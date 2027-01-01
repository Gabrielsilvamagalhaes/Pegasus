import type { AgentPlaces, AgentPlacesStorage } from '../agentPlacesStorage'

/** Keeps the tabs of the agents in memory. */
export class FakeAgentPlacesStorage implements AgentPlacesStorage {
  isPanelOpen = false

  constructor(public places: AgentPlaces = new Map()) {}

  load(): AgentPlaces {
    return this.places
  }

  save(places: AgentPlaces): void {
    this.places = new Map(places)
  }

  wasPanelOpen(): boolean {
    return this.isPanelOpen
  }

  notePanelOpen(isOpen: boolean): void {
    this.isPanelOpen = isOpen
  }
}
