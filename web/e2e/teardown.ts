// Removes the test's own containers and database. Nothing else is touched.
import { execFileSync } from 'node:child_process'
import { join } from 'node:path'
import { API_CONTAINER, COMPOSE_PROJECT } from './ports.ts'

export default function teardown() {
  execFileSync('docker', ['rm', '-f', API_CONTAINER], { stdio: 'inherit' })
  execFileSync('docker', ['compose', '-p', COMPOSE_PROJECT, 'down', '-v'], {
    cwd: join(import.meta.dirname, '..', '..'),
    stdio: 'inherit',
  })
}
