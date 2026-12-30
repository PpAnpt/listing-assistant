// Starts a throwaway database and a mock-mode API for the end-to-end test. Run by Playwright.
import { execFileSync, spawn } from 'node:child_process'
import { join } from 'node:path'
import { API_CONTAINER, API_PORT, COMPOSE_PROJECT, DB_PORT } from './ports.ts'

const root = join(import.meta.dirname, '..', '..')

execFileSync('docker', ['compose', '-p', COMPOSE_PROJECT, 'up', '-d', '--wait', 'db'], {
  cwd: root,
  env: { ...process.env, DB_PORT: String(DB_PORT) },
  stdio: 'inherit',
})

// Only api/ is mounted, so the repository's .env (and any Gemini key) is not visible to the API.
const api = spawn(
  'docker',
  [
    'run', '--rm', '--init', '--name', API_CONTAINER,
    '-p', `${API_PORT}:8080`,
    '--add-host=host.docker.internal:host-gateway',
    '-v', `${join(root, 'api')}:/src:ro`,
    '-v', 'listing-e2e-gomod:/go/pkg/mod',
    '-w', '/src',
    '-e', 'AI_MODE=mock',
    '-e', 'PORT=8080',
    '-e', `DATABASE_URL=postgres://app:app@host.docker.internal:${DB_PORT}/listing?sslmode=disable`,
    'golang:1.27', 'go', 'run', '.',
  ],
  { stdio: 'inherit' },
)
api.on('exit', (code) => process.exit(code ?? 1))
