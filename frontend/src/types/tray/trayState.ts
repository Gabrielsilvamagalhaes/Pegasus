/** What closing the window does. */
export interface TrayState {
  /** Whether the desktop shows tray icons. Without them, closing the window quits. */
  isAvailable: boolean
  keepsRunning: boolean
}
