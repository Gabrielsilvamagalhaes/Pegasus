import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { defineComponent } from 'vue'
import { createTranslations } from '../../../locales/createTranslations'
import { systemdUnit } from '../../../services/systemd/__tests__/FakeSystemdService'
import type { SystemdUnit } from '../../../types/systemd/systemd'
import { useServiceLine } from '../useServiceLine'

function lineOf(...call: Parameters<ReturnType<typeof useServiceLine>>): string {
  let line = ''
  const reader = defineComponent({
    setup: () => {
      line = useServiceLine()(...call)
      return () => null
    },
  })
  mount(reader, { global: { plugins: [createTranslations()] } })
  return line
}

test.each<[Partial<SystemdUnit>, string]>([
  [{ secondsAgo: 1 }, 'Running for 1 second'],
  [{ state: 'stopped', secondsAgo: 0 }, 'Stopped 1 second ago'],
  [{ secondsAgo: 59 }, 'Running for 59 seconds'],
  [{ secondsAgo: 60 }, 'Running for 1 minute'],
  [{ secondsAgo: 6 * 86_400 + 5, memoryBytes: 212 * 1024 ** 2 }, 'Running for 6 days, 212 MB'],
  [{ memoryBytes: 1.5 * 1024 ** 3 }, 'Running for 2 hours, 1.5 GB'],
  [{ memoryBytes: 9 }, 'Running for 2 hours, 1 MB'],
  [{ secondsAgo: -1 }, 'Running'],
  [{ state: 'stopped', secondsAgo: -1 }, 'Stopped'],
  [{ state: 'stopped', memoryBytes: 9 }, 'Stopped 2 hours ago'],
  [{ state: 'failed', secondsAgo: 240, tries: 5 }, 'Failed 4 minutes ago, after 5 tries'],
  [{ state: 'failed', tries: 1 }, 'Failed 2 hours ago'],
  [{ state: 'retrying', tries: 3 }, 'Keeps failing, systemd tries it again'],
  [{ state: 'done' }, 'Done, ran 2 hours ago'],
])('says how a service is: %o', (over, line) => {
  expect(lineOf(systemdUnit('a', over))).toBe(line)
})

test('what happens now comes before what it was', () => {
  const crash = { action: 'restart', seconds: 2 } as const
  expect(lineOf(systemdUnit('a'), 'stop', crash)).toBe('Stopping…')
  expect(lineOf(systemdUnit('a'), undefined, crash)).toBe('Failed 2 seconds after the restart')
})
