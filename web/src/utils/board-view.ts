export type Point = { x: number; y: number }
type View = Point & { scale: number }

export const home: View = { x: 0, y: 0, scale: 1 }
const clamp = (x: number, limit: number) => Math.min(limit, Math.max(-limit, x))
export const distance = (a: Point, b: Point) => Math.hypot(a.x - b.x, a.y - b.y)

export function constrain(view: View, size: number) {
  const limit = (size * (view.scale - 1)) / 2
  return { scale: view.scale, x: clamp(view.x, limit), y: clamp(view.y, limit) }
}
