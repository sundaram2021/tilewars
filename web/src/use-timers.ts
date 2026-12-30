import { useEffect, useState } from "react"

export function useLock(until: number) {
  const [now, tick] = useState(Date.now)
  useEffect(() => {
    if (!until) return
    tick(Date.now())
    const timer = setTimeout(() => tick(Date.now()), Math.max(0, until - Date.now() + 10))
    return () => clearTimeout(timer)
  }, [until])
  return now < until
}

export function useCountdown(until: number) {
  const [now, tick] = useState(Date.now)
  useEffect(() => {
    tick(Date.now())
    if (until < Date.now()) return
    const timer = setInterval(() => {
      tick(Date.now())
      if (until <= Date.now()) clearInterval(timer)
    }, 100)
    return () => clearInterval(timer)
  }, [until])
  return Math.max(0, Math.ceil((until - now) / 1000))
}

