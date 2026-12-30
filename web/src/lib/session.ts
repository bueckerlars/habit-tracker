import { reactive } from 'vue'
import type { Registration, User } from './types'

export const session = reactive({ user: null as User | null, registration: 'closed' as Registration })
