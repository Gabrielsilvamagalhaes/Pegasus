import { expect, it } from 'vitest'
import { chatSkill } from '../../../services/chat/__tests__/FakeChatService'
import { matchingSkills } from '../matchingSkills'

const skills = [
  chatSkill('incident', { description: 'Look at the disk first' }),
  chatSkill('Disk-check', { description: 'Free space' }),
  chatSkill('ops:deploy'),
]

it.each([
  ['', ['incident', 'Disk-check', 'ops:deploy']],
  ['disk', ['Disk-check', 'incident']],
  ['DEP', ['ops:deploy']],
  ['k', ['Disk-check']],
  ['var', []],
])('finds for "%s" the names first and then the descriptions', (typed, names) => {
  expect(matchingSkills(skills, typed).map(({ name }) => name)).toEqual(names)
})
