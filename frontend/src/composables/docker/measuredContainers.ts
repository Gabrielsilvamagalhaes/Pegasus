import type { ContainerUsage, DockerUsage, SharedResources } from '../../types/docker/docker'

/** From this share of its own limit the memory of a container is almost full. */
const almostFull = 0.9

/** What a container uses, with what it shares. */
export interface MeasuredContainer extends ContainerUsage {
  server: SharedResources
}

/**
 * Finds what a container uses by its ID.
 *
 * @example measuredContainers(usage).get(container.id)?.cpu
 */
export function measuredContainers(usage: DockerUsage | null): Map<string, MeasuredContainer> {
  if (!usage) return new Map()
  const { containers, ...server } = usage
  return new Map(containers.map((container) => [container.id, { ...container, server }]))
}

/**
 * How much of the memory it may use a container has, from 0 to 1. Without a limit of its own
 * that is the memory of the server.
 *
 * @example containerMemoryShare(measured) // 0.31
 */
export function containerMemoryShare({ memory, limit, server }: MeasuredContainer): number {
  return Math.min(1, memory / (limit || server.memory))
}

/**
 * Whether a container has nearly all of its own limit, where the server may kill it.
 *
 * @example isMemoryAlmostFull(measured)
 */
export function isMemoryAlmostFull(container: MeasuredContainer): boolean {
  return container.limit > 0 && containerMemoryShare(container) >= almostFull
}
