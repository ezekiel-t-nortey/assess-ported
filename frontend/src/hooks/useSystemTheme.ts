import { useEffect } from 'react'

export function useSystemTheme() {
  useEffect(() => {
    const mediaQuery = window.matchMedia(
      '(prefers-color-scheme: dark)',
    )

    const updateTheme = (isDark: boolean) => {
      document.documentElement.classList.toggle('dark', isDark)
    }

    updateTheme(mediaQuery.matches)

    const handleThemeChange = (event: MediaQueryListEvent) => {
      updateTheme(event.matches)
    }

    mediaQuery.addEventListener('change', handleThemeChange)

    return () => {
      mediaQuery.removeEventListener('change', handleThemeChange)
    }
  }, [])
}
