import { type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import type { AuditService } from '../../services/audit/auditService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { AuditEntry, AuditHost } from '../../types/audit/audit'

/** State of the audit screen. */
export interface AuditLog {
  /** Newest first. */
  entries: ShallowRef<AuditEntry[]>
  hosts: ShallowRef<AuditHost[]>
  /** The host the entries are filtered by, empty for every host. */
  hostId: Ref<string>
  hasOlder: Ref<boolean>
  loading: Ref<boolean>
  failure: ShallowRef<CallFailure | null>
  /** Reads the newest entries and the hosts again. */
  reload(): Promise<void>
  showHost(hostId: string): Promise<void>
  loadOlder(): Promise<void>
}

/**
 * Pages through the audit log, reading the newest entries at once.
 *
 * @example const { entries, loadOlder } = useAuditLog(service)
 */
export function useAuditLog(service: AuditService): AuditLog {
  const entries = shallowRef<AuditEntry[]>([])
  const hosts = shallowRef<AuditHost[]>([])
  const hostId = ref('')
  const hasOlder = ref(false)
  const loading = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  // The answer to an earlier question must not replace that of a later one.
  let latest = 0

  async function read(before: number): Promise<void> {
    const question = ++latest
    loading.value = true
    failure.value = null
    try {
      const page = await service.listEntries(hostId.value, before)
      if (question !== latest) return
      entries.value = before ? [...entries.value, ...page.entries] : page.entries
      hasOlder.value = page.more
    } catch (error) {
      if (question === latest) failure.value = readCallFailure(error)
    }
    if (question === latest) loading.value = false
  }

  async function reload(): Promise<void> {
    const reading = read(0)
    try {
      hosts.value = await service.listHosts()
    } catch (error) {
      failure.value = readCallFailure(error)
    }
    await reading
  }

  async function showHost(chosen: string): Promise<void> {
    hostId.value = chosen
    entries.value = []
    hasOlder.value = false
    await read(0)
  }

  async function loadOlder(): Promise<void> {
    const oldest = entries.value.at(-1)
    if (oldest && !loading.value) await read(oldest.id)
  }

  void reload()
  return { entries, hosts, hostId, hasOlder, loading, failure, reload, showHost, loadOlder }
}
