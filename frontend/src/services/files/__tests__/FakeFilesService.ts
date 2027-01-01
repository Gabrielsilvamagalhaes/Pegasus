import type {
  FileCopy,
  FileEntry,
  FolderListing,
  OpenedText,
  UploadOffer,
} from '../../../types/files/files'
import { noFile } from '../../../types/files/files'
import type { Unsubscribe } from '../../terminal/terminalService'
import { childPath, folderOf, isWithin, movedPath, nameOf } from '../filePath'
import type { FilesService } from '../filesService'

/** An error as the backend rejects a call with. */
export function filesError(code: string, params: Record<string, string> = {}): Error {
  return new Error(code, { cause: { code: `files.${code}`, detail: code, params } })
}

/** A copy that runs, with the changes a test needs. */
export function fileCopy(changes: Partial<FileCopy> = {}): FileCopy {
  return {
    id: 'copy-1',
    sessionId: 'a',
    direction: 'upload',
    state: 'running',
    folder: '/srv',
    name: 'app.conf',
    done: 0,
    total: 1,
    bytes: 512,
    size: 2048,
    failure: null,
    ...changes,
  }
}

/** `lockedBy` names the other user that alone may write it. */
type FakeNode = Omit<FileEntry, 'name'> & { text: string; lockedBy: string }

const ofUser = { isLink: false, isClosed: false, lockedBy: '' }
const folderNode: FakeNode = { ...ofUser, kind: 'folder', size: 0, text: '' }

/**
 * A server in memory. A path ending in / is a folder. `failures` rejects the call of that
 * name, and `listings` changes what a folder says about itself.
 */
export class FakeFilesService implements FilesService {
  failures: Partial<Record<keyof FilesService, Error>> = {}
  listings: Record<string, Partial<FolderListing>> = {}
  /** What the next choice of files to upload is. */
  offer: UploadOffer = { id: '', names: [], taken: [] }
  /** What sudo asks for, empty when it asks for nothing. */
  sudoPassword = ''
  calls: string[] = []
  private nodes = new Map<string, FakeNode>([['/', folderNode]])
  private listeners = new Set<(copy: FileCopy) => void>()

  constructor(
    contents: Record<string, string> = {},
    private readonly home = '/srv',
  ) {
    this.put(`${home}/`)
    for (const [path, text] of Object.entries(contents)) this.put(path, text)
  }

  /** Writes a file, or a folder, as somebody else on the server. */
  put(path: string, text = '', changes: Partial<FakeNode> = {}): void {
    const isFolder = path.endsWith('/')
    const real = isFolder ? path.slice(0, -1) : path
    if (real && !this.nodes.has(folderOf(real))) this.put(`${folderOf(real)}/`)
    const file: FakeNode = { ...ofUser, kind: 'file', size: text.length, text }
    this.nodes.set(real || '/', { ...(isFolder ? folderNode : file), ...changes })
  }

  textOf(path: string): string | undefined {
    return this.nodes.get(path)?.text
  }

  remove(path: string): void {
    for (const known of [...this.nodes.keys()]) if (isWithin(known, path)) this.nodes.delete(known)
  }

  async listFolder(id: string, path: string): Promise<FolderListing> {
    this.note('listFolder', id, path)
    if (path) this.readable(path)
    return this.listingOf(path || this.home)
  }

  async listFolderAsRoot(id: string, path: string, password: string): Promise<FolderListing> {
    this.note('listFolderAsRoot', id, path)
    this.passSudo(password)
    return this.listingOf(path)
  }

  private listingOf(folder: string): FolderListing {
    if (this.find(folder).kind !== 'folder') throw filesError('not_a_folder', { path: folder })
    const paths = [...this.nodes.keys()].filter((known) => known !== '/')
    const entries = paths
      .filter((known) => folderOf(known) === folder)
      .map((known) => ({ ...this.find(known), name: nameOf(known) }))
    return { path: folder, entries, isCut: false, unlisted: 0, ...this.listings[folder] }
  }

  async openFile(id: string, path: string): Promise<OpenedText> {
    this.note('openFile', id, path)
    this.readable(path)
    return this.openedAt(path)
  }

  async openFileAsRoot(id: string, path: string, password: string): Promise<OpenedText> {
    this.note('openFileAsRoot', id, path)
    this.passSudo(password)
    return this.openedAt(path)
  }

  private openedAt(path: string): OpenedText {
    const { text, lockedBy } = this.find(path)
    return { path, text, lockedBy, version: this.versionOf(path) }
  }

