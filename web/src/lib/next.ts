/** The address to go on to, or the start page if it is missing or leads out of the app. */
export function localPath(next: unknown) {
  // Browsers read "//host" and "/\host" as another site and ignore tabs and line breaks in between.
  return typeof next === 'string' && /^\/(?![\t\n\r]*[/\\])/.test(next) ? next : '/'
}
