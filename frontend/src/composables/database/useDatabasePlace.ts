import { useI18n } from 'vue-i18n'
import { useHostStore } from '../../stores/hosts/useHostStore'
import type { DatabaseConnection } from '../../types/database/connection'

/** The words for where a database is. */
export interface DatabasePlace {
  /** Under the name of a connection: "MySQL on db-primary". */
  detailOf(connection: DatabaseConnection): string
  /** The server it goes through, or the address of a direct one. */
  serverOf(connection: DatabaseConnection): string
}

/**
 * Says where the database of a connection is.
 *
 * @example const { detailOf } = useDatabasePlace(); detailOf(connection)
 */
export function useDatabasePlace(): DatabasePlace {
  const { t } = useI18n()
  const hosts = useHostStore()
  const hostName = (id: string) => hosts.hosts.find((host) => host.id === id)?.name ?? ''
  return {
    detailOf: ({ reach, hostId }) => {
      if (reach === 'direct') return t('database.place.direct')
      const server = hostName(hostId)
      return server ? t('database.place.server', { server }) : t('database.place.noServer')
    },
    serverOf: ({ reach, hostId, address }) =>
      reach === 'direct' ? address : hostName(hostId) || address,
  }
}
