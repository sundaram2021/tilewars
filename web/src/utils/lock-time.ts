export function deadline(unlock: number, offset: number, received: number) {
  return Math.min(received + 3000, unlock - offset)
}

export function secondsLeft(remaining: number) {
  return Math.min(3, Math.max(0, Math.ceil(remaining / 1000)))
}
