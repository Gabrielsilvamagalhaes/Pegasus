import { expect, test } from 'vitest'
import { programFeature } from '../programFeature'

test.each([
  ['docker-shell', 'docker'],
  ['docker-logs', 'docker'],
  ['service-logs', 'systemd'],
] as const)('the words for %s are those of %s', (kind, feature) => {
  expect(programFeature({ kind, name: 'redis' })).toBe(feature)
})
