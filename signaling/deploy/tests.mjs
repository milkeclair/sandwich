import assert from 'node:assert/strict'
import { test } from 'node:test'
import { application, inspect, settings, verifyPolicy } from './settings.mjs'

const env = { SANDWICH_DOMAIN: 'desk.example.org', SANDWICH_EMAILS: 'a@example.org, b@example.org' }
const config = settings(env)
const { name, domain } = config
const app = application(config)
const empty = { records: [], domains: [], scripts: [], apps: [] }
const deployed = {
  records: [{}],
  domains: [{ hostname: domain, service: name, environment: 'production' }],
  scripts: [{ id: name }],
  apps: [app],
}

test('新規のサブドメインには専用の Access アプリを作る', () => {
  assert.equal(inspect(config, empty), undefined)
})
test('同じ配備先と Worker は再利用する', () => {
  assert.equal(inspect(config, deployed), app)
})
test('許可するメールを Access に個別に指定する', () => {
  assert.deepEqual(app.policies[0].include, [
    { email: { email: 'a@example.org' } },
    { email: { email: 'b@example.org' } },
  ])
})
test('空の許可リストを拒否する', () => {
  assert.throws(() => settings({ SANDWICH_DOMAIN: domain }), /SANDWICH_EMAILS/)
})
test('URL をホスト名として扱わない', () => {
  assert.throws(
    () => settings({ ...env, SANDWICH_DOMAIN: 'https://example.org/' }),
    /SANDWICH_DOMAIN/,
  )
})
test('既存 DNS を上書きしない', () => {
  assert.throws(() => inspect(config, { ...empty, records: [{}] }), /DNS/)
})
test('同名の未確認 Worker を上書きしない', () => {
  assert.throws(() => inspect(config, { ...empty, scripts: [{ id: name }] }), /同名/)
})
test('別の Worker に紐づくホストを拒否する', () => {
  assert.throws(
    () => inspect(config, { ...empty, domains: [{ hostname: domain, service: 'other' }] }),
    /別の Worker/,
  )
})
test('ワイルドカードの保護範囲に重なると停止する', () => {
  assert.throws(() => inspect(config, { ...empty, apps: [{ domain: '*.example.org' }] }), /重複/)
})
test('ホストの下の個別パスを検出する', () => {
  assert.throws(() => inspect(config, { ...empty, apps: [{ domain: domain + '/admin' }] }), /重複/)
})
test('既存の許可メールは順序によらず照合する', () => {
  verifyPolicy(app.policies, { ...config, emails: [...config.emails].reverse() })
})
test('別の許可リストを自動上書きしない', () => {
  assert.throws(
    () => verifyPolicy(app.policies, { ...config, emails: ['other@example.org'] }),
    /許可条件/,
  )
})
test('追加のバイパスポリシーがある場合は停止する', () => {
  assert.throws(() => verifyPolicy([...app.policies, { decision: 'bypass' }], config), /許可条件/)
})
test('サブドメインの末尾にワイルドカードがある個別パスを検出する', () => {
  const apps = [{ domain: 'de*.example.org/admin' }]
  assert.throws(() => inspect(config, { ...empty, apps }), /重複/)
})
test('先頭のワイルドカードは空文字にも一致する', () => {
  const apps = [{ self_hosted_domains: ['*desk.example.org'] }]
  assert.throws(() => inspect(config, { ...empty, apps }), /重複/)
})
test('公開先のサブドメインの途中にあるワイルドカードを検出する', () => {
  const apps = [{ destinations: [{ uri: 'd*k.example.org' }] }]
  assert.throws(() => inspect(config, { ...empty, apps }), /重複/)
})
test('ワイルドカードを複数の階層にまたがって適用しない', () => {
  const nested = settings({ ...env, SANDWICH_DOMAIN: 'desk.dev.example.org' })
  const apps = [{ domain: '*.example.org' }]
  assert.equal(inspect(nested, { ...empty, apps }), undefined)
})
test('ワイルドカード前後の固定文字列は重ねて照合しない', () => {
  const apps = [{ domain: 'des*sk.example.org' }]
  assert.equal(inspect(config, { ...empty, apps }), undefined)
})
