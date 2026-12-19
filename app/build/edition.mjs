const { EDITION = 'generic', SIGNALING_URL = '', RELEASES_URL = '' } = process.env

function validEndpoint(value) {
  const host = /^https:\/\/([a-z0-9.-]+)\/$/.exec(value)?.[1]
  if (!host || host.length > 253 || !URL.canParse(value) || new URL(value).hostname !== host) return false
  return host.split('.').every((label) => /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/.test(label))
}

if (EDITION === 'private') {
  if (!validEndpoint(SIGNALING_URL)) throw Error('SIGNALING_URL に https://ホスト名/ を指定してください。')
  if (!/^https:\/\/github\.com\/[a-zA-Z0-9-]+\/(?!\.{1,2}\/)[a-zA-Z0-9_.-]+\/releases$/.test(RELEASES_URL)) {
    throw Error('RELEASES_URL に GitHub のリリース一覧の URL を指定してください。')
  }
} else if (EDITION !== 'generic' || SIGNALING_URL) {
  throw Error('専用の接続先を設定する場合は EDITION=private を指定してください。')
}

const { UPDATE_KEY, UPDATE_BUILD } = process.env
if (UPDATE_KEY !== undefined || UPDATE_BUILD !== undefined) {
  if (EDITION !== 'private' || !/^[0-9a-f]{64}$/.test(UPDATE_KEY)) throw Error('専用版の更新用公開鍵が必要です')
  if (!/^[1-9]\d{0,9}$/.test(UPDATE_BUILD) || Number(UPDATE_BUILD)>2100000000) throw Error('更新用の版番号が必要です')
}
