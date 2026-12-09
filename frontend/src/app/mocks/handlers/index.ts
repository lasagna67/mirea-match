import { eventHandlers } from './events'
import { profileHandlers } from './profile'

export const handlers = [...eventHandlers, ...profileHandlers]
