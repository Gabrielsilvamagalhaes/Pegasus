import { defineStore } from 'pinia'
import { computed, type Ref, ref, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { HostService } from '../../services/hosts/hostService'
import type { Host, HostDetails, HostId, HostTag } from '../../types/hosts/host'

/** The host being edited, where `host: null` is a new one. */
export interface HostEditing {
  host: Host | null
}

function matches(host: Host, name: string, tag: HostTag): boolean {
  const hasName = host.name.toLowerCase().includes(name.trim().toLowerCase())
  const hasTag = !tag || host.tags.some((own) => own.toLowerCase() === tag.toLowerCase())
  return hasName && hasTag
}

/** One entry per tag, compared without case as the backend does. */
function distinctTags(hosts: readonly Host[]): HostTag[] {
  const byLowerCase = new Map<string, HostTag>()
  for (const tag of hosts.flatMap((host) => host.tags)) byLowerCase.set(tag.toLowerCase(), tag)
  return [...byLowerCase.values()].sort((a, b) => a.localeCompare(b))
}

function useHostFilters(hosts: Readonly<Ref<Host[]>>) {
  const nameFilter = ref('')
  const tagFilter = ref<HostTag>('')
  const allTags = computed(() => distinctTags(hosts.value))
  const visibleHosts = computed(() =>
    hosts.value.filter((host) => matches(host, nameFilter.value, tagFilter.value)),
  )
  /** A tag nobody has any more must not keep the list empty. */
  function dropStaleTag(): void {
    const wanted = tagFilter.value.toLowerCase()
    if (!allTags.value.some((tag) => tag.toLowerCase() === wanted)) tagFilter.value = ''
  }
  return { nameFilter, tagFilter, allTags, visibleHosts, dropStaleTag }
}

/** What the user picked in the list: one host to edit, one to connect to. */
function useHostSelection() {
  const editing = shallowRef<HostEditing | null>(null)
  const requested = shallowRef<Host | null>(null)
  function openEditor(host: Host | null): void {
    editing.value = { host }
  }
  function closeEditor(): void {
    editing.value = null
  }
  function requestConnect(host: Host): void {
    requested.value = host
  }
  function dismissRequest(): void {
    requested.value = null
  }
  /** Keeps the selection in step with a host that changed, or was deleted. */
  function refreshSelection(id: HostId, saved: Host | null): void {
    if (requested.value?.id === id) requested.value = saved
    if (!saved && editing.value?.host?.id === id) editing.value = null
  }
  return {
    editing,
    requested,
    openEditor,
    closeEditor,
    requestConnect,
    dismissRequest,
    refreshSelection,
  }
}

/**
 * The saved hosts, their filters and what the user picked. Actions take the
 * service, so nothing here reaches the backend on its own.
 *
 * @example const store = useHostStore(); await store.load(service)
 */
export const useHostStore = defineStore('hosts', () => {
  const hosts = shallowRef<Host[]>([])
  const failure = shallowRef<CallFailure | null>(null)
  const filters = useHostFilters(hosts)
  const selection = useHostSelection()

  async function load(service: HostService): Promise<void> {
    failure.value = null
    try {
      hosts.value = await service.list()
      filters.dropStaleTag()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }

  /** Creates when `id` is null. Rejects so the form can show why. */
  async function save(
    service: HostService,
    id: HostId | null,
    details: HostDetails,
  ): Promise<Host> {
    const saved = id ? await service.update(id, details) : await service.create(details)
    selection.refreshSelection(saved.id, saved)
    await load(service)
    return saved
  }

  async function remove(service: HostService, id: HostId): Promise<void> {
    try {
      await service.delete(id)
      selection.refreshSelection(id, null)
      await load(service)
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }

  return { hosts, failure, ...filters, ...selection, load, save, remove }
})
