import hashlib
import json
import os
from pathlib import Path
import secrets
import subprocess


CLEAN_USERS = {number: f"sim-clean-{number:02d}@example.test" for number in range(1, 6)}
CANDIDATES = {number: f"sim-profile-{number - 100:03d}@example.test" for number in range(101, 201)}
CREDENTIALS = Path(".usersloadsim-credentials.json")


def load_passwords():
    emails = CLEAN_USERS | CANDIDATES
    try:
        fd = os.open(CREDENTIALS, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    except FileExistsError:
        passwords = json.loads(CREDENTIALS.read_text())
        if not isinstance(passwords, dict) or passwords.keys() != set(emails.values()) or not all(
            isinstance(value, str) and 8 <= len(value) <= 128 for value in passwords.values()
        ):
            raise SystemExit(f"Unexpected account list or password format in {CREDENTIALS}")
    else:
        passwords = {email: secrets.token_urlsafe(24) for email in emails.values()}
        with os.fdopen(fd, "w") as credentials:
            json.dump(passwords, credentials, indent=2)
            credentials.write("\n")

    return {number: passwords[email] for number, email in emails.items()}


def hash_password(password):
    salt = secrets.token_bytes(16)
    key = hashlib.pbkdf2_hmac("sha256", password.encode(), salt, 600_000, dklen=32)
    return f"pbkdf2-sha256$600000${salt.hex()}${key.hex()}"


def migrate(service, database_password, hashes=None):
    env = {**os.environ, "PGPASSWORD": database_password}
    command = [
        "docker", "compose", "run", "--rm", "-T",
        "-e", f"PGUSER={service}_user",
        "-e", f"PGDATABASE={service}_db",
        "-e", "PGPASSWORD",
        "-v", f"./infrastructure/usersloadsim/{service}:/migrations/usersloadsim:ro",
    ]
    if hashes is not None:
        env["USERSLOADSIM_HASHES"] = json.dumps(hashes)
        command.extend(["-e", "USERSLOADSIM_HASHES"])
    command.extend([
        "goose", "-dir", "/migrations/usersloadsim", "-table", "goose_usersloadsim_version", "up",
    ])
    subprocess.run(command, env=env, check=True)


def main():
    database_passwords = {service: os.getenv(f"{service.upper()}_DB_PASSWORD") for service in ("profile", "auth")}
    if not all(database_passwords.values()):
        raise SystemExit("Set PROFILE_DB_PASSWORD and AUTH_DB_PASSWORD before running usersloadsim")

    passwords = load_passwords()
    hashes = {number: hash_password(password) for number, password in passwords.items()}
    migrate("profile", database_passwords["profile"])
    migrate("auth", database_passwords["auth"], hashes)
    print(f"Loaded {len(CLEAN_USERS)} clean accounts and {len(CANDIDATES)} filled profiles.")
    print(f"Logins and passwords: {CREDENTIALS.resolve()}")


if __name__ == "__main__":
    main()
