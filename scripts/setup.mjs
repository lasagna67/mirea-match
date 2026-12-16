import { randomBytes } from 'node:crypto'
import { existsSync, globSync, readFileSync, writeFileSync } from 'node:fs'

const templates = ['backend/.env.example', ...globSync('backend/services/*/.env.example')]

for (const template of templates) {
  const target = template.slice(0, -'.example'.length)
  if (existsSync(target)) continue

  let env = readFileSync(template, 'utf8').replaceAll('\r\n', '\n')
  if (target === 'backend/.env') {
    env = env.replace(
      /^(POSTGRES_PASSWORD|\w+_DB_PASSWORD|MINIO_ROOT_USER|MINIO_ROOT_PASSWORD)=$/gm,
      (_, name) => `${name}=${randomBytes(16).toString('hex')}`,
    )
  }
  env = env.replace(
    /^API_GATEWAY_AUTH_ALLOWED_ORIGINS=$/m,
    'API_GATEWAY_AUTH_ALLOWED_ORIGINS=http://localhost:5173,http://127.0.0.1:5173',
  )
  writeFileSync(target, env, { flag: 'wx', mode: 0o600 })
  console.log(`Created ${target}`)
}
