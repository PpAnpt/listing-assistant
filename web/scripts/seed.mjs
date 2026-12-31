// Adds local demo data: npm run seed
// The work is done by api/cmd/seed, run in Docker like the rest of the Go code.
import { spawnSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { parseArgs, parseEnv } from 'node:util'

const root = join(import.meta.dirname, '..', '..')

function readEnv(path) {
  try {
    return parseEnv(readFileSync(join(root, path), 'utf8'))
  } catch (error) {
    if (error.code === 'ENOENT') return {}
    throw error
  }
}

function fail(message) {
  console.error(`seed: ${message}`)
  process.exit(1)
}

// The port the web app's dev server is set to use for the API, if any.
function webApiPort() {
  const target = readEnv('web/.env.local').VITE_API_TARGET
  if (!target) return undefined
  const url = new URL(target)
  if (!['localhost', '127.0.0.1', '[::1]'].includes(url.hostname)) {
    fail(`refusing to seed: VITE_API_TARGET in web/.env.local is not local (${url.hostname})`)
  }
  return url.port || '80'
}

function port(name, value) {
  if (!/^\d{1,5}$/.test(value) || Number(value) < 1 || Number(value) > 65535) {
    fail(`${name} must be a port number, got "${value}"`)
  }
  return value
}

let options
try {
  options = parseArgs({ options: { 'db-port': { type: 'string' }, 'api-port': { type: 'string' } } }).values
} catch (error) {
  fail(`${error.message}\nSet SEED_DB_PORT and SEED_API_PORT instead if your shell drops the "--".`)
}

const dbPort = port(
  'database port',
  options['db-port'] || process.env.SEED_DB_PORT || readEnv('.env').DB_PORT || '5433',
)
const apiPort = port('API port', options['api-port'] || process.env.SEED_API_PORT || webApiPort() || '8080')
console.log(`Seeding the database on port ${dbPort}, API on port ${apiPort}`)

// Only api/ is mounted, so the repository's .env (and any Gemini key) is not visible to the seed.
const result = spawnSync(
  'docker',
  [
    'run', '--rm', '--init',
    '--add-host=host.docker.internal:host-gateway',
    '-v', `${join(root, 'api')}:/src:ro`,
    '-v', 'listing-seed-gomod:/go/pkg/mod',
    '-v', 'listing-seed-gocache:/root/.cache/go-build',
    '-w', '/src',
    '-e', `DATABASE_URL=postgres://app:app@host.docker.internal:${dbPort}/listing?sslmode=disable`,
    '-e', `SEED_API_URL=http://host.docker.internal:${apiPort}`,
    'golang:1.27', 'go', 'run', './cmd/seed',
  ],
  { stdio: 'inherit' },
)
if (result.error) fail(`could not start Docker: ${result.error.message}`)
process.exit(result.status ?? 1)
