/** What matters of the state of a container. */
export const containerConditions = ['running', 'stopped', 'failing'] as const
export type ContainerCondition = (typeof containerConditions)[number]

/** Which containers to show: the ones with `text` in them and, unless it is null, in one state. */
export interface ContainerSearch {
  text: string
  condition: ContainerCondition | null
}

/** A TCP port of a container that is open on the server, and where the server reaches it. */
export interface PublishedPort {
  /** Such as "127.0.0.1:8080 → 80/tcp". */
  text: string
  address: string
  port: number
}

/** One container of a server. */
export interface Container {
  id: string
  name: string
  image: string
  condition: ContainerCondition
  /** Whether it has a process, also a failing one. */
  isUp: boolean
  /** What Docker says, such as "Up 6 days". */
  status: string
  /** The ones open on the server, such as "127.0.0.1:8080 → 80/tcp". */
  ports: string[]
  published: PublishedPort[]
  networks: string[]
  /** Names of volumes and folders of the server. */
  volumes: string[]
  /** The one of Docker Compose, empty for none, and where it is. */
  project: string
  folder: string
}

/** The versions, where `compose` is empty without Docker Compose, and the containers. */
export interface DockerOverview {
  engine: string
  compose: string
  /** Who Docker runs as through sudo, empty for the user that is logged in. */
  user: string
  containers: Container[]
}

/** One image. `usedBy` counts containers. */
export interface DockerImage {
  id: string
  repository: string
  tag: string
  size: string
  usedBy: number
}

/** What an image is found by. */
export type ImageName = Pick<DockerImage, 'id' | 'repository' | 'tag'>

/** The images and what they take, empty when Docker took too long to say. */
export interface DockerImages {
  images: DockerImage[]
  size: string
}

/** What one container uses now. */
export interface ContainerUsage {
  id: string
  /** A share of all the cores of the server, from 0 to 1. */
  cpu: number
  /** In bytes. */
  memory: number
  /** How much memory it may use, in bytes, and 0 when only the server limits it. */
  limit: number
}

/** What the containers of a server share. */
export interface SharedResources {
  cores: number
  /** In bytes. */
  memory: number
  /** False on a server that does not count the memory of each container. */
  countsMemory: boolean
}

/** What the running containers of a server use now. */
export interface DockerUsage extends SharedResources {
  containers: ContainerUsage[]
}

/** One volume and the names of the containers with it. */
export interface DockerVolume {
  name: string
  driver: string
  folder: string
  /** The one of Docker Compose that made it, empty for none. */
  project: string
  /** When it was made, as RFC 3339, and empty when Docker did not say. */
  created: string
  /** In bytes, and -1 when Docker took too long or cannot tell. */
  size: number
  usedBy: string[]
}

/** One network. `usedBy` counts containers. */
export interface DockerNetwork {
  name: string
  driver: string
  subnets: string[]
  /** Docker made it for itself. */
  isBuiltIn: boolean
  usedBy: number
}

/** One server of a swarm. `managerStatus` is empty for a worker. */
export interface SwarmNode {
  name: string
  address: string
  state: string
  availability: string
  managerStatus: string
}

/** One service of a swarm and how many of its tasks run. */
export interface SwarmService {
  name: string
  image: string
  /** Runs once on each node. */
  isGlobal: boolean
  running: string
  wanted: string
  ports: string[]
}

/** What a server knows of its swarm. Only a manager knows the nodes and the services. */
export interface DockerSwarm {
  role: 'none' | 'worker' | 'manager'
  nodes: SwarmNode[]
  services: SwarmService[]
  managers: string[]
}

/** What the user does to containers. */
export type ContainerAction = 'start' | 'stop' | 'restart' | 'remove'

/** What opens in a tab of its own. */
export type ContainerProgram = 'shell' | 'logs'

/** The parts of the panel. */
export const dockerViews = ['containers', 'images', 'volumes', 'networks', 'swarm'] as const
export type DockerView = (typeof dockerViews)[number]
