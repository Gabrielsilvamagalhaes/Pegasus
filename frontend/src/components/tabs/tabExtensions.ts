import type { Component } from 'vue'
import type { SessionTab } from '../../types/tabs/tab'
import AgentTabMark from '../agenttab/AgentTabMark.vue'
import ApprovalLayer from '../approval/ApprovalLayer.vue'
import ApprovalMark from '../approval/ApprovalMark.vue'
import AgentNameMark from '../chatagents/AgentNameMark.vue'
import CommandStatusMark from '../commandstatus/CommandStatusMark.vue'
import FolderCopyLayer from '../foldercopy/FolderCopyLayer.vue'
import DisconnectedMark from '../reconnect/DisconnectedMark.vue'
import ReconnectOverlay from '../reconnect/ReconnectOverlay.vue'
import PortsButton from '../serverports/PortsButton.vue'
import PrivateTabNote from '../share/PrivateTabNote.vue'
import TabAccessSwitch from '../share/TabAccessSwitch.vue'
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
  AgentNameMark,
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
  PrivateTabNote,
  SudoPromptLayer,
  FolderCopyLayer,
  ApprovalLayer,
]

/**
 * Actions in the bar under the terminal of a tab. A feature adds one line here.
 *
 * @example TabAccessSwitch,
 */
export const tabActionEntries: readonly TabExtension[] = [PortsButton, TabAccessSwitch]
