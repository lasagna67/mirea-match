#!/usr/bin/env python3
"""Populate the Auth and Profile databases of an initialized Matcher Compose stack."""

from functools import cache
from getpass import GetPassWarning, getpass
import hashlib
import json
from pathlib import Path
import secrets
import subprocess
import sys
import uuid
import warnings

BACKEND = Path(__file__).resolve().parents[2]
PORTRAITS = Path(__file__).resolve().parent / "portraits"
ROLES = ("student", "teacher", "admin")

WOMEN = (
    "Анна Белова", "Мария Волкова", "София Орлова", "Алина Власова", "Полина Лебедева",
    "Виктория Миронова", "Ксения Ершова", "Ева Пахомова", "Анастасия Васильева",
    "Елизавета Крылова", "Валерия Фомина", "Дарья Семёнова", "Надежда Савельева",
    "Ирина Новикова", "Камилла Исмаилова", "Элина Ахметова", "Юлия Степанова",
    "Вера Громова", "Ника Макарова", "Олеся Борисова",
)
MEN = (
    "Иван Щербаков", "Матвей Сафонов", "Михаил Белов", "Алексей Романов", "Илья Зотов",
    "Даниил Осипов", "Роман Чернов", "Павел Котов", "Александр Зайцев", "Глеб Рожков",
    "Владислав Соболев", "Никита Марков", "Антон Быков", "Сергей Морозов", "Руслан Шарипов",
    "Амир Каримов", "Арсений Титов", "Фёдор Гусев", "Максим Киселёв", "Олег Дорофеев",
)
THEMES = (
    ("Программирование", "Go", "Делаю сервер для студенческих проектов"),
    ("Веб-разработка", "TypeScript", "Собираю интерфейсы для небольших команд"),
    ("Мобильные приложения", "Kotlin", "Пишу приложение для учёта личных расходов"),
    ("Искусственный интеллект", "Python", "Экспериментирую с моделями и набором данных"),
    ("Робототехника", "Rust", "Собираю прототип робота для кружка"),
    ("Кибербезопасность", "Linux-администрирование", "Поддерживаю учебный стенд на Linux"),
    ("Настольные игры", "React", "Разрабатываю календарь встреч для клуба"),
    ("Фотография", "Figma", "Верстаю портфолио и снимаю на прогулках"),
    ("Хакатоны", "Docker", "Готовлю окружение для командных проектов"),
    ("Спортивная аналитика", "SQL", "Собираю статистику университетских турниров"),
)
GOALS = (
    "Найти новых друзей", "Расширить круг общения",
    "Познакомиться со студентами других институтов", "Найти друзей на своём курсе",
    "Познакомиться со старшекурсниками", "Найти единомышленников по увлечениям",
)
INSTITUTES = (
    ("Институт информационных технологий", "ИКБО"),
    ("Институт искусственного интеллекта", "ИВБО"),
    ("Институт кибербезопасности и цифровых технологий", "БСБО"),
    ("Институт перспективных технологий и индустриального программирования", "ИПБО"),
)


