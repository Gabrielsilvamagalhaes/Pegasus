import { expect, test } from 'vitest'
import type { ApprovalPart } from '../../../types/approval/approval'
import { readInputQuestion, typedParts } from '../inputQuestion'

const plain = (text: string): ApprovalPart => ({ text, escaped: false })
const escaped = (text: string): ApprovalPart => ({ text, escaped: true })

/** As the backend sends it: every line end comes with the escape that shows it. */
const lines = (...texts: string[]): ApprovalPart[] =>
  texts.flatMap((text, index) =>
    index === 0 ? [plain(text)] : [escaped('\\n'), plain(`\n${text}`)],
  )
const textOf = (parts: ApprovalPart[] | undefined) => parts?.map(({ text }) => text).join('')

test('reads the input, the command and the screen', () => {
  const question = readInputQuestion(
    lines('first', 'y', 'enter', '2', 'for x', 'do', '0', 'one', 'Continue? '),
  )
  expect(question).toMatchObject({ isRepeated: false, text: [plain('y')], keys: ['enter'] })
  expect(textOf(question?.command)).toBe('for x\ndo')
  expect(question?.marked).toEqual([])
  expect(textOf(question?.screen)).toBe('one\nContinue? ')
})

test('reads keys without text, and a screen that changed', () => {
  const question = readInputQuestion(lines('repeated', '', 'down down enter', '1', 'menu', '0', ''))
  expect(question).toMatchObject({ isRepeated: true, text: [], keys: ['down', 'down', 'enter'] })
  expect(textOf(question?.screen)).toBe('')
})

test('reads what is marked on the screen', () => {
  const question = readInputQuestion(
    lines('first', '', 'enter', '1', 'menu', '2', '[Yes]', '0', '[No] [Yes]', '0'),
  )
  expect(question?.marked.map(textOf)).toEqual(['[Yes]', '0'])
  expect(textOf(question?.screen)).toBe('[No] [Yes]\n0')
})

test('no text can pass for another field', () => {
  const question = readInputQuestion(lines('first', 'y\\nescape', '', '1', 'cat', '0', 'x'))
  expect(question).toMatchObject({ text: [plain('y\\nescape')], keys: [] })
})

test('gives up on what it does not know', () => {
  for (const wrong of [
    lines('later', 'y', 'enter', '1', 'a', '0', 'b'),
    lines('first', 'y', 'f11', '1', 'a', '0', 'b'),
    lines('first', 'y', 'enter', 'x', 'a', '0', 'b'),
    lines('first', 'y', 'enter', '0', '0', 'b'),
    lines('first', 'y', 'enter', '2', 'a', 'b'),
    lines('first', 'y', 'enter', '1', 'a', 'b'),
    lines('first', 'y', 'enter', '1', 'a', '1', 'b'),
    lines('first', 'y', 'enter', '1', 'a', '', 'b'),
    lines('first', 'y', 'enter', '1', 'a', '-1', 'b'),
    lines('first', 'y', 'enter', '1', 'a'),
    lines('first', 'y'),
  ]) {
    expect(readInputQuestion(wrong)).toBeNull()
  }
})

test('shows the keys marked, in their order, and a line for each Enter', () => {
  const question = readInputQuestion(
    lines('first', '[enter]', 'enter up enter', '1', 'a', '0', 'b'),
  )
  if (!question) throw new Error('missing question; expected one that can be read')
  expect(typedParts(question, (key) => `[${key}]`)).toEqual([
    plain('[enter]'),
    escaped('[enter]'),
    plain('\n'),
    escaped('[up]'),
    escaped('[enter]'),
  ])
})
