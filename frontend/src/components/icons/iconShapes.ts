/**
 * The lines of each icon, in a square of 24 by 24. All of them are drawn here, so
 * that one stroke fits all.
 *
 * @example <WindowIcon name="search" />
 */
export const iconShapes = {
  chat: 'M5.5 5h13a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H11l-4.5 3.500V17h-1a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2Z',
  check: 'M20.5 12a8.5 8.5 0 1 1-17 0 8.5 8.5 0 0 1 17 0ZM8.5 12.3l2.5 2.5 4.7-5.2',
  chevronDown: 'M7 10l5 5 5-5',
  chevronRight: 'M10 7l5 5-5 5',
  close: 'M6 6l12 12M18 6 6 18',
  copy: 'M10.5 8.500h7a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2h-7a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2ZM15.5 8.500v-4h-11v11h4',
  disconnected: 'M4 4l16 16M9 7H7a5 5 0 0 0-1.5 9.800M15 17h2a5 5 0 0 0 2-9.6',
  done: 'M5 12.500l4.5 4.500L19 7.500',
  file: 'M7 3.500h7l4.5 4.500v12.500H7zM14 3.500V8h4.500',
  folder: 'M3.5 6.500h6l2 2.500h9v10h-17z',
  leave: 'M10 5H5v14h5M14 8l4 4-4 4M18 12H9.5',
  log: 'M5 6h14M5 12h14M5 18h8',
  plus: 'M12 5v14M5 12h14',
  search: 'M17.5 11a6.5 6.5 0 1 1-13 0 6.5 6.5 0 0 1 13 0ZM16 16l4.5 4.5',
  server:
    'M5.5 4.5h13a1 1 0 0 1 1 1v5a1 1 0 0 1-1 1h-13a1 1 0 0 1-1-1v-5a1 1 0 0 1 1-1ZM5.5 12.5h13a1 1 0 0 1 1 1v5a1 1 0 0 1-1 1h-13a1 1 0 0 1-1-1v-5a1 1 0 0 1 1-1ZM8 8h.01M8 16h.01',
  settings:
    'M4 8h9M17 8h3M4 16h3M11 16h9M17 8a2 2 0 1 1-4 0 2 2 0 0 1 4 0ZM11 16a2 2 0 1 1-4 0 2 2 0 0 1 4 0Z',
  share: 'M12 15V4M8 7.5 12 4l4 3.500M5 13v6h14v-6',
  sidebar: 'M5.5 5h13a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2ZM9.5 5v14',
  stop: 'M8.3 3.500h7.400l4.8 4.800v7.400l-4.8 4.800H8.300l-4.8-4.800V8.300z',
  terminal:
    'M5.5 5h13a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2ZM7.5 9.5l3 2.5-3 2.5M12.5 15h4',
  trash: 'M4.5 7h15M9.5 7V4.500h5V7M6.5 7l.8 12.500h9.400L17.5 7M10.5 10.500v5.500M13.5 10.500v5.5',
  user: 'M16 8a4 4 0 1 1-8 0 4 4 0 0 1 8 0ZM4.5 20c1-4 4-6 7.5-6s6.5 2 7.5 6',
} as const

/** An icon the window has. */
export type IconName = keyof typeof iconShapes
