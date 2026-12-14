"""Focused offline CD tests: fake Docker/HTTP, real shell scripts and fixture SQL."""
import importlib.util
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest
from unittest import mock

DEPLOY = Path(__file__).resolve().parents[1]
REPO = DEPLOY.parents[1]
spec = importlib.util.spec_from_file_location('demo_seed', DEPLOY / 'demo-seed.py')
seed = importlib.util.module_from_spec(spec)
spec.loader.exec_module(seed)


class ShellTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.bin = self.root / 'bin'
        self.bin.mkdir()
        self.log = self.root / 'commands'
        self.env = dict(os.environ, PATH=f'{self.bin}:{os.environ["PATH"]}',
                        DEPLOY_ROOT=str(self.root), TEST_LOG=str(self.log),
                        FAIL_ON='', HEAD_SHA='a' * 40)
        (self.bin / 'docker').write_text('''#!/bin/sh
printf '%s\n' "$*" >> "$TEST_LOG"
if [ -n "${TEST_RELEASE_LOG:-}" ]; then
  printf '%s|%s\n' "${RELEASE:-}" "${IMAGE_PREFIX:-}" >> "$TEST_RELEASE_LOG"
fi
case "$*" in *"config --format json"*) printf '%s\n' '{"services":{"caddy":{"environment":{"APP_DOMAIN":"test.example.org"}}}}';; esac
if [ -n "$FAIL_ON" ]; then case "$*" in *"$FAIL_ON"*) exit 1;; esac; fi
''')
        (self.bin / 'curl').write_text('''#!/bin/sh
cat >/dev/null
printf '{"object":{"sha":"%s"}}' "$HEAD_SHA"
''')
        for p in self.bin.iterdir():
            p.chmod(0o700)
        self.config = self.root / 'config'
        self.config.mkdir()
        shutil.copy(DEPLOY / 'production.sh', self.config)
        (self.config / '.env').touch()
        (self.config / 'compose.yaml').touch()

    def production(self, mode=None, **extra):
        return subprocess.run(['bash', str(self.config / 'production.sh')] + ([mode] if mode else []),
                              env=dict(self.env, **extra), capture_output=True, text=True)

    def test_parallel_manual_deployment_is_rejected_before_docker(self):
        import fcntl
        with (self.root / '.production.lock').open('w') as held:
            fcntl.flock(held, fcntl.LOCK_EX | fcntl.LOCK_NB)
            result = self.production()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('Another production operation is running', result.stderr)
        self.assertFalse(self.log.exists())

    def test_master_push_selects_all_ci_pipelines(self):
        source = (REPO / '.github/workflows/ci.yml').read_text()
        body = source.split('      - name: Select required pipelines', 1)[1].split('        run: |\n', 1)[1]
        script = []
        for line in body.splitlines():
            if line and not line.startswith('          '):
                break
            script.append(line[10:])
        output = self.root / 'github-output'
        result = subprocess.run(['bash', '-ec', '\n'.join(script)],
                                env=dict(self.env, EVENT_NAME='push', GITHUB_OUTPUT=str(output)),
                                capture_output=True, text=True)
        self.assertEqual(result.returncode, 0, result.stderr)
        for area in ['frontend', 'backend', 'openapi']:
            self.assertIn(area + '=true', output.read_text().splitlines())

    def test_staged_release_overrides_exported_shell_values(self):
        sha = 'a' * 40
        (self.config / '.release.env').write_text(f'RELEASE={sha}\nIMAGE_PREFIX=ghcr.io/owner/repo\n')
        record = self.root / 'release-env'
        self.assertEqual(self.production(RELEASE='wrong-sha', IMAGE_PREFIX='wrong-prefix', COMPOSE_PROJECT_NAME='wrong-project',
                         TEST_RELEASE_LOG=str(record)).returncode, 0)
        self.assertTrue(record.read_text().splitlines())
        self.assertEqual(set(record.read_text().splitlines()), {sha + '|ghcr.io/owner/repo'})
        self.assertTrue(all('compose --project-name mirea-match-production ' in line for line in self.log.read_text().splitlines()))

    def test_migrations_precede_app_and_pull_precedes_stop(self):
        self.assertEqual(self.production().returncode, 0)
        lines = self.log.read_text().splitlines()
        pull = next(i for i, x in enumerate(lines) if ' pull ' in x)
        stop = next(i for i, x in enumerate(lines) if ' stop ' in x)
        launch = next(i for i, x in enumerate(lines) if 'up -d --no-deps --no-build' in x)
        self.assertLess(pull, stop)
        for name in ['auth', 'match', 'chat', 'profile', 'event', 'notification', 'moderation']:
            index = next(i for i, x in enumerate(lines) if f'--exit-code-from migrate-{name} ' in x)
            self.assertLess(stop, index)
            self.assertLess(index, launch)
        self.assertIn('/ready', lines[-2])

    def test_migration_failure_leaves_app_stopped(self):
        result = self.production(FAIL_ON='--exit-code-from migrate-notification')
        self.assertNotEqual(result.returncode, 0)
        self.assertNotIn('up -d --no-deps --no-build', self.log.read_text())
        self.assertNotIn('--exit-code-from migrate-moderation', self.log.read_text())

    def test_pull_failure_keeps_current_running(self):
        self.assertNotEqual(self.production(FAIL_ON=' pull ').returncode, 0)
        self.assertNotIn(' stop ', self.log.read_text())

    def test_rollback_requires_review_and_never_runs_migrations(self):
        self.assertNotEqual(self.production('rollback').returncode, 0)
        self.assertFalse(self.log.exists())
        self.assertEqual(self.production('rollback', ROLLBACK_SCHEMA_COMPATIBLE='1').returncode, 0)
        self.assertNotIn('migrate-', self.log.read_text())
        self.assertNotIn(' down', self.log.read_text())

    def stage(self, sha, sequence):
        path = self.root / 'incoming' / f'{sha}-{sequence}' / 'frontend/deploy'
        path.mkdir(parents=True)
        (path / 'production.sh').write_text('#!/bin/sh\ntest "${SIMULATE_FAILURE:-0}" = 0\n')

    def remote(self, sha='a' * 40, sequence='10', **extra):
        return subprocess.run(['bash', str(DEPLOY / 'remote-deploy.sh'), sha, 'owner/repo',
                               sequence, 'ghcr.io/owner/repo'], input='short-lived-test-token\n',
                              env=dict(self.env, **extra), capture_output=True, text=True)

    def test_stale_master_never_deploys(self):
        result = self.remote(HEAD_SHA='b' * 40)
        self.assertEqual(result.returncode, 0)
        self.assertFalse((self.root / 'current').exists())
        self.assertFalse((self.root / 'last-attempt').exists())

    def test_older_sequence_never_deploys(self):
        (self.root / 'last-attempt').write_text('11\n')
        self.assertEqual(self.remote().returncode, 0)
        self.assertFalse((self.root / 'deploying').exists())

    def test_success_preserves_previous_and_never_changes_server_env(self):
        old = 'releases/' + 'b' * 40
        (self.root / 'current').symlink_to(old)
        (self.root / '.env').write_text('SECRET=preserved\n')
        self.stage('a' * 40, '10')
        self.assertEqual(self.remote().returncode, 0)
        self.assertEqual(os.readlink(self.root / 'previous'), old)
        self.assertEqual(os.readlink(self.root / 'current'), 'releases/' + 'a' * 40)
        self.assertEqual((self.root / '.env').read_text(), 'SECRET=preserved\n')

    def test_failure_retains_current_without_automatic_rollback(self):
        old = 'releases/' + 'b' * 40
        (self.root / 'current').symlink_to(old)
        self.stage('a' * 40, '10')
        self.assertNotEqual(self.remote(SIMULATE_FAILURE='1').returncode, 0)
        self.assertEqual(os.readlink(self.root / 'current'), old)
        self.assertTrue((self.root / 'failed-release').exists())
        self.assertFalse((self.root / 'previous').exists())

    def test_operator_rollback_after_failure_uses_last_success_without_migrations(self):
        sha = 'b' * 40
        config = self.root / 'releases' / sha / 'frontend/deploy'
        config.mkdir(parents=True)
        shutil.copy(DEPLOY / 'production.sh', config)
        (config / '.release.env').write_text('RELEASE=' + sha + '\n')
        (self.root / '.env').touch()
        (self.root / 'current').symlink_to('releases/' + sha)
        (self.root / 'previous').symlink_to('releases/' + 'c' * 40)
        (self.root / 'failed-release').write_text('a' * 40)
        result = subprocess.run(['bash', str(DEPLOY / 'rollback.sh')],
                                env=dict(self.env, ROLLBACK_SCHEMA_COMPATIBLE='1'),
                                capture_output=True, text=True)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(os.readlink(self.root / 'current'), 'releases/' + sha)
        self.assertFalse((self.root / 'failed-release').exists())
        self.assertNotIn('migrate-', self.log.read_text())
        self.assertNotIn('kafka-init', self.log.read_text())
        self.assertIn('start --wait', self.log.read_text())


