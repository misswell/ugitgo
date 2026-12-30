import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { setTimeout as sleep } from 'node:timers/promises'
import { expectedNames, verifyAssets } from './verify.mjs'

const { GITHUB_REPOSITORY: repo, GITHUB_SHA: sha, GITHUB_REF_NAME: tag } = process.env
const config = JSON.parse(readFileSync('mygo.json'))
assert.equal(repo, 'misswell/ugitgo')
assert.equal(config.updates.github, repo)
assert.equal(process.env.GITHUB_REF_TYPE, 'tag')
assert.equal(process.env.GITHUB_EVENT_NAME, 'push')
assert.match(tag, /^v\d+\.\d+\.\d+$/)
assert.equal(tag, 'v' + config.version)
assert.equal(execFileSync('git', ['rev-parse', 'HEAD'], { encoding: 'utf8' }).trim(), sha)

const notes = readFileSync('scripts/release/notes.md', 'utf8').trim()
const title = `ugitgo ${tag} macOS Universal 正式版`
function api(path, method, data) {
  const args = ['api', `repos/${repo}/${path}`]
  if (method) args.push('--method', method, '--input', '-')
  return JSON.parse(execFileSync('gh', args, { input: JSON.stringify(data), encoding: 'utf8' }))
}
function checkDraft(release) {
  assert.equal(release.draft, true, 'Refusing to change an existing public release')
  assert.equal(release.prerelease, false)
  assert.equal(release.tag_name, tag)
  assert.equal(release.target_commitish, sha)
  assert.equal(release.name, title)
  assert.equal(release.body.trim(), notes)
}
assert.equal(api('commits/' + tag).sha, sha)
const existing = api('releases?per_page=100').filter(r => r.tag_name === tag)
assert.ok(existing.length <= 1)
const draft = existing[0] ?? api('releases', 'POST', {
  tag_name: tag, target_commitish: sha, name: title, body: notes, draft: true, prerelease: false,
})
checkDraft(draft)
const path = 'releases/' + draft.id
console.log(`Draft ${draft.id} ready. Waiting for the notarized assets for ${sha}.`)

// The signing machine uploads SHA256SUMS last. A timeout leaves a resumable draft.
const names = expectedNames(config.version)
const deadline = Date.now() + 90 * 60_000
for (;;) {
  const release = api(path)
  checkDraft(release)
  assert.ok(release.assets.every(a => names.includes(a.name)), 'Unexpected draft asset')
  if (release.assets.length === names.length && release.assets.every(a => a.state === 'uploaded' && a.digest)) {
    verifyAssets(config, release.assets, asset => execFileSync('gh', [
      'api', `repos/${repo}/releases/assets/${asset.id}`, '-H', 'Accept: application/octet-stream',
    ], { maxBuffer: 256 * 1024 * 1024 }))
    const latest = api(path)
    checkDraft(latest)
    const ids = r => r.assets.map(a => [a.id, a.digest]).sort()
    assert.deepEqual(ids(latest), ids(release))
    assert.equal(api('commits/' + tag).sha, sha)
    console.log('Five digests, checksums, version, download URL and both update signatures verified.')
    const published = api(path, 'PATCH', { draft: false, prerelease: false, make_latest: 'true' })
    assert.equal(published.draft, false)
    assert.equal(published.prerelease, false)
    assert.equal(published.tag_name, tag)
    assert.equal(published.id, draft.id)
    console.log(published.html_url)
    break
  }
  assert.ok(Date.now() < deadline, 'Signing handoff timed out')
  await sleep(60_000)
}
