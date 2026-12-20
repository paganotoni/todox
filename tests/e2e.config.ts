import { execFile } from 'node:child_process';
import { mkdtemp, rm } from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { DatabaseSync } from 'node:sqlite';
import { promisify } from 'node:util';
import { defineConfig, defineService } from 'e2e';
import { web } from '@e2e-dev/web';

const execFileAsync = promisify(execFile);
const repoRoot = path.resolve(import.meta.dirname, '..');

const db = defineService({
  async *start({ signal }) {
    const tmpDir = await mkdtemp(path.join(os.tmpdir(), 'todox-e2e-'));
    const dbPath = path.join(tmpDir, 'database.db');

    try {
      await execFileAsync('go', ['run', './cmd/migrate'], {
        cwd: repoRoot,
        env: { ...process.env, DATABASE_URL: dbPath },
        signal,
      });

      yield {
        path: dbPath,
        reset: () => {
          const conn = new DatabaseSync(dbPath);
          try {
            conn.exec('DELETE FROM todos');
          } finally {
            conn.close();
          }
        },
      };
    } finally {
      await rm(tmpDir, { recursive: true, force: true });
    }
  },
});

export default defineConfig({
  tests: '*.e2e.ts',
  workers: 1,
  services: { db },
  targets: [
    {
      engine: web(),
      app: {
        url: 'http://127.0.0.1:0',
        readyUrl: 'http://127.0.0.1:{port}/up',
        command: {
          executable: 'go',
          args: ['run', './cmd/app'],
          cwd: '..',
          env: ({ services }) => ({
            HOST: '127.0.0.1',
            PORT: '{port}',
            DATABASE_URL: services.db.path,
          }),
          inheritEnv: ['GOPATH', 'GOMODCACHE', 'GOCACHE', 'CGO_ENABLED', 'CC'],
          log: '.e2e/logs/app.log',
        },
      },
    },
  ],
});
