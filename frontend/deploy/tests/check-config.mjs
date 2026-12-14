import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import vm from 'node:vm'
import yaml from 'js-yaml'

const read = (path) =>
  yaml.load(readFileSync(fileURLToPath(new URL(path, import.meta.url)), 'utf8'))
const ci = read('../../../.github/workflows/ci.yml')
const publish = read('../../../.github/workflows/publish.yml')
const deploy = read('../../../.github/workflows/deploy.yml')
const compose = read('../compose.yaml')
const evaluate = (condition, context) => vm.runInNewContext(condition, context)
const context = (event, branch = 'master', gate = 'success', enabled = 'true') => ({
  github: { event_name: event, ref: `refs/heads/${branch}` },
  needs: { gate: { result: gate }, publish: { result: gate } },
  vars: { DEPLOY_ENABLED: enabled },
})
for (const event of ['pull_request', 'merge_group', 'workflow_dispatch']) {
  assert.equal(evaluate(ci.jobs.publish.if, context(event)), false)
  assert.equal(evaluate(deploy.jobs.production.if, context(event)), false)
}
assert.equal(evaluate(ci.jobs.publish.if, context('push')), true)
assert.equal(evaluate(ci.jobs.publish.if, context('push', 'feature')), false)
assert.equal(evaluate(ci.jobs.publish.if, context('push', 'master', 'failure')), false)
assert.equal(evaluate(ci.jobs.deploy.if, context('push', 'master', 'failure')), false)
for (const enabled of ['', 'false', 'TRUE']) {
  assert.equal(
    evaluate(deploy.jobs.production.if, context('push', 'master', 'success', enabled)),
    false,
  )
  assert.equal(evaluate(ci.jobs.publish.if, context('push', 'master', 'success', enabled)), true)
}
assert.equal(evaluate(deploy.jobs.production.if, context('push')), true)
assert.ok(ci.concurrency.group.includes('github.event_name'))
assert.equal(ci.jobs.publish.secrets, undefined)
assert.equal(publish.on.workflow_call.secrets, undefined)
assert.equal(deploy.on.workflow_call.secrets, undefined)
assert.equal(JSON.stringify(publish).includes('VPS_'), false)
assert.equal(ci.jobs.gate.name, 'CI Gate')
assert.equal(ci.jobs.publish.needs, 'gate')
assert.equal(ci.jobs.deploy.needs, 'publish')
assert.equal(deploy.jobs.production.environment, 'production')
assert.equal(deploy.jobs.production.concurrency['cancel-in-progress'], false)
assert.equal(evaluate(ci.concurrency['cancel-in-progress'].slice(3, -2), context('push')), false)
assert.equal(publish.jobs.images.permissions.packages, 'write')
assert.deepEqual(deploy.permissions, { contents: 'read' })
const matrix = publish.jobs.images.strategy.matrix.include
const apps = [
  'frontend',
  'api-gateway',
  'auth',
  'profile',
  'match',
  'chat',
  'event',
  'notification',
  'moderation',
]
assert.deepEqual(
  matrix.map((entry) => entry.service),
  apps,
)
for (const name of apps) {
  const service = compose.services[name]
  assert.equal(service.build, undefined)
  assert.equal(service.image, '${IMAGE_PREFIX:?required}/' + name + ':${RELEASE:?required}')
  assert.equal(service.platform, 'linux/amd64')
  if (!['frontend', 'api-gateway'].includes(name)) {
    assert.equal(service.depends_on['migrate-' + name].condition, 'service_completed_successfully')
  }
}
assert.deepEqual(
  Object.entries(compose.services)
    .filter(([, service]) => service.ports)
    .map(([name]) => name),
  ['caddy'],
)
assert.equal(compose.networks.private.internal, true)
const runtimeMemory = Object.entries(compose.services)
  .filter(([name]) => !name.startsWith('migrate-') && !name.endsWith('-init'))
  .reduce((sum, [, service]) => sum + Number.parseInt(service.mem_limit), 0)
assert.ok(runtimeMemory <= 3200)
assert.equal(JSON.stringify(compose).includes('dev-seed'), false)
assert.equal(JSON.stringify(ci).includes('demo-seed'), false)
assert.equal(JSON.stringify(deploy).includes('demo-seed.py'), false)
console.log(
  `PASS: workflow event/enable/failure scenarios; nine images; migration gates; networks; ${runtimeMemory} MiB caps`,
)
