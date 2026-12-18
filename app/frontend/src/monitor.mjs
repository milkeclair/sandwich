// WebKitは受信時にtrack.idを再生成するため、送信側が画面ごとに付けたストリームIDを使う。
export function monitorIndex({ track, streams }) {
  if (track.kind !== 'video' || streams.length !== 1) return null
  const match = /^desktop-(0|[1-9][0-9]?)$/.exec(streams[0].id)
  if (!match) return null
  const index = Number(match[1])
  return index < 64 ? index : null
}

// WebKit は未選択の映像を再生待ちにすると、窓が隠れた時にその要求を中断する。
export function playMonitor(session, failed) {
  const { screen, generation, header } = session
  if (header?.screen !== screen || header?.generation !== generation) return
  const player = session.players?.get(screen)
  if (!player || player === session.playing) return
  session.playing?.pause()
  session.playing = player
  player.play().catch(() => {
    if (session.generation === generation && session.playing === player) failed()
  })
}
