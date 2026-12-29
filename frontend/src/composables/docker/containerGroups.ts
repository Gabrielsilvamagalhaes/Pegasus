import type { Container, ContainerSearch } from '../../types/docker/docker'

/** The containers of one project of Docker Compose, or the ones in none. */
export interface ContainerGroup {
  /** The name of the project, empty for the containers in none. */
  project: string
  folder: string
  /** The ones that the search finds. */
  shown: Container[]
  /** The ones with a process, and the ones without. The search leaves none out. */
  up: Container[]
  down: Container[]
}

function groupOf(
  project: string,
  containers: Container[],
  search: ContainerSearch,
): ContainerGroup {
  const wanted = search.text.trim().toLowerCase()
  const isFound = ({ name, image, condition }: Container) =>
    (!search.condition || condition === search.condition) &&
    [name, image, project].some((text) => text.toLowerCase().includes(wanted))
  return {
    project,
    folder: containers[0]?.folder ?? '',
    shown: containers.filter(isFound),
    up: containers.filter(({ isUp }) => isUp),
    down: containers.filter(({ isUp }) => !isUp),
  }
}

/**
 * Groups containers by project, in the order of their names, with the ones in no project
 * last. A group without anything to show is left out.
 *
 * @example groupContainers(overview.containers, { text: 'web', condition: 'running' })
 */
export function groupContainers(
  containers: readonly Container[],
  search: ContainerSearch,
): ContainerGroup[] {
  // Not Map.groupBy, which the webview of an older macOS does not have.
  const byProject = new Map<string, Container[]>()
  for (const container of containers) {
    const others = byProject.get(container.project) ?? []
    byProject.set(container.project, [...others, container])
  }
  const names = [...byProject.keys()].sort((a, b) => {
    if (!a || !b) return a ? -1 : 1
    return a.localeCompare(b)
  })
  return names
    .map((name) => groupOf(name, byProject.get(name) ?? [], search))
    .filter(({ shown }) => shown.length > 0)
}
