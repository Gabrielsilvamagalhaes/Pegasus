import { expect, test } from 'vitest'
import type { CommandMark } from '../../../../types/terminal/commandMark'
import { type PromptLine, TypedAhead } from '../typedAhead'

/** A line of a shell that echoes what a test tells it to. */
class FakePromptLine implements PromptLine {
  text = ''
  after = ''
  hasLeft = false
  private marked = 0

  markCursor(): void {
    this.marked = this.text.length
  }

  textSinceMark(): string | null {
    return this.hasLeft ? null : this.text.slice(this.marked)
  }

  isCursorAtEnd(): boolean {
    return !this.after
  }
}

const prompt: CommandMark = { offset: 0, kind: 'prompt', exitCode: 0, directory: '/' }

/** At a prompt of a server whose echo takes `delay`, which one key has shown already. */
function typingFixture(delay = 200) {
  const line = new FakePromptLine()
  const typing = new TypedAhead(line)
  let now = 1000
  const type = (text: string) => typing.type(text, now)
  const echo = (text: string) => {
    now += delay
    line.text += text
    typing.receive(now)
  }
  typing.note(prompt)
  type('l')
  echo('l')
  return { line, typing, type, echo, wait: (time: number) => (now += time) }
}

test('tells what was typed until its echo comes', () => {
  const { typing, type, echo } = typingFixture()
  type('s')
  type(' ')
  type('-a')
  expect(typing.unechoed).toBe('s -a')
  echo('s ')
  expect(typing.unechoed).toBe('-a')
  echo('-a')
  expect(typing.unechoed).toBe('')
})

test('tells nothing when the echo comes at once', () => {
  const { typing, type } = typingFixture(5)
  type('s')
  expect(typing.unechoed).toBe('')
})

test('tells nothing between Enter and the next prompt, where a password may be asked', () => {
  const { typing, type } = typingFixture()
  type('s')
  type('\r')
  type('hunter2')
  expect(typing.unechoed).toBe('')
  typing.note({ offset: 0, kind: 'line_started' })
  type('hunter2')
  expect(typing.unechoed).toBe('')
  typing.note(prompt)
  type('i')
  expect(typing.unechoed).toBe('i')
})

test('tells nothing without the marks of a prompt', () => {
  const typing = new TypedAhead(new FakePromptLine())
  typing.type('x', 0)
  expect(typing.unechoed).toBe('')
})

test('gives up until the next prompt when the echo is another one', () => {
  const { typing, type, echo } = typingFixture()
  type('s')
  echo('*')
  type('t')
  expect(typing.unechoed).toBe('')
})

test('gives up when the cursor goes to another line', () => {
  const { line, typing, type, echo } = typingFixture()
  type('s')
  line.hasLeft = true
  echo('')
  expect(typing.unechoed).toBe('')
})

test.each(['\x7f', '\t'])('waits for the line after %j and goes on', (key) => {
  const { typing, type, wait } = typingFixture()
  type('s')
  type(key)
  type('t')
  expect(typing.unechoed).toBe('')
  wait(401)
  type('u')
  expect(typing.unechoed).toBe('u')
})

test.each(['\x1b[D', '\x12', '\x1b[200~ls\x1b[201~', 'é'])('leaves %j to the shell', (keys) => {
  const { typing, type } = typingFixture()
  type(keys)
  type('t')
  expect(typing.unechoed).toBe('')
})

test('is not disturbed by what the terminal answers by itself', () => {
  const { typing, type } = typingFixture()
  for (const reply of ['\x1b[12;4R', '\x1b[?1;2c', '\x1b[I']) type(reply)
  type('s')
  expect(typing.unechoed).toBe('s')
})

test('does not type into the middle of a line', () => {
  const { line, typing, type } = typingFixture()
  line.after = 'rest'
  type('s')
  expect(typing.unechoed).toBe('')
})

test('forgets what had no echo when the session is lost', () => {
  const { typing, type } = typingFixture()
  type('s')
  expect(typing.unechoed).toBe('s')
  typing.noteLoss()
  expect(typing.unechoed).toBe('')
  type('x')
  expect(typing.unechoed).toBe('')
})
