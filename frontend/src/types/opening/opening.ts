/**
 * What the window shows while it loads, kept in `data-opening` of the root for
 * styles/opening.css. `wing`: the logo opens. `calm` and `off`: nothing yet, and `calm`
 * fades the window in. `arriving`: the logo flies to the header while the window comes.
 * Without one the window is open.
 */
export type OpeningPhase = 'wing' | 'calm' | 'off' | 'arriving'

/** How long loading takes, kept in `data-opening-load`. Without one it goes as it should. */
export type OpeningDelay = 'slow' | 'failed'
