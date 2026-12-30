import type { ChatSkill } from '../../types/chat/chatSkill'

/** From here on a word says enough to look for it in the descriptions. */
const wordLength = 2

/**
 * Returns the skills that fit what was typed after the slash: first those with it in their
 * name, then those that mention it.
 *
 * @example matchingSkills(skills, 'disk')
 */
export function matchingSkills(skills: readonly ChatSkill[], typed: string): ChatSkill[] {
  const word = typed.toLowerCase()
  const isNamed = ({ name }: ChatSkill) => name.toLowerCase().includes(word)
  const isMentioned = ({ description }: ChatSkill) =>
    word.length >= wordLength && description.toLowerCase().includes(word)
  return [
    ...skills.filter(isNamed),
    ...skills.filter((skill) => !isNamed(skill) && isMentioned(skill)),
  ]
}
