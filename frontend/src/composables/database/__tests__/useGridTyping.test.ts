import { describe, expect, it } from 'vitest'
import { useGridTyping } from '../useGridTyping'

const place = { row: 'a', column: 0 }

function typedOver(before: string) {
  const written: string[] = []
  const typing = useGridTyping((_, text) => written.push(text))
  typing.start(place, before)
  return { typing, written }
}

describe('useGridTyping', () => {
  it('hands over a new text once', () => {
    const { typing, written } = typedOver('old')

    typing.keep('new')
    typing.keep('late')

    expect(written).toEqual(['new'])
    expect(typing.current.value).toBeNull()
  })

  it('writes nothing for the same text, or after Escape', () => {
    const { typing, written } = typedOver('one\r\ntwo')

    typing.keep('one\ntwo')
    typing.start(place, 'old')
    typing.cancel()

    expect(written).toEqual([])
    expect(typing.current.value).toBeNull()
  })

  it('keeps the line ends that the value had', () => {
    const { typing, written } = typedOver('one\r\ntwo')

    typing.keep('one\nthree')

    expect(written).toEqual(['one\r\nthree'])
  })
})
