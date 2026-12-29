import { expect, test } from 'vitest'
import { looksLikePrompt } from '../promptText'

test.each([
  'app@web:~$ ',
  'root@4f1c:/# ',
  '/ # ',
  '# ',
  'sh-5.1$ ',
  'web% ',
  'web:~ % ',
  'app@web ~> ',
  '~/site ❯ ',
  '➜  site ',
  '➜  site git:(main) ✗ ',
])('%j looks like a prompt', (text) => {
  expect(looksLikePrompt(text)).toBe(true)
})

test.each([
  '',
  '> ',
  'mysql> ',
  'heredoc> ',
  '[sudo] password for app: ',
  'Continue? [Y/n] ',
  'Downloading 45%',
  'Downloading 45 % ',
  '######## ',
  'app@web:~$ ls',
])('%j does not', (text) => {
  expect(looksLikePrompt(text)).toBe(false)
})
