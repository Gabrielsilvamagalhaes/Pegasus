/**
 * A value as the generated functions have it: any list may be null, and an enum is a TS enum.
 *
 * @example Images(id: string): PromiseLike<Bound<DockerImages>>
 */
export type Bound<T> = T extends string
  ? string
  : T extends (infer Item)[]
    ? Bound<Item>[] | null
    : T extends object
      ? { [Key in keyof T]: Bound<T[Key]> }
      : T