class SeedTests(unittest.TestCase):
    def test_photo_missing_existing_and_transport_error(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)
            log = path / 'copies'
            mc = path / 'mc'
            mc.write_text('''#!/bin/sh
case "$1" in
  alias) exit 0 ;;
  stat)
    if [ "$MC_STATUS" = existing ]; then exit 0; fi
    printf '%s\\n' "$MC_STATUS"
    exit 1 ;;
  cp) printf 'copy\\n' >> "$MC_COPY_LOG" ;;
  *) exit 1 ;;
esac
''')
            mc.chmod(0o700)
            env = dict(os.environ, PATH=f'{path}:{os.environ["PATH"]}',
                       MINIO_ROOT_USER='test', MINIO_ROOT_PASSWORD='test',
                       MINIO_BUCKET_NAME='test', MC_COPY_LOG=str(log))
            missing = '{"status":"error","error":{"cause":{"message":"Object does not exist","error":{}}}}'
            result = subprocess.run(['sh', '-s'], input=seed.photo_upload_script(), text=True,
                                    env=dict(env, MC_STATUS=missing), capture_output=True)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(len(log.read_text().splitlines()), 6)
            log.unlink()
            result = subprocess.run(['sh', '-s'], input=seed.photo_upload_script(), text=True,
                                    env=dict(env, MC_STATUS='existing'), capture_output=True)
            self.assertEqual(result.returncode, 0)
            self.assertFalse(log.exists())
            result = subprocess.run(['sh', '-s'], input=seed.photo_upload_script(), text=True,
                                    env=dict(env, MC_STATUS='{"error":{"message":"Access denied"}}'), capture_output=True)
            self.assertNotEqual(result.returncode, 0)
            self.assertFalse(log.exists())

    def test_admin_password_follows_role_when_fixture_order_changes(self):
        import re
        source = seed.demo_up(next((seed.FIXTURES / 'auth').glob('*.sql')).read_text())
        source = source.replace("'student',", "'SWAP',", 1).replace("'admin',", "'student',", 1).replace("'SWAP',", "'admin',", 1)
        with mock.patch.object(seed, 'demo_up', return_value=source):
            sql = seed.auth_sql('common-test-password', 'separate-admin-password')
        entries = re.findall(r"'(student|teacher|admin)', 'pbkdf2-sha256\$600000\$([a-f0-9]{32})\$([a-f0-9]{64})", sql)
        self.assertEqual(len(entries), 7)
        for role, salt, key in entries:
            password = b'separate-admin-password' if role == 'admin' else b'common-test-password'
            self.assertEqual(seed.hashlib.pbkdf2_hmac('sha256', password, bytes.fromhex(salt), 600_000, 32).hex(), key)

    def test_password_hash_matches_auth(self):
        import hashlib
        value = seed.password_hash('a-unique-test-password')
        algorithm, iterations, salt, key = value.split('$')
        self.assertEqual((algorithm, iterations), ('pbkdf2-sha256', '600000'))
        self.assertEqual(len(bytes.fromhex(salt)), 16)
        self.assertEqual(hashlib.pbkdf2_hmac('sha256', b'a-unique-test-password',
                         bytes.fromhex(salt), 600_000, 32).hex(), key)

    def test_demo_requires_opt_in_before_docker(self):
        env = dict(os.environ)
        env.pop('DEMO_SEED', None)
        result = subprocess.run(['python3', str(DEPLOY / 'demo-seed.py')], env=env,
                                capture_output=True, text=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('DEMO_SEED=1', result.stderr)

    def test_separate_admin_password_and_fixture_namespaces(self):
        import hashlib
        import re
        sql = seed.auth_sql('common-test-password', 'separate-admin-password')
        hashes = re.findall(r'pbkdf2-sha256\$600000\$([a-f0-9]{32})\$([a-f0-9]{64})', sql)
        self.assertEqual(len(hashes), 7)
        for index, (salt, key) in enumerate(hashes):
            password = b'separate-admin-password' if index == 6 else b'common-test-password'
            self.assertEqual(hashlib.pbkdf2_hmac('sha256', password, bytes.fromhex(salt), 600_000, 32).hex(), key)
        self.assertNotIn('@dev.mirea.test', sql)
        self.assertNotIn('de000000-', sql)
        self.assertIn('ON CONFLICT DO NOTHING', sql)
        self.assertNotIn('common-test-password', sql)
        self.assertNotIn('-- +goose Down', sql)


if __name__ == '__main__':
    unittest.main()
