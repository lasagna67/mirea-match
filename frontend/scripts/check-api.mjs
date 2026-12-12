import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

const directory = mkdtempSync(join(tmpdir(), 'mirea-api-'))
const generated = join(directory, 'schema.d.ts')

try {
  execFileSync('openapi-typescript', ['../backend/api/openapi.yaml', '-o', generated], {
    stdio: 'inherit',
  })

  if (!readFileSync(generated).equals(readFileSync('src/shared/api/generated/schema.d.ts'))) {
    console.error('API types are stale. Run npm run api:generate.')
    process.exitCode = 1
  }
} finally {
  rmSync(directory, { recursive: true, force: true })
}
