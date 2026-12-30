import {
  useRef,
  useState,
  type MouseEvent,
  type FocusEvent,
  type PointerEvent,
  type KeyboardEvent,
} from "react"

type Point = { x: number; y: number }
type View = Point & { scale: number }
const home: View = { x: 0, y: 0, scale: 1 }
const clamp = (x: number, limit: number) => Math.min(limit, Math.max(-limit, x))
const distance = (a: Point, b: Point) => Math.hypot(a.x - b.x, a.y - b.y)
function constrain(view: View, size: number) {
  const limit = (size * (view.scale - 1)) / 2
  return { scale: view.scale, x: clamp(view.x, limit), y: clamp(view.y, limit) }
}

export function useBoard(claim: (id: number) => void) {
  const frame = useRef<HTMLDivElement>(null)
  const [view, setView] = useState(home)
  const [focus, setFocus] = useState(0)
  const [hover, setHover] = useState<number>()
  const fingers = useRef(new Map<number, Point>())
  const moved = useRef(false)
  const size = () => frame.current?.clientWidth ?? 0
  function zoom(factor: number, center: Point = { x: 0, y: 0 }) {
    setView((old) => {
      const scale = Math.min(5, Math.max(1, old.scale * factor))
      const ratio = scale / old.scale
      return constrain(
        { scale, x: center.x + (old.x - center.x) * ratio, y: center.y + (old.y - center.y) * ratio },
        size(),
      )
    })
  }
  function down(event: PointerEvent<HTMLDivElement>) {
    if (event.button !== 0) return
    const points = fingers.current
    if (!points.size) moved.current = false
    else moved.current = true
    points.set(event.pointerId, { x: event.clientX, y: event.clientY })
    if (event.target instanceof Element) event.target.setPointerCapture(event.pointerId)
  }
  function move(event: PointerEvent<HTMLDivElement>) {
    const points = fingers.current
    const before = points.get(event.pointerId)
    if (!before) return
    const now = { x: event.clientX, y: event.clientY }
    if (!moved.current && distance(before, now) < 5) return
    moved.current = true
    points.set(event.pointerId, now)
    const other = [...points].find(([key]) => key !== event.pointerId)?.[1]
    if (other) {
      const rect = event.currentTarget.getBoundingClientRect()
      zoom(distance(now, other) / Math.max(1, distance(before, other)), {
        x: (other.x + now.x - rect.left - rect.right) / 2,
        y: (other.y + now.y - rect.top - rect.bottom) / 2,
      })
    } else {
      setView((old) =>
        constrain({ ...old, x: old.x + now.x - before.x, y: old.y + now.y - before.y }, size()),
      )
    }
  }
  function up(event: PointerEvent<HTMLDivElement>) {
    fingers.current.delete(event.pointerId)
  }
  function navigate(event: KeyboardEvent<HTMLDivElement>) {
    const arrows: Record<string, number> = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -32, ArrowDown: 32 }
    const step = arrows[event.key]
    if (!step) return
    event.preventDefault()
    const next = focus + step
    if (
      next < 0 ||
      next > 1023 ||
      (Math.abs(step) === 1 && Math.floor(next / 32) !== Math.floor(focus / 32))
    )
      return
    const element = frame.current?.querySelector<HTMLButtonElement>(`[data-id="${next}"]`)
    element?.focus({ preventScroll: true })
    const cell = (size() * view.scale) / 32
    setView(
      constrain(
        { scale: view.scale, x: (15.5 - (next % 32)) * cell, y: (15.5 - Math.floor(next / 32)) * cell },
        size(),
      ),
    )
  }
  return {
    frame,
    focus,
    hover,
    zoom,
    view,
    reset: () => setView(home),
    events: {
      onClick(event: MouseEvent<HTMLDivElement>) {
        if (event.detail && moved.current) return
        if (event.target instanceof HTMLButtonElement) claim(Number(event.target.dataset.id))
      },
      onPointerOver(event: PointerEvent<HTMLDivElement>) {
        if (event.target instanceof HTMLButtonElement) setHover(Number(event.target.dataset.id))
      },
      onFocus(event: FocusEvent<HTMLDivElement>) {
        if (event.target instanceof HTMLButtonElement) {
          const id = Number(event.target.dataset.id)
          setFocus(id)
          setHover(id)
        }
      },
      onPointerDown: down,
      onPointerMove: move,
      onPointerUp: up,
      onPointerCancel: up,
      onKeyDown: navigate,
      onPointerLeave: () => setHover(undefined),
    },
  }
}
