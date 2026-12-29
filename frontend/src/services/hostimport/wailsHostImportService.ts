import type { HostImport, ImportableHost } from '../../types/hostimport/importableHost'
import type { CallFailure } from '../callFailure'
import type { HostImportService } from './hostImportService'

/** An ImportableHost as Wails sends it: enums are plain text and a Go slice or map may be null. */
export type BoundImportableHost = Omit<ImportableHost, 'tags' | 'authentication' | 'problem'> & {
  tags: string[] | null
  authentication: { method: string; keyPath: string }
  problem: {
    code: string
    detail: string
    params?: { [name: string]: string | undefined } | null
  } | null
}

/** A HostImport as the generated function takes it. */
type BoundImport = Omit<HostImport, 'tags' | 'authentication'> & {
  tags: string[] | null
  authentication: { method: string; keyPath: string }
}

/** The functions of HostImportService in internal/app. */
export interface HostImportBindings {
  ListImportableHosts(): PromiseLike<{ path: string; hosts: BoundImportableHost[] | null }>
  // The method of a BoundImport is a plain string, as in KeyAuthBindings.
  ImportHosts(picked: BoundImport[] | null): PromiseLike<unknown>
}

function toFailure(problem: NonNullable<BoundImportableHost['problem']>): CallFailure {
  const params: Record<string, string> = {}
  for (const [name, value] of Object.entries(problem.params ?? {})) params[name] = value ?? ''
  return { code: problem.code, detail: problem.detail, params }
}

function toImportable(bound: BoundImportableHost): ImportableHost {
  const { method, keyPath } = bound.authentication
  return {
    ...bound,
    tags: bound.tags ?? [],
    authentication: { method: method === 'key' ? 'key' : 'password', keyPath },
    problem: bound.problem && toFailure(bound.problem),
  }
}

/** Leaves out what only the list needs. */
function toImport({ name, address, port, user, tags, authentication }: HostImport): HostImport {
  return { name, address, port, user, tags, authentication }
}

/**
 * Creates the HostImportService that talks to the Go backend.
 *
 * @example createWailsHostImportService(hostImportBindings)
 */
export function createWailsHostImportService(bindings: HostImportBindings): HostImportService {
  return {
    read: async () => {
      const { path, hosts } = await bindings.ListImportableHosts()
      return { path, hosts: (hosts ?? []).map(toImportable) }
    },
    save: async (picked) => {
      await bindings.ImportHosts(picked.map(toImport))
    },
  }
}
