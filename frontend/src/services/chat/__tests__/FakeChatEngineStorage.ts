import type { ChatEngine } from '../../../types/chat/chatEngine'
import type { ChatEngineStorage } from '../chatEngineStorage'

/** Keeps the model and the effort in `saved`. */
export class FakeChatEngineStorage implements ChatEngineStorage {
  constructor(public saved: ChatEngine = { model: '', effort: '' }) {}

  load(): ChatEngine {
    return this.saved
  }

  save(engine: ChatEngine): void {
    this.saved = engine
  }
}
