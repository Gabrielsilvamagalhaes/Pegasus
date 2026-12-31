import FolderApproval from '../../transfer/FolderApproval.vue'
import type { ApprovalKindView } from '../approvalKinds'

/** A folder to copy, with both paths and every file that it replaces, adds or leaves out. */
export const folderApproval: ApprovalKindView = {
  title: 'transfer.folder.title',
  body: FolderApproval,
  isLong: true,
}
