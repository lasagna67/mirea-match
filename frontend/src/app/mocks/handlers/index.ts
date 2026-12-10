import { eventHandlers } from './events'
import { profileHandlers } from './profile'
import { discoveryHandlers } from './discovery'

export const handlers = [...eventHandlers, ...profileHandlers, ...discoveryHandlers]
