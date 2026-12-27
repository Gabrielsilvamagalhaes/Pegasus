import TransferApproval from '../../transfer/TransferApproval.vue'
import type { ApprovalKindView } from '../approvalKinds'

/** A file to copy, with both paths, the size and what is overwritten. */
export const transferApproval: ApprovalKindView = {
  title: 'transfer.title',
  body: TransferApproval,
}
