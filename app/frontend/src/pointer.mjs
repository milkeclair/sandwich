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
