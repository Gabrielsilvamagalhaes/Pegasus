import { expect, it } from 'vitest'
import {
  type AttachmentBindings,
  type AttachmentEventSource,
  createWailsAttachmentService,
  type ImageClipboard,
  type SentAttachmentOutcome,
} from '../wailsAttachmentService'

class FakeAttachmentBindings implements AttachmentBindings {
  outcome: SentAttachmentOutcome = { files: null, refusals: null }
  readonly calls: unknown[][] = []

  async ChooseAttachments(...sent: unknown[]) {
    return this.note('choose', sent)
  }
  async AttachPasted(...sent: unknown[]) {
    return this.note('paste', sent)
  }
  async AttachCopied(...sent: unknown[]) {
    return this.note('copied', sent)
  }
  async AttachDropped(...sent: unknown[]) {
    return this.note('drop', sent)
  }
  async RemoveAttachment(...sent: unknown[]) {
    this.note('remove', sent)
  }

  private note(name: string, sent: unknown[]): SentAttachmentOutcome {
    this.calls.push([name, ...sent])
    return this.outcome
  }
}

class FakeDropEvents implements AttachmentEventSource {
  listener: ((event: { data: string }) => void) | null = null

  On(_name: 'chat:files-dropped', listener: (event: { data: string }) => void) {
    this.listener = listener
    return () => {
      this.listener = null
    }
  }
}

it('passes every call to the backend, and reads a list that is missing as empty', async () => {
  const bindings = new FakeAttachmentBindings()
  const service = createWailsAttachmentService(bindings, new FakeDropEvents())
  const pasted = [{ name: 'a', data: 'YQ==' }]
  expect(await service.choose(['f1'])).toEqual({ files: [], refusals: [] })
  await service.attachPasted(pasted, [])
  await service.attachCopied(['f1'])
  await service.attachDropped('d1', ['f1'])
  await service.remove('f1')
  expect(bindings.calls).toEqual([
    ['choose', ['f1']],
    ['paste', pasted, []],
    ['copied', ['f1']],
    ['drop', 'd1', ['f1']],
    ['remove', 'f1'],
  ])
})

it('reads a kind and a reason that this version does not know', async () => {
  const bindings = new FakeAttachmentBindings()
  bindings.outcome = {
    files: [{ id: 'f1', name: 'a', kind: 'film', size: 1, preview: '' }],
    refusals: [{ name: 'b', reason: 'odd', size: 0 }],
  }
  const outcome = await createWailsAttachmentService(bindings, new FakeDropEvents()).choose([])
  expect(outcome).toMatchObject({ files: [{ kind: 'text' }], refusals: [{ reason: 'unusable' }] })
})

it('finds each image of the clipboard once, and none where it may not look', async () => {
  const png = new Blob(['png'], { type: 'image/png' })
  const shot = { types: ['text/html', 'image/png', 'image/bmp'], getType: async () => png }
  const clipboards = [
    { read: async () => [shot, { types: ['text/html'], getType: async () => png }] },
    { read: () => Promise.reject(new Error('not allowed')) },
    undefined,
  ] as unknown as ImageClipboard[]
  const found = clipboards.map((clipboard) =>
    createWailsAttachmentService(
      new FakeAttachmentBindings(),
      new FakeDropEvents(),
      clipboard,
    ).copiedImages(),
  )
  const [images, ...others] = await Promise.all(found)
  expect(images?.map(({ type, size }) => [type, size])).toEqual([['image/png', 3]])
  expect(others).toEqual([[], []])
})

it('tells of a drop until nobody listens', () => {
  const events = new FakeDropEvents()
  const heard: string[] = []
  const service = createWailsAttachmentService(new FakeAttachmentBindings(), events)
  const unsubscribe = service.onDropped((id) => heard.push(id))
  events.listener?.({ data: 'd1' })
  unsubscribe()
  expect([heard, events.listener]).toEqual([['d1'], null])
})
