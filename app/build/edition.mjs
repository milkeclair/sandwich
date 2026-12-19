const { EDITION = 'generic', DEFAULT_SIGNALING_URL = '', RELEASES_URL = '' } = process.env

function validEndpoint(value) {
  const host = /^https:\/\/([a-z0-9.-]+)\/$/.exec(value)?.[1]
  if (!host || host.length > 253 || !URL.canParse(value) || new URL(value).hostname !== host) return false
  return host.split('.').every((label) => /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/.test(label))
}

if (EDITION === 'private') {
  if (!validEndpoint(DEFAULT_SIGNALING_URL)) throw Error('DEFAULT_SIGNALING_URL に https://ホスト名/ を指定してください。')
  if (!/^https:\/\/github\.com\/[a-zA-Z0-9-]+\/(?!\.{1,2}\/)[a-zA-Z0-9_.-]+\/releases$/.test(RELEASES_URL)) {
    throw Error('RELEASES_URL に GitHub のリリース一覧の URL を指定してください。')
  }
} else if (EDITION !== 'generic' || DEFAULT_SIGNALING_URL) {
  throw Error('専用の接続先を設定する場合は EDITION=private を指定してください。')
}

const { UPDATE_URL, UPDATE_PUBLIC_KEY, UPDATE_BUILD } = process.env
if (UPDATE_URL !== undefined || UPDATE_PUBLIC_KEY !== undefined || UPDATE_BUILD !== undefined) {
  if (EDITION !== 'private') throw Error('自動更新は独自ビルド専用です')
  const root = /^(https:\/\/[a-z0-9.-]+\/)(?:[a-zA-Z0-9_-]+\/)*$/.exec(UPDATE_URL)?.[1]
  if (!root || !validEndpoint(root)) {
    throw Error('UPDATE_URL に末尾が / の HTTPS 配布先を指定してください')
  }
  if (!/^[0-9a-f]{64}$/.test(UPDATE_PUBLIC_KEY)) throw Error('更新用の公開鍵が必要です')
  if (!/^[1-9]\d{0,9}$/.test(UPDATE_BUILD) || Number(UPDATE_BUILD) > 2100000000) {
    throw Error('更新用の版番号が必要です')
  }
}

if (process.env.UPDATE_ACCESS !== undefined) {
  if (process.env.UPDATE_ACCESS !== '1' || EDITION !== 'private' || UPDATE_URL !== DEFAULT_SIGNALING_URL + 'updates/') {
    throw Error('UPDATE_ACCESS=1 は初期の仲介先と同じホストの /updates/ 専用です')
  }
}