def accounts():
    roster = [
        ("student1@production.mirea.ru", "student", "Алиса Кузьмина", "w21"),
        ("student2@production.mirea.ru", "student", "Кирилл Андреев", "m21"),
        ("student3@production.mirea.ru", "student", "Милана Зорина", "w22"),
        ("teacher@production.mirea.ru", "teacher", "Екатерина Мельникова", "w23"),
        ("admin@production.mirea.ru", "admin", "Артём Ковалёв", "m22"),
        ("egor@dev.mirea.ru", "student", "Егор Лазарев", "m23"),
        ("denis@dev.mirea.ru", "student", "Денис Крылов", "m24"),
        ("timur@dev.mirea.ru", "student", "Тимур Сафин", "m25"),
        ("artem@dev.mirea.ru", "student", "Артём Игнатьев", "m01"),
        ("kolya@dev.mirea.ru", "student", "Коля Рябов", "m02"),
        ("teacher@dev.mirea.ru", "teacher", "Наталья Сидорова", "w24"),
        ("admin@dev.mirea.ru", "admin", "Ольга Кондратьева", "w25"),
    ]
    for index, (woman, man) in enumerate(zip(WOMEN, MEN, strict=True), 1):
        roster.extend((
            (f"student{index * 2 - 1}@dev.mirea.ru", "student", woman, f"w{index:02}"),
            (f"student{index * 2}@dev.mirea.ru", "student", man, f"m{index:02}"),
        ))
    for index, (email, role, name, portrait) in enumerate(roster):
        first_name, last_name = name.split(" ", 1)
        institute, group = INSTITUTES[index // len(THEMES) % len(INSTITUTES)]
        course = index % 4 + 1
        interest, skill, project = THEMES[index % len(THEMES)]
        goal = GOALS[(index // 2 + index // len(THEMES)) % len(GOALS)]
        # Keep new IDs stable across runs and independent deployments.
        yield dict(
            id=str(uuid.uuid5(uuid.NAMESPACE_DNS, f"matcher-seed:{email}")), email=email,
            role=role, first_name=first_name, last_name=last_name, portrait=f"{portrait}.jpg",
            institute=institute, course=course, academic_group=f"{group}-{index % 10 + 1:02}-24",
            bio=f"{project}. Учусь на {course}-м курсе, интересуюсь темой «{interest.lower()}». "
                f"Моя цель — {goal[0].lower()}{goal[1:]}.",
            interest=interest, skill=skill, goal=goal,
        )


@cache
def compose_command():
    command = ["docker", "compose"]
    services = {"postgres", "auth", "profile", "minio"}
    current = subprocess.run(
        [*command, "ps", "--services", "--status", "running"],
        cwd=BACKEND, capture_output=True, text=True, check=False,
    )
    active = set(current.stdout.splitlines())
    if current.returncode == 0 and active:
        if not services <= active:
            raise RuntimeError("Start Auth, Profile, PostgreSQL and MinIO in the current stack")
        return command

    # A running stack can use a Compose file outside backend.
    labels = ("service", "project", "project.working_dir", "project.config_files",
              "project.environment_file")
    template = "|".join(f'{{{{.Label "com.docker.compose.{label}"}}}}' for label in labels)
    running = subprocess.check_output(
        ["docker", "ps", "--filter", "label=com.docker.compose.project", "--format", template],
        text=True,
    )
    by_project = {}
    for line in running.splitlines():
        service, project, directory, files, env_files = line.split("|")
        by_project.setdefault(project, {})[service] = (directory, files, env_files)
    candidates = [
        (project, stack["postgres"])
        for project, stack in by_project.items() if services <= stack.keys()
    ]
    if len(candidates) != 1:
        raise RuntimeError("Could not identify a single running Matcher Compose stack")
    project, (directory, files, env_files) = candidates[0]
    command.extend(("--project-name", project, "--project-directory", directory))
    for filename in filter(None, env_files.split(",")):
        command.extend(("--env-file", filename))
    for filename in files.split(","):
        command.extend(("-f", filename))
    return command


def compose(*args, stdin=None):
    result = subprocess.run(
        [*compose_command(), *args], cwd=BACKEND,
        input=stdin, text=True, capture_output=True, check=False,
    )
    if result.returncode:
        # psql uses terse errors so a failed insert never logs a password hash.
        raise RuntimeError(result.stderr.strip() or f"docker compose {args[0]} failed")
    return result.stdout.strip()


def sql(db, statement):
    return compose("exec", "-T", "postgres", "psql", "-XqAt", "-U", "postgres", "-d", db,
                   "-v", "ON_ERROR_STOP=1", "-v", "VERBOSITY=terse",
                   "-f", "-", stdin=statement)


def records(items, columns):
    data = json.dumps(items, ensure_ascii=False).replace("'", "''")
    return f"SELECT * FROM jsonb_to_recordset('{data}'::jsonb) AS entry({columns})"


def password_hash(password):
    # Same on-disk format and parameters as Auth's hashPassword.
    salt = secrets.token_bytes(16)
    key = hashlib.pbkdf2_hmac("sha256", password.encode(), salt, 600_000, dklen=32)
    return f"pbkdf2-sha256$600000${salt.hex()}${key.hex()}"


def resolve_catalog(roster):
    catalog = json.loads(sql("profile_db", """
        SELECT jsonb_build_array(
            (SELECT jsonb_object_agg(type::text || ':' || title, id)
             FROM tags WHERE event_id IS NULL AND origin = 'SYSTEM'),
            (SELECT jsonb_object_agg(title, id)
             FROM goals WHERE event_id IS NULL AND origin = 'SYSTEM')
        )
    """))
    tags, goals = (item or {} for item in catalog)
    for row in roster:
        try:
            row["interest_id"] = tags[f"INTEREST:{row['interest']}"]
            row["skill_id"] = tags[f"SKILL:{row['skill']}"]
            row["goal_id"] = goals[row["goal"]]
        except KeyError as error:
            raise RuntimeError(f"Missing entry in the Profile catalog: {error}") from None


def find_accounts(roster):
    return {
        email: (user_id, role)
        for email, user_id, role in json.loads(sql("auth_db", f"""
            SELECT coalesce(json_agg(json_build_array(lower(email), id, role)), '[]')
            FROM users WHERE lower(email) IN ({records(roster, 'email text')})
        """))
    }


def seed_auth(roster, passwords):
    existing = find_accounts(roster)
    for row in roster:
        if row["email"] in existing and existing[row["email"]][1] != row["role"]:
            raise RuntimeError(f"Existing account has a different role: {row['email']}")
    new = [
        {**row, "password_hash": password_hash(passwords[row["role"]])}
        for row in roster if row["email"] not in existing
    ]
    inserted = sql("auth_db", f"""
        WITH added AS (
            INSERT INTO users (id, email, role, password_hash)
            {records(new, 'id uuid, email text, role text, password_hash text')}
            ON CONFLICT (lower(email)) DO NOTHING
            RETURNING id
        )
        SELECT count(*) FROM added
    """) if new else "0"
    resolved = find_accounts(roster)
    for row in roster:
        user_id, role = resolved[row["email"]]
        if role != row["role"]:
            raise RuntimeError(f"Account role changed during seeding: {row['email']}")
        row["user_id"] = user_id
        row["object_key"] = f"avatars/user-{user_id}/photo-matcher-seed.jpg"
    return inserted


def upload_photos(profiles):
    if not profiles:
        return
    # Reuse the Compose MinIO client and the dev seed's private avatar key layout.
    compose(
        "run", "--rm", "--no-deps", "-T", "-v", f"{PORTRAITS}:/seed-photos:ro",
        "--entrypoint", "/bin/sh", "minio-init", "-ec",
        """
        mc alias set seed http://minio:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null
        while read -r photo key; do
            target="seed/$MINIO_BUCKET_NAME/$key"
            if ! mc stat "$target" >/dev/null 2>&1; then
                mc --custom-header 'If-None-Match: *' cp --attr 'Content-Type=image/jpeg' \
                    "/seed-photos/$photo" "$target" >/dev/null || mc stat "$target" >/dev/null
            fi
        done
        """,
        stdin="".join(f"{row['portrait']} {row['object_key']}\n" for row in profiles),
    )


def seed_profiles(roster):
    existing = set(json.loads(sql("profile_db", f"""
        SELECT coalesce(json_agg(user_id), '[]') FROM profiles
        WHERE user_id IN ({records(roster, 'user_id uuid')})
    """)))
    missing = [row for row in roster if row["user_id"] not in existing]
    if not missing:
        return "0"
    upload_photos(missing)
    columns = (
        "user_id uuid, first_name text, last_name text, institute text, course int, "
        "academic_group text, bio text, object_key text, interest_id uuid, skill_id uuid, goal_id uuid"
    )
    # Attach catalog entries and photos only to profiles inserted by this statement.
    return sql("profile_db", f"""
        WITH seed AS ({records(missing, columns)}),
        added AS (
            INSERT INTO profiles (user_id, first_name, last_name, institute, course,
                                  academic_group, description, image_s3_link, profile_access)
            SELECT user_id, first_name, last_name, institute, course,
                   academic_group, bio, object_key, 'LINKS'
            FROM seed
            ON CONFLICT (user_id) DO NOTHING
            RETURNING id, user_id, image_s3_link
        ), tags AS (
            INSERT INTO profile_tags (profile_id, tag_id, position)
            SELECT added.id, tag.id, tag.position
            FROM added JOIN seed USING (user_id)
            CROSS JOIN LATERAL (VALUES (seed.interest_id, 0), (seed.skill_id, 1)) tag(id, position)
        ), goals AS (
            INSERT INTO profile_goals (profile_id, goal_id, position)
            SELECT added.id, seed.goal_id, 0 FROM added JOIN seed USING (user_id)
        ), photos AS (
            INSERT INTO profile_photos (profile_id, position, image_s3_link)
            SELECT id, 1, image_s3_link FROM added
        )
        SELECT count(*) FROM added
    """)


def main():
    with warnings.catch_warnings():
        # getpass would otherwise fall back to input with echo when there is no terminal.
        warnings.simplefilter("error", GetPassWarning)
        try:
            passwords = {role: getpass(f"Password for {role.upper()}: ") for role in ROLES}
        except (GetPassWarning, EOFError):
            raise RuntimeError("Run make seed in an interactive terminal for hidden input") from None
    for role, password in passwords.items():
        if not 8 <= len(password) <= 128:
            raise RuntimeError(f"Password for {role.upper()} must be 8–128 characters")
    roster = list(accounts())
    for row in roster:
        if not (PORTRAITS / row["portrait"]).is_file():
            raise RuntimeError(f"Missing portrait: {row['portrait']}")
    resolve_catalog(roster)
    users = seed_auth(roster, passwords)
    profiles = seed_profiles(roster)
    print(f"{len(roster)} seed accounts: {users} new users, {profiles} new profiles")


if __name__ == "__main__":
    try:
        main()
    except (OSError, RuntimeError, subprocess.CalledProcessError) as error:
        sys.exit(str(error))
