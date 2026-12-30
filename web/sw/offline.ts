/// <reference lib="webworker" />
declare const self: ServiceWorkerGlobalScope

/** All files of this build, filled in by Vite. */
declare const FILES: string[]

export const files = FILES
self.addEventListener('install', () => void self.skipWaiting())
