import { useColorMode } from '@vueuse/core'

/** `theme.store` holds the choice: light, dark or auto. */
export const theme = useColorMode()

/** Goes back to following the device when that already gives the wanted theme. */
export function setDark(dark: boolean) {
  const wanted = dark ? 'dark' : 'light'
  theme.store.value = theme.system.value === wanted ? 'auto' : wanted
}
