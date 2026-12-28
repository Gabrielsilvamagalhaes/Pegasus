import type { Component } from 'vue'
import type { SessionTab } from '../../types/tabs/tab'
import AgentTabMark from '../agenttab/AgentTabMark.vue'
import ApprovalLayer from '../approval/ApprovalLayer.vue'
import ApprovalMark from '../approval/ApprovalMark.vue'
import CommandStatusMark from '../commandstatus/CommandStatusMark.vue'
import DisconnectedMark from '../reconnect/DisconnectedMark.vue'
import ReconnectOverlay from '../reconnect/ReconnectOverlay.vue'
import ShareMark from '../share/ShareMark.vue'
import ShareOffer from '../share/ShareOffer.vue'
import SudoPromptLayer from '../sudo/SudoPromptLayer.vue'
import TakeoverLayer from '../takeover/TakeoverLayer.vue'

/** A component told which tab it belongs to by its `tab` prop. */
export type TabExtension = Component<{ tab: SessionTab }>

/**
 * Marks shown in a tab next to its title. A feature adds one line here. A symbol that
 * says what the tab is takes the place before the title with `order: -1`.
 *
 * @example DisconnectedMark,
 */
export const tabDecorationEntries: readonly TabExtension[] = [
  DisconnectedMark,
  AgentTabMark,
  ShareMark,
  ApprovalMark,
  CommandStatusMark,
]

/**
 * Layers over the terminal of a tab. A feature adds one line here. Each layer
 * positions itself inside the terminal area and renders nothing when it has
 * nothing to say.
 *
 * @example ReconnectOverlay,
 */
export const tabOverlayEntries: readonly TabExtension[] = [
  ReconnectOverlay,
  TakeoverLayer,
  SudoPromptLayer,
  ApprovalLayer,
]

/**
 * Actions in the bar under the terminal of a tab. A feature adds one line here.
 *
 * @example ShareOffer,
 */
export const tabActionEntries: readonly TabExtension[] = [ShareOffer]
