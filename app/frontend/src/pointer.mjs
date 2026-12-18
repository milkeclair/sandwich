export function queueMove(session, event, send) {
  session.motion = event
  if (session.frame !== undefined) return
  const generation = session.generation
  session.frame = requestAnimationFrame(() => {
    const latest = session.motion
    session.frame = undefined
    session.motion = undefined
    if (session.generation === generation) send(latest)
  })
}

export function cancelMove(session) {
  if (session.frame === undefined) return
  cancelAnimationFrame(session.frame)
  session.frame = undefined
  session.motion = undefined
}

export function released(drag, event) {
  if (!drag || drag.id !== event.pointerId) return false
  // 複数ボタンを押すと最後の解放までpointerupが届かない。
  const mask = drag.code === 'right' ? 2 : 1
  return (event.buttons & mask) === 0
}
