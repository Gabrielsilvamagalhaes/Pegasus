import type { ApprovalKindView } from '../approvalKinds'
import QueryRequestText from '../QueryRequestText.vue'

/** A query of a database. No answer to it is kept, so the answers stand in one row. */
export const databaseApproval: ApprovalKindView = {
  title: 'approval.database.title',
  body: QueryRequestText,
  isLong: true,
}
