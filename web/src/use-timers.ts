import { useEffect, useReducer } from "react"

export function secondsLeft(remaining: number) {
  return Math.min(3, Math.max(0, Math.ceil(remaining / 1000)))
}

function useExpiry(until: number, countdown: boolean) {
  const [, refresh] = useReducer((n: number) => n + 1, 0)
  const remaining = until - performance.now()
  const seconds = secondsLeft(remaining)
  const next = seconds > 0 ? until - (countdown ? seconds - 1 : 0) * 1000 : 0
  useEffect(() => {
    if (!next) return
    const timer = window.setTimeout(refresh, Math.ceil(Math.max(0, next - performance.now())) + 1)
    return () => window.clearTimeout(timer)
  }, [next])
  return seconds
}

export function useLock(until: number) {
  return useExpiry(until, false) > 0
}
export function useCountdown(until: number) {
  return useExpiry(until, true)
}
