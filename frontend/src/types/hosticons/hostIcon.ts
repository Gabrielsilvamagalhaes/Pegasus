import type { HostId } from '../hosts/host'

/** Where the icon of a host comes from. Automatic follows what its server runs. */
export type HostIconKind = 'automatic' | 'system' | 'symbol' | 'image'

/** What the user chose for a host. */
export interface HostIcon {
  kind: HostIconKind
  /** The system or the symbol. */
  name: string
  /** The color of a symbol. */
  tint: string
  /** A small PNG as a data URL. */
  image: string
}

/** The icon of a host and what its server runs, empty when it did not say yet. */
export interface ShownHostIcon {
  icon: HostIcon
  system: string
}

/** The icon of one host, as the backend lists it. */
export interface ListedHostIcon extends ShownHostIcon {
  hostId: HostId
}

/** The symbols that stand for what a server is for. */
export const hostSymbols = [
  'server',
  'database',
  'globe',
  'shield',
  'box',
  'cloud',
  'chip',
  'home',
] as const
export type HostSymbol = (typeof hostSymbols)[number]

/** The colors a symbol can have, on a dark and on a light window. */
export const symbolTints = {
  white: 'var(--text)',
  teal: 'light-dark(#0b7480, #7fd0c4)',
  green: 'light-dark(#3a7a1c, #9bd27a)',
  violet: 'light-dark(#6f45c0, #c3a6f5)',
  pink: 'light-dark(#b03075, #f2a0c8)',
  sand: 'light-dark(#7a5f22, #d9c39a)',
} as const
export type SymbolTint = keyof typeof symbolTints

/** What a host has until the user chooses. */
export const automaticIcon: HostIcon = { kind: 'automatic', name: '', tint: '', image: '' }
