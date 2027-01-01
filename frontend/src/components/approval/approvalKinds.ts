import type { Component } from 'vue'
import type { ApprovalKind, ApprovalRequest } from '../../types/approval/approval'
import { commandApproval } from './kinds/commandApproval'
import { databaseApproval } from './kinds/databaseApproval'
import { editApproval } from './kinds/editApproval'
import { folderApproval } from './kinds/folderApproval'
import { inputApproval } from './kinds/inputApproval'
import { sudoApproval } from './kinds/sudoApproval'
import { transferApproval } from './kinds/transferApproval'

/**
 * Shows what is asked. It gets the `request` and whether it is `shown`, and emits
 * `read` with whether the user had all of it in view: until then nothing can be
 * approved. For a request that `hasScreen` it also emits `version`, which tells of which
 * screen that was.
 */
export type ApprovalBody = Component<{ request: ApprovalRequest; shown: boolean }>

/** How the requests of one kind are shown. */
export interface ApprovalKindView {
  /** The i18n key of the title. */
  title: string
  body: ApprovalBody
  /** Whether it needs the room, so that the answers stand in one row below it. */
  isLong?: boolean
}

/**
 * Every kind of request the prompt can show. A feature adds one file in `kinds/`
 * and one line here (docs/adr/0001). The backend decides which kinds can be
 * allowed for good.
 *
 * @example input: inputApproval,
 */
export const approvalKindViews: Readonly<Partial<Record<ApprovalKind, ApprovalKindView>>> = {
  command: commandApproval,
  transfer: transferApproval,
  folder: folderApproval,
  edit: editApproval,
  sudo: sudoApproval,
  input: inputApproval,
  database: databaseApproval,
}

/**
 * How to show a kind, or null for one this window does not know. The object also
 * answers for the names it inherits, such as "constructor", which are no kinds.
 *
 * @example const view = viewOfKind(request.kind)
 */
export function viewOfKind(kind: ApprovalKind): ApprovalKindView | null {
  return Object.hasOwn(approvalKindViews, kind) ? (approvalKindViews[kind] ?? null) : null
}
