import { type ComputedRef, computed, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { HostImportService } from '../../services/hostimport/hostImportService'
import type { ImportableHost, ImportableHosts } from '../../types/hostimport/importableHost'

/** What the SSH config offers, and what the user picked of it. */
export interface HostImportChoice {
  /** Null until the file was read. */
  offer: ShallowRef<ImportableHosts | null>
  /** The names of the picked hosts. */
  picked: Ref<Set<string>>
  busy: Ref<boolean>
  failure: ShallowRef<CallFailure | null>
  /** Whether every host that can be saved is picked. */
  allPicked: ComputedRef<boolean>
  read(): Promise<void>
  toggle(name: string): void
  toggleAll(): void
  /** Resolves to whether the picked hosts were saved. */
  save(): Promise<boolean>
}

/**
 * Reports whether a host can be saved. One that is saved already would only be
 * there twice.
 *
 * @example hosts.filter(isImportable)
 */
export function isImportable(host: ImportableHost): boolean {
  return !host.savedAs && !host.problem
}

/**
 * Reads the hosts of the SSH config and saves the picked ones. All that Pegasus
 * can reach are picked at first, so one behind a proxy is not.
 *
 * @example const { offer, picked, read, save } = useHostImport(service); await read()
 */
export function useHostImport(service: HostImportService): HostImportChoice {
  const offer = shallowRef<ImportableHosts | null>(null)
  const picked = ref(new Set<string>())
  const busy = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  const importable = computed(() => (offer.value?.hosts ?? []).filter(isImportable))
  const allPicked = computed(() => importable.value.every(({ name }) => picked.value.has(name)))

  async function attempt(call: () => Promise<void>): Promise<boolean> {
    busy.value = true
    failure.value = null
    try {
      await call()
      return true
    } catch (error) {
      failure.value = readCallFailure(error)
      return false
    } finally {
      busy.value = false
    }
  }

  async function read(): Promise<void> {
    offer.value = null
    picked.value = new Set()
    await attempt(async () => {
      offer.value = await service.read()
      const reachable = importable.value.filter(({ proxy }) => !proxy)
      picked.value = new Set(reachable.map(({ name }) => name))
    })
  }

  return {
    offer,
    picked,
    busy,
    failure,
    allPicked,
    read,
    toggle: (name) => {
      if (!picked.value.delete(name)) picked.value.add(name)
    },
    toggleAll: () => {
      picked.value = new Set(allPicked.value ? [] : importable.value.map(({ name }) => name))
    },
    save: () =>
      attempt(() => service.save(importable.value.filter(({ name }) => picked.value.has(name)))),
  }
}
