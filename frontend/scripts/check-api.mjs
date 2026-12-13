import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

import { load } from 'js-yaml'

const openApiPath = '../backend/api/openapi.yaml'
const directory = mkdtempSync(join(tmpdir(), 'mirea-api-'))
const generated = join(directory, 'schema.d.ts')

function checkChatContract() {
  const rest = load(readFileSync(openApiPath, 'utf8'))
  const socket = load(readFileSync('../backend/api/chat.asyncapi.yaml', 'utf8'))
  const channel = socket.channels.chat

  assert.equal(socket['x-openapi'], './openapi.yaml#/paths/~1ws~1chat/get')
  assert.ok(rest.paths['/ws/chat'].get.responses['101'], 'OpenAPI must describe the WS upgrade')
  assert.equal(channel.address, `${rest.servers[0].url}/ws/chat`)
  assert.equal(channel.bindings.ws.method, 'GET')
  assert.equal(
    socket.components.securitySchemes.sessionCookie.name,
    rest.components.securitySchemes.sessionCookie.name,
  )

  const declaredMessages = new Set()
  for (const [operationName, action] of [
    ['receiveCommands', 'receive'],
    ['sendEvents', 'send'],
  ]) {
    const operation = socket.operations[operationName]
    assert.equal(operation.action, action)
    assert.equal(operation.channel.$ref, '#/channels/chat')
    assert.ok(operation.messages.length > 0, operationName)
    for (const reference of operation.messages) {
      const name = reference.$ref.split('/').at(-1)
      assert.equal(reference.$ref, `#/channels/chat/messages/${name}`)
      declaredMessages.add(name)
      const message = socket.components.messages[name]
      assert.equal(channel.messages[name].$ref, `#/components/messages/${name}`)
      const { payload } = message
      assert.equal(payload.additionalProperties, false)
      assert.ok(payload.required.includes('type') && payload.required.includes('payload'), name)
      const correlated = action === 'receive' || name === 'messageAck'
      assert.equal(payload.required.includes('request_id'), correlated, name)
      assert.equal(
        Object.hasOwn(payload.properties, 'request_id'),
        correlated || name === 'error',
        name,
      )
    }
  }
  assert.deepEqual(declaredMessages, new Set(Object.keys(channel.messages)))
}

try {
  execFileSync('openapi-typescript', [openApiPath, '-o', generated], {
    stdio: 'inherit',
  })

  if (!readFileSync(generated).equals(readFileSync('src/shared/api/generated/schema.d.ts'))) {
    console.error('API types are stale. Run npm run api:generate.')
    process.exitCode = 1
  }
  checkChatContract()
} finally {
  rmSync(directory, { recursive: true, force: true })
}
