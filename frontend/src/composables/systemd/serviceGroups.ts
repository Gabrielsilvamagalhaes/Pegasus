import type {
  ServiceFilterState,
  ServiceOrigin,
  ServiceSearch,
  ServiceState,
  SystemdUnit,
} from '../../types/systemd/systemd'

/** The services with something in common. */
export interface ServiceGroup {
  /** Where they come from, or `failed` for the ones that need a look. */
  id: 'failed' | ServiceOrigin
  /** The ones that the search finds. */
  shown: SystemdUnit[]
  /** How many run, and how many there are. The search leaves none out. */
  running: number
  all: number
}

const groupOrder: readonly ServiceGroup['id'][] = ['failed', 'created', 'package', 'system']

/** In which state the filter finds a service. One that did its work is in none of them. */
const filterStates: Record<ServiceState, ServiceFilterState | null> = {
  running: 'running',
  working: 'running',
  done: null,
  stopped: 'stopped',
  failed: 'failed',
  retrying: 'failed',
}

/** What runs comes first: a server has many services that only run once in a while. */
const stateOrder: Record<ServiceState, number> = {
  failed: 0,
  retrying: 0,
  running: 1,
  working: 1,
  done: 2,
  stopped: 3,
}

/**
 * Whether the filter finds a service in a state.
 *
 * @example isInState(nginx, 'running') // true
 */
export function isInState({ state }: SystemdUnit, wanted: ServiceFilterState): boolean {
  return filterStates[state] === wanted
}

/**
 * The name of a service as people say it.
 *
 * @example serviceName({ unit: 'nginx.service' }) // 'nginx'
 */
export function serviceName({ unit }: Pick<SystemdUnit, 'unit'>): string {
  return unit.replace(/\.service$/, '')
}

/**
 * Groups services by where they come from, with the failed ones in front. A group without
 * anything to show is left out.
 *
 * @example groupServices(overview.services, { text: 'web', state: 'running' })
 */
export function groupServices(
  services: readonly SystemdUnit[],
  search: ServiceSearch,
): ServiceGroup[] {
  const wanted = search.text.trim().toLowerCase()
  const isFound = (item: SystemdUnit) =>
    (!search.state || isInState(item, search.state)) &&
    [serviceName(item), item.description].some((text) => text.toLowerCase().includes(wanted))
  return groupOrder
    .map((id) => {
      const all = services.filter(
        (item) => (isInState(item, 'failed') ? 'failed' : item.origin) === id,
      )
      return {
        id,
        shown: all
          .filter(isFound)
          .sort((a, b) => stateOrder[a.state] - stateOrder[b.state] || (a.unit < b.unit ? -1 : 1)),
        running: all.filter((item) => isInState(item, 'running')).length,
        all: all.length,
      }
    })
    .filter(({ shown }) => shown.length > 0)
}
