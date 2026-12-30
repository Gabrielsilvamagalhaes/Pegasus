/** Something the user taught Claude Code. Skill in internal/chat, which lists them. */
export interface ChatSkill {
  /** What stands after the slash. That of a plugin begins with the name of the plugin. */
  name: string
  /** Empty for a skill of the user. */
  plugin: string
  description: string
  /** What the skill takes, such as `[path]`, or empty. */
  argumentHint: string
}
