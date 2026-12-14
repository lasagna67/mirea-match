#!/usr/bin/env python3
"""Opt-in disposable local Docker check; never uses production volumes or publishes ports."""
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
import uuid

HERE = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location('demo_seed', HERE / 'demo-seed.py')
seed = importlib.util.module_from_spec(spec)
spec.loader.exec_module(seed)


def main():
    with tempfile.TemporaryDirectory(prefix='mirea-cd-check-') as tmp:
        tmp = Path(tmp)
        env_file = tmp / 'validation.env'
        env_file.write_text('\n'.join(line + 'validation-only' if line.endswith('=') and
                            not line.startswith('NOTIFICATION_VAPID') else line
                            for line in (HERE / '.env.example').read_text().splitlines()))
        raw = subprocess.check_output(['docker', 'compose', '--env-file', str(env_file),
                                       '-f', str(HERE / 'compose.yaml'), 'config', '--format', 'json'])
        config = json.loads(raw)
        services = ['auth', 'match', 'chat', 'profile', 'event', 'notification', 'moderation']
        keep = ['postgres', 'auth-redis', 'kafka', 'kafka-init', 'minio', 'minio-init']
        keep += ['migrate-' + name for name in services]
        config['services'] = {name: config['services'][name] for name in keep}
        project = 'mirea-cd-check-' + uuid.uuid4().hex[:10]
        config['name'] = project
        # Compose config resolves volume/network names: discard those before launching!
        config['volumes'] = {name: {} for name in config['volumes']}
        config['networks'] = {'private': {'internal': True}}
        for service in config['services'].values():
            assert not service.get('ports')
        config_file = tmp / 'compose.json'
        config_file.write_text(json.dumps(config))
        dc = ['docker', 'compose', '-p', project, '-f', str(config_file)]

        def run(args, data=None, capture=False, check=True):
            return subprocess.run(dc + args, input=data, text=True, capture_output=capture, check=check)

        def sql(service, query):
            return run(['exec', '-T', 'postgres', 'psql', '-X', '-qAt', '-v', 'ON_ERROR_STOP=1',
                        '--single-transaction', '-U', service + '_user', '-d', service + '_db'],
                       data=query, capture=True).stdout.strip()

        try:
            run(['up', '-d', '--wait', '--wait-timeout', '240', 'postgres', 'auth-redis', 'kafka', 'minio'])
            run(['run', '--rm', '--no-deps', 'kafka-init'], capture=True)
            for name in services:
                for _ in range(2):
                    run(['run', '--rm', '--no-deps', 'migrate-' + name], capture=True)
            # Catalog is required BEFORE Profile starts, not only after startup seeding.
            assert int(sql('profile', 'SELECT count(*) FROM tags WHERE origin=\'SYSTEM\';')) > 100
            assert int(sql('profile', 'SELECT count(*) FROM goals WHERE origin=\'SYSTEM\';')) > 10
            assert sql('notification', 'SELECT count(*) FROM notification_categories;') == '5'
            assert sql('moderation', "SELECT count(*) FROM unnest(enum_range(NULL::report_reason));") == '5'
            auth = seed.auth_sql('temporary-demo-password', 'temporary-admin-password')
            profile = seed.demo_up(next((seed.FIXTURES / 'profile').glob('*.sql')).read_text())
            sql('auth', auth)
            sql('profile', profile)
            assert sql('auth', 'SELECT count(*) FROM users;') == '7'
            assert sql('auth', 'SELECT id FROM users ORDER BY id;') == sql('profile', 'SELECT user_id FROM profiles ORDER BY user_id;')
            assert sql('profile', 'SELECT count(*) FROM profiles;') == '7'
            assert sql('profile', 'SELECT count(*) FROM profile_photos;') == '6'
            assert sql('profile', 'SELECT count(*) FROM profile_tags;') == '12'
            assert sql('profile', 'SELECT count(*) FROM profile_goals;') == '6'
            student = 'da000000-0000-4000-8000-000000000001'
            sql('profile', f"UPDATE profiles SET description='user-edited' WHERE user_id='{student}';")
            before = sql('auth', f"SELECT password_hash FROM users WHERE id='{student}';")
            sql('auth', seed.auth_sql('changed-demo-password', 'changed-admin-password'))
            sql('profile', profile)
            assert sql('auth', f"SELECT password_hash FROM users WHERE id='{student}';") == before
            assert sql('profile', f"SELECT description FROM profiles WHERE user_id='{student}';") == 'user-edited'
            assert sql('profile', "SELECT count(*) FROM profile_photos ph JOIN profiles p ON ph.profile_id=p.id WHERE p.user_id='da000000-0000-4000-8000-000000000005';") == '0'
            # A conflicting identity must abort the whole Auth transaction.
            sql('auth', "UPDATE users SET email='collision@example.org' WHERE id='da000000-0000-4000-8000-000000000007';")
            try:
                sql('auth', auth)
            except subprocess.CalledProcessError:
                pass
            else:
                raise AssertionError('Identity collision should fail')
            run(['run', '--rm', '--no-deps', 'minio-init'], capture=True)
            # Exercise the actual seed main path against this isolated Compose. Gateway
            # readiness is stubbed only; SQL and photo operations use real PostgreSQL/MinIO.
            wrapper = tmp / 'bin'
            wrapper.mkdir()
            real_docker = subprocess.check_output(['sh', '-c', 'command -v docker'], text=True).strip()
            (wrapper / 'docker').write_text('#!/bin/sh\n' +
                'while [ "$1" != "-f" ]; do shift; done\nshift 2\n' +
                'case "$*" in "exec -T api-gateway "*) exit 0;; esac\n' +
                f'{real_docker} compose -p {project} -f {config_file} "$@" 2>{tmp}/step-errors\n')
            (wrapper / 'docker').chmod(0o700)
            # Undo collision for the real main run; this is only an isolated test DB.
            sql('auth', "UPDATE users SET email='admin@demo.mirea.test' WHERE id='da000000-0000-4000-8000-000000000007';")
            env = dict(os.environ, PATH=f'{wrapper}:{os.environ["PATH"]}',
                       DEMO_SEED='1', DEMO_PASSWORD='temporary-demo-password',
                       DEMO_ADMIN_PASSWORD='temporary-admin-password', ENV_FILE=str(env_file),
                       PRODUCTION_LOCK_FILE=str(tmp / 'lock'))
            subprocess.run(['python3', str(HERE / 'demo-seed.py')], env=env, check=True)
            # User-edited content at a reserved key must survive another seed run.
            photo_setup = 'mc alias set check http://minio:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null; '
            photo_path = '"check/$MINIO_BUCKET_NAME/avatars/user-da000000-0000-4000-8000-000000000001/photo-demo-seed.jpg"'
            run(['run', '--rm', '--no-deps', '--entrypoint', '/bin/sh', 'minio-init', '-ec',
                 photo_setup + 'printf user-edited-photo | mc pipe ' + photo_path], capture=True)
            subprocess.run(['python3', str(HERE / 'demo-seed.py')], env=env, check=True)
            saved = run(['run', '--rm', '--no-deps', '--entrypoint', '/bin/sh', 'minio-init', '-ec',
                         photo_setup + 'mc cat ' + photo_path], capture=True).stdout.strip()
            assert saved == 'user-edited-photo', 'Seed overwrote an existing photo'
            # Confirm the demo photo exists without making the bucket public.
            run(['run', '--rm', '--no-deps', '--entrypoint', '/bin/sh', 'minio-init', '-ec',
                 'mc alias set check http://minio:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null; '
                 'mc stat "check/$MINIO_BUCKET_NAME/avatars/user-da000000-0000-4000-8000-000000000001/photo-demo-seed.jpg" >/dev/null'], capture=True)
            # Check small-VPS memory caps under idle infrastructure load.
            time.sleep(5)
            ids = run(['ps', '-q'], capture=True).stdout.split()
            stats = subprocess.check_output(['docker', 'stats', '--no-stream', '--format', '{{.Name}} {{.MemUsage}}', *ids], text=True)
            print(stats)
            print('PASS: all seven migrations twice; catalogs; demo hash/profile/photo idempotency; identity collision; no build/production volumes.')
        except Exception:
            if (tmp / 'step-errors').exists():
                print((tmp / 'step-errors').read_text())
            run(['logs', '--tail', '15', 'kafka'], check=False)
            raise
        finally:
            # Delete only the uniquely named disposable resources created by this check.
            run(['down', '-v', '--remove-orphans'], check=False, capture=True)


if __name__ == '__main__':
    main()
