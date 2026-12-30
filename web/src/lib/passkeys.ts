import { api, ApiError } from './api'
import type { User } from './types'

interface PasskeyRequest<Options> {
  id: string
  options: Options
}

/** Browsers offer passkeys only over HTTPS or on localhost, and never for IP addresses. */
export const passkeysSupported =
  'PublicKeyCredential' in window &&
  'parseRequestOptionsFromJSON' in PublicKeyCredential &&
  !/^[\d.]+$|^\[/.test(location.hostname)

/** Waits for the user; null if they cancelled. */
async function ask(prompt: Promise<Credential | null>) {
  try {
    return await prompt
  } catch (error) {
    const name = error instanceof DOMException ? error.name : ''
    if (name === 'NotAllowedError' || name === 'AbortError') return null
    console.error(error)
    throw new ApiError(name === 'InvalidStateError' ? 'passkey_exists' : 'passkey_failed')
  }
}

/** Returns null if the user cancelled. */
export async function loginWithPasskey() {
  const { id, options } = await api<PasskeyRequest<PublicKeyCredentialRequestOptionsJSON>>('POST', '/login/passkey')
  const publicKey = PublicKeyCredential.parseRequestOptionsFromJSON(options)
  const answer = await ask(navigator.credentials.get({ publicKey }))
  return answer && (await api<User>('POST', `/login/passkey/${id}`, answer))
}

/** Returns false if the user cancelled. */
export async function addPasskey(name: string, password: string) {
  const { id, options } = await api<PasskeyRequest<PublicKeyCredentialCreationOptionsJSON>>('POST', '/me/passkeys', {
    name,
    password,
  })
  const publicKey = PublicKeyCredential.parseCreationOptionsFromJSON(options)
  const answer = await ask(navigator.credentials.create({ publicKey }))
  if (answer) await api('POST', `/me/passkeys/${id}`, answer)
  return !!answer
}
