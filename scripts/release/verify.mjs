import assert from 'node:assert/strict'
import { createHash, createPublicKey, verify } from 'node:crypto'

export function expectedNames(version) {
  const dmg = `ugitgo-v${version}-macos-universal.dmg`
  return [dmg, dmg + '.sha256', `ugitgo-${version}-darwin-universal.tar.gz`, 'update-darwin-universal.json', 'SHA256SUMS']
}

// Recheck the bytes served by GitHub, including both MyGo update signatures.
// Only the signing machine handles Developer ID, notary and update credentials.
export function verifyAssets(config, assets, download) {
  const { identifier, version, updates } = config
  const names = expectedNames(version)
  const [dmg, checksum, archive, manifest, sums] = names
  assert.deepEqual(assets.map(a => a.name).sort(), [...names].sort())
  const hashes = new Map()
  const metadata = new Map()
  for (const asset of assets) {
    assert.equal(asset.state, 'uploaded')
    const bytes = download(asset)
    assert.equal(bytes.length, asset.size)
    assert.ok(bytes.length > 0)
    const hash = createHash('sha256').update(bytes).digest('hex')
    assert.equal(asset.digest, 'sha256:' + hash, asset.name)
    hashes.set(asset.name, hash)
    if (asset.name !== dmg && asset.name !== archive) metadata.set(asset.name, bytes.toString().trim())
  }
  const line = name => hashes.get(name) + '  ' + name
  assert.equal(metadata.get(checksum), line(dmg))
  assert.deepEqual(metadata.get(sums).split(/\r?\n/).sort(), names.slice(0, 4).map(line).sort())
  const feed = JSON.parse(metadata.get(manifest))
  assert.equal(feed.version, version)
  assert.equal(feed.url, `https://github.com/${updates.github}/releases/download/v${version}/${archive}`)
  assert.equal(feed.size, assets.find(a => a.name === archive).size)
  const key = createPublicKey({ format: 'jwk', key: {
    kty: 'OKP', crv: 'Ed25519', x: Buffer.from(updates.publicKey, 'base64').toString('base64url'),
  } })
  const hex = hashes.get(archive)
  const statement = ['mygo-update-file-2', 'app ' + identifier, 'kind archive',
    'target darwin-universal', 'version ' + version, 'from ', 'sha256 ' + hex, ''].join('\n')
  assert.ok(verify(null, Buffer.from(hex, 'hex'), key, Buffer.from(feed.signature, 'base64')), 'archive signature')
  assert.ok(verify(null, Buffer.from(statement), key, Buffer.from(feed.signature2, 'base64')), 'update statement')
}
