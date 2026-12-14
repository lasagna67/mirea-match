#!/usr/bin/env python3
"""Manually seed the hackathon demo using existing fixtures and Auth's hash format."""
import fcntl
import hashlib
import os
from pathlib import Path
import re
import secrets
import subprocess
import sys

HERE = Path(__file__).resolve().parent
FIXTURES = HERE.parents[1] / 'backend/infrastructure/dev-seed'


def password_hash(password):
    """Match Auth PBKDF2-SHA256 with a fresh salt for every account."""
    salt = secrets.token_bytes(16)
    key = hashlib.pbkdf2_hmac('sha256', password.encode(), salt, 600_000, 32)
    return f'pbkdf2-sha256$600000${salt.hex()}${key.hex()}'


def demo_up(source):
    """Reuse fixture SQL without its local version table or irreversible Down section."""
    sql = source.split('-- +goose Down', 1)[0]
    sql = '\n'.join(line for line in sql.splitlines() if not line.startswith('--'))
    return (sql.replace('de000000-', 'da000000-').replace('de100000-', 'da100000-')
            .replace('@dev.mirea.test', '@demo.mirea.test')
            .replace('photo-dev-seed.jpg', 'photo-demo-seed.jpg')
            .replace('Dev-анкета:', 'Демо-анкета:'))


def auth_sql(common_password, admin_password):
    sql = demo_up(next((FIXTURES / 'auth').glob('*.sql')).read_text())
    count = 0
    admins = 0

    def replace_hash(match):
        nonlocal count, admins
        count += 1
        is_admin = match.group('role') == 'admin'
        admins += int(is_admin)
        return match.group('prefix') + password_hash(admin_password if is_admin else common_password)

    sql = re.sub(r"(?P<prefix>'(?P<role>student|teacher|admin)', ')"
                 r"pbkdf2-sha256\$600000\$[0-9a-f]{32}\$[0-9a-f]{64}", replace_hash, sql)
    if count != 7 or admins != 1:
        raise ValueError('Dev fixture layout changed; review demo seed before running')
    return sql


def photo_upload_script():
    """Only a confirmed missing object may be uploaded; transport errors fail closed."""
    # Reuse fixture photo and object layout. Reserve a separate demo UUID namespace.
    upload = (FIXTURES / 'upload-photos.sh').read_text()
    upload = upload.replace('de000000-', 'da000000-').replace('photo-dev-seed.jpg', 'photo-demo-seed.jpg')
    # A transport/auth error must never be treated as an absent object.
    stat_check = 'if ! mc stat "$object" >/dev/null 2>&1; then'
    if stat_check not in upload:
        raise ValueError('Dev photo fixture changed; review demo seed before running')
    upload = upload.replace(stat_check, '''if status=$(mc stat --json "$object" 2>/dev/null); then
    continue
else
    case "$status" in
      *'"cause":{"message":"Object does not exist","error":{}}'*|*'"Code":"NoSuchKey"'*|*'"Code": "NoSuchKey"'*|*'"code":"NoSuchKey"'*|*'"code": "NoSuchKey"'*) ;;
      *) exit 1 ;;
    esac''')
    return upload


def main():
    if os.environ.get('DEMO_SEED') != '1':
        raise ValueError('Explicit DEMO_SEED=1 is required')
    common = os.environ.get('DEMO_PASSWORD', '')
    admin = os.environ.get('DEMO_ADMIN_PASSWORD', '')
    if not all(12 <= len(p) <= 128 for p in (common, admin)) or common == admin:
        raise ValueError('Set distinct DEMO_PASSWORD and DEMO_ADMIN_PASSWORD (12–128 characters)')
    os.environ.pop('DEMO_PASSWORD', None)
    os.environ.pop('DEMO_ADMIN_PASSWORD', None)
    env_file = Path(os.environ.get('ENV_FILE', HERE / '.env')).resolve()
    root = Path(os.environ.get('DEPLOY_ROOT', '/srv/mirea-match'))
    lock_path = Path(os.environ.get('PRODUCTION_LOCK_FILE', root / '.production.lock'))
    with lock_path.open('w') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        dc = ['docker', 'compose', '--project-name', 'mirea-match-production', '--env-file', str(env_file)]
        if (HERE / '.release.env').exists():
            dc += ['--env-file', str(HERE / '.release.env')]
        dc += ['-f', str(HERE / 'compose.yaml')]

        def run(args, data=None):
            # Never log SQL, hashes, credentials or command output on errors.
            result = subprocess.run(dc + args, input=data, text=True, capture_output=True)
            if result.returncode:
                raise RuntimeError(f'Demo seed {args[0]} step failed; existing rows were not overwritten. Check infrastructure/catalog readiness.')
            return result.stdout

        run(['config', '--quiet'])
        run(['exec', '-T', 'api-gateway', 'wget', '-q', '-O', '/dev/null', 'http://127.0.0.1:8080/ready'])
        sql = auth_sql(common, admin)
        # Do not forward demo passwords into any container process environment.
        run(['exec', '-T', 'postgres', 'psql', '-X', '-q', '-v', 'ON_ERROR_STOP=1',
             '--single-transaction', '-U', 'auth_user', '-d', 'auth_db'], sql)
        upload = photo_upload_script()
        run(['run', '--rm', '--no-deps', '-T', '-v', f'{FIXTURES}:/dev-seed:ro',
             '--entrypoint', '/bin/sh', 'minio-init', '-s'], upload)
        sql = demo_up(next((FIXTURES / 'profile').glob('*.sql')).read_text())
        run(['exec', '-T', 'postgres', 'psql', '-X', '-q', '-v', 'ON_ERROR_STOP=1',
             '--single-transaction', '-U', 'profile_user', '-d', 'profile_db'], sql)
        print('Demo seed complete: 5 students (student5 INCOMPLETE), teacher, admin; existing data preserved.')


if __name__ == '__main__':
    try:
        main()
    except (ValueError, RuntimeError, OSError) as exc:
        print(str(exc), file=sys.stderr)
        sys.exit(1)