  async saveFile(id: string, path: string, text: string, expected: string): Promise<string> {
    this.note('saveFile', id, path)
    const owner = this.nodes.get(path)?.lockedBy
    if (owner) throw filesError('not_writable', { path, owner })
    return this.replace(path, text, expected)
  }

  async saveFileAsRoot(
    id: string,
    path: string,
    text: string,
    expected: string,
    password: string,
  ): Promise<string> {
    this.note('saveFileAsRoot', id, path)
    this.passSudo(password)
    return this.replace(path, text, expected)
  }

  private replace(path: string, text: string, expected: string): string {
    const version = this.versionOf(path)
    if (version !== expected) throw filesError('changed', { path, version })
    const { lockedBy = 'root', isClosed = false } = this.nodes.get(path) ?? {}
    this.put(path, text, { lockedBy, isClosed })
    return this.versionOf(path)
  }

  async saveNewFileAsRoot(
    id: string,
    path: string,
    text: string,
    password: string,
  ): Promise<string> {
    this.note('saveNewFileAsRoot', id, path)
    this.passSudo(password)
    this.addNew(path, text, { lockedBy: 'root' })
    return this.versionOf(path)
  }

  async saveNewFile(id: string, path: string, text: string): Promise<string> {
    this.note('saveNewFile', id, path)
    this.addNew(path, text)
    return this.versionOf(path)
  }

  async createFile(id: string, folder: string, name: string): Promise<string> {
    this.note('createFile', id, folder, name)
    this.writable(folder)
    return this.addNew(childPath(folder, name))
  }

  async createFolder(id: string, folder: string, name: string): Promise<string> {
    this.note('createFolder', id, folder, name)
    return this.addNew(`${childPath(folder, name)}/`)
  }

  async renameEntry(id: string, path: string, name: string): Promise<string> {
    this.note('renameEntry', id, path, name)
    const renamed = childPath(folderOf(path), name)
    if (this.nodes.has(renamed)) throw filesError('exists', { path: renamed })
    const moved = [...this.nodes].map(([known, node]) => [movedPath(known, path, renamed), node])
    this.nodes = new Map(moved as [string, FakeNode][])
    return renamed
  }

  async deleteEntry(
    id: string,
    path: string,
    withContent: boolean,
    _signal: AbortSignal,
  ): Promise<void> {
    this.note('deleteEntry', id, path, withContent)
    const isEmpty = ![...this.nodes.keys()].some((known) => known !== path && isWithin(known, path))
    if (!isEmpty && !withContent) throw filesError('not_empty', { path })
    this.remove(path)
  }

  async chooseUploads(id: string, folder: string): Promise<UploadOffer> {
    this.note('chooseUploads', id, folder)
    return this.offer
  }

  downloadFile = async (id: string, path: string) => this.note('downloadFile', id, path)
  startUpload = async (offer: string, replaces: boolean) =>
    this.note('startUpload', offer, replaces)
  dropUpload = async (offer: string) => this.note('dropUpload', offer)
  cancelCopy = async (copyId: string) => this.note('cancelCopy', copyId)
  goToFolder = async (id: string, folder: string) => this.note('goToFolder', id, folder)

  onCopyChanged(listener: (copy: FileCopy) => void): Unsubscribe {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  /** Plays the news about an upload or a download. */
  copy(copy: FileCopy): void {
    for (const listener of this.listeners) listener(copy)
  }

  private note(call: keyof FilesService, ...args: (string | boolean)[]): void {
    this.calls.push([call, ...args].join(' '))
    const failure = this.failures[call]
    if (failure) throw failure
  }

  private readable(path: string): void {
    const { isClosed, lockedBy: owner } = this.find(path)
    if (isClosed) throw filesError('no_permission', { path, owner })
  }

  private writable(folder: string): void {
    const { lockedBy: owner } = this.find(folder)
    if (owner) throw filesError('no_permission', { path: folder, owner })
  }

  private passSudo(password: string): void {
    if (password === this.sudoPassword) return
    throw filesError(password ? 'sudo_refused' : 'sudo_password_needed')
  }

  private find(path: string): FakeNode {
    const node = this.nodes.get(path)
    if (!node) throw filesError('not_found', { path })
    return node
  }

  private versionOf(path: string): string {
    return this.nodes.has(path) ? `version of ${this.find(path).text}` : noFile
  }

  private addNew(path: string, text = '', changes: Partial<FakeNode> = {}): string {
    const real = path.replace(/\/$/, '')
    if (this.nodes.has(real)) throw filesError('exists', { path: real })
    // put() also adds the folders on the way, as the server does.
    this.put(path, text, changes)
    return real
  }
}
