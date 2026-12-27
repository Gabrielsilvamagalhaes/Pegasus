import type { Host } from '../../../types/hosts/host'

export function savedHosts(): Host[] {
  return [
    { id: 'a', name: 'db-1', address: '10.0.0.1', port: 22, user: 'root', tags: ['prod', 'db'] },
    { id: 'b', name: 'web-1', address: '10.0.0.2', port: 2222, user: 'deploy', tags: ['Prod'] },
  ]
}
