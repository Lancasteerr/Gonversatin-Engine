import { useLayoutEffect, useState } from 'react'

export type Theme = 'Light' | 'Dark' | 'System'

// 主题跨标签页保留，系统模式随操作系统实时切换。
export function useTheme() {
  const [theme, setTheme] = useState<Theme>(() => {
    const saved = localStorage.getItem('appearance')
    return saved === 'Light' || saved === 'Dark' ? saved : 'System'
  })
  useLayoutEffect(() => {
    const media = matchMedia('(prefers-color-scheme: dark)')
    const update = () => {
      document.documentElement.dataset.theme = (
        theme === 'System' ? media.matches : theme === 'Dark'
      )
        ? 'dark'
        : 'light'
    }
    update()
    localStorage.setItem('appearance', theme)
    media.addEventListener('change', update)
    return () => media.removeEventListener('change', update)
  }, [theme])
  return { theme, setTheme }
}
