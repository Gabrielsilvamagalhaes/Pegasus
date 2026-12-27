/** An opening tag of a template or of TSX, with the attributes that hold a ">". */
const tags = /<([\w.-]+)\b((?:"[^"]*"|'[^']*'|`[^`]*`|\{(?:[^{}]|\{[^{}]*\})*\}|[^>"'`{])*)>/g
/** A type that is written out and is not a password. */
const harmlessType = /\stype\s*=\s*(?:"(?!password")[\w-]+"|'(?!password')[\w-]+')/
const passwordType = /\stype\s*=\s*\{?\s*["'`]?password\b/
/** Attributes that only show at run time: a bound type or name, or a spread. */
const computedAttribute =
  /(?:\s:|\sv-bind:|\s\.)(?:type\b|\[)|\sv-bind\s*=|\{\s*\.\.\.|\stype\s*=\s*\{/

/** Calls that make an element out of its name. */
const elementCalls = /\b(?:h|createVNode|createElementVNode|createElement|jsx|jsxs)\(/g
/** Ways to give an element that exists another type. */
const typeChanges = [
  /\.type\s*=(?!=)\s*([^\n;]*)/g,
  /\[\s*['"`]type['"`]\s*\]\s*=(?!=)\s*([^\n;]*)/g,
  /\bsetAttribute(?:NS)?\(\s*(?:['"`]type['"`]|[^'"`\s])[^,]*,\s*([^\n;]*)/g,
]
const harmlessText = /^(['"`])(?!password\1)[\w-]+\1/

function isPasswordTag([, name = '', attributes = '']: RegExpMatchArray): boolean {
  if (passwordType.test(attributes)) return true
  const canBeInput = name === 'input' || /\s(?::|v-bind:)?is\s*=/.test(attributes)
  if (!canBeInput || !computedAttribute.test(attributes)) return false
  return !harmlessType.test(attributes) || /\sv-bind\s*=|\{\s*\.\.\.|\[/.test(attributes)
}

/** The text of the arguments that start at `from`, up to the parenthesis that ends them. */
function argumentsAt(source: string, from: number): string {
  let depth = 1
  let end = from
  while (end < source.length && depth > 0) {
    if ('([{'.includes(source[end] ?? '')) depth++
    if (')]}'.includes(source[end] ?? '')) depth--
    end++
  }
  return source.slice(from, end - 1)
}

/** Whether the second argument of a call can give the element the type password. */
function hasPasswordProps(props: string): boolean {
  if (props === '' || props === 'null' || props.startsWith('[') || /^['"`]/.test(props)) {
    return false
  }
  if (!props.startsWith('{')) return true
  const type = /(?:\btype|['"`]type['"`])\s*:\s*([^\n]*)/.exec(props)?.[1]
  const isOpen = /\.\.\.|[{,]\s*\[|[{,]\s*type\s*[,}]/.test(props)
  return isOpen || (type !== undefined && !harmlessText.test(type))
}

function isPasswordCall(call: string): boolean {
  const [, name = '', props = ''] = /^\s*([^,]*?)\s*(?:,\s*([\s\S]*))?$/.exec(call) ?? []
  // A component gets props of its own, and its file is looked at by itself.
  if (/^[A-Z]\w*$/.test(name) || /^(['"`])(?!input\1)[\w-]+\1$/.test(name)) return false
  return hasPasswordProps(props.trim())
}

function countIn(
  source: string,
  pattern: RegExp,
  isPassword: (found: RegExpMatchArray) => boolean,
) {
  return [...source.matchAll(pattern)].filter(isPassword).length
}

/**
 * How many places of a source file can put a password field on screen. What only
 * shows at run time counts: a bound type, a spread, props from a variable. So it
 * can count one that never is a password, and that is for the test to list.
 *
 * @example expect(countPasswordFields(source)).toBe(1)
 */
export function countPasswordFields(source: string): number {
  const callAt = ({ 0: call, index = 0 }: RegExpMatchArray) =>
    argumentsAt(source, index + call.length)
  return (
    countIn(source, tags, isPasswordTag) +
    countIn(source, elementCalls, (call) => isPasswordCall(callAt(call))) +
    typeChanges
      .map((change) => countIn(source, change, ([, value = '']) => !harmlessText.test(value)))
      .reduce((sum, count) => sum + count, 0)
  )
}

/**
 * How many times a source file puts a field under the guard of the keyboard.
 *
 * @example expect(countGuards(source)).toBeGreaterThanOrEqual(countPasswordFields(source))
 */
export function countGuards(source: string): number {
  const code = source.replace(/\/\*[\s\S]*?\*\/|<!--[\s\S]*?-->|(?<=^|\s)\/\/[^\n]*/g, '')
  return code.match(/(?<!function )\b(?:useSecretPrompt|useFormSecret)\(/g)?.length ?? 0
}
