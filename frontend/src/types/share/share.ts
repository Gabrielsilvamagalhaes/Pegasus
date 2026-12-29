/**
 * Whether agents can use a tab of the user: session.TabAccess in Go. `out_of_reach` is
 * one that no agent could get anyway, so there is nothing to choose.
 */
export type TabAccess = 'open' | 'private' | 'out_of_reach'
