import { useEffect, useState } from 'react'

// 只读页面可独立重试。离开页面后丢弃过期结果。
export function useResource<T>(read: () => Promise<T>) {
  const [version, bump] = useState(0)
  const [data, setData] = useState<T>()
  const [failed, setFailed] = useState(false)
  const [loading, setLoading] = useState(true)
  useEffect(() => {
    let active = true
    setLoading(true)
    setFailed(false)
    read()
      .then(
        (value) => {
          if (active) setData(value)
        },
        () => {
          if (active) setFailed(true)
        },
      )
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [read, version])
  return { data, failed, loading, retry: () => bump((n) => n + 1) }
}
