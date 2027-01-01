import { noFile } from '../../../types/files/files'
import type { OpenFile } from '../../../types/files/openFile'

/** An open file before its text was read, with the changes a test needs. */
export function blankOpenFile(changes: Partial<OpenFile> = {}): OpenFile {
  return {
    id: 'f',
    tabId: 't',
    path: '/a',
    buffer: null,
    version: noFile,
    isChanged: false,
    isBusy: false,
    trouble: null,
    lockedBy: '',
    isRoots: false,
    creation: null,
    question: null,
    done: null,
    ...changes,
  }
}
