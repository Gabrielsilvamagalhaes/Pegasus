import type { IconNames } from './iconNameOf'

const named = (icon: string, names: string): IconNames =>
  Object.fromEntries(names.split(' ').map((name) => [name, icon]))

/**
 * Files of a server that Material Icon Theme leaves without an icon, because VS Code knows
 * them by their language or not at all.
 *
 * @example serverFileNames.authorized_keys // 'key'
 */
export const serverFileNames: IconNames = {
  ...named('key', 'authorized_keys known_hosts id_rsa id_ecdsa id_ed25519'),
  ...named('console', '.bashrc .bash_profile .bash_aliases .bash_logout .profile .zshrc .zprofile'),
  ...named('settings', 'sshd_config ssh_config fstab hosts crontab sudoers'),
  ...named('tune', '.env'),
}

/** The same by extension. */
export const serverFileExtensions: IconNames = {
  ...named('settings', 'service timer socket mount cnf'),
  ...named('tune', 'env'),
}
