import psycopg2
import secrets
import string
import bcrypt
import sys

# Настройки подключения (соответствуют вашему DB_CONFIG)
# Меняем порт на 5433 для доступа с хост-машины через Docker mapper
DB_CONFIG = {
    "dbname": "data_base",
    "user": "admin_ctf",
    "password": "Goppa12!",
    "host": "localhost",
    "port": "5433" 
}

def generate_password(length=12):
    """Генерирует случайный пароль из букв и цифр."""
    alphabet = string.ascii_letters + string.digits
    return ''.join(secrets.choice(alphabet) for _ in range(length))

def migrate_users():
    try:
        conn = psycopg2.connect(**DB_CONFIG)
        cur = conn.cursor()
        print(f"[*] Подключено к базе данных {DB_CONFIG['dbname']}...")

        # 1. Получаем участников
        cur.execute("SELECT full_name, email, nickname, university, team_name FROM participants;")
        participants = cur.fetchall()
        print(f"[*] Найдено участников для миграции: {len(participants)}")

        migrated_count = 0
        credentials_list = []

        for p_full_name, p_email, p_nickname, p_university, p_team_name in participants:
            # Проверяем, существует ли уже пользователь
            cur.execute("SELECT id FROM users WHERE email = %s;", (p_email,))
            if cur.fetchone():
                print(f"[!] Пропуск: {p_email} уже существует в таблице users")
                continue

            # 2. Обработка команды
            team_id = None
            if p_team_name:
                cur.execute("SELECT id FROM teams WHERE name = %s;", (p_team_name,))
                team_row = cur.fetchone()
                if team_row:
                    team_id = team_row[0]
                else:
                    # Создаем команду, если её нет
                    cur.execute(
                        "INSERT INTO teams (name, created_at, updated_at) VALUES (%s, NOW(), NOW()) RETURNING id;",
                        (p_team_name,)
                    )
                    team_id = cur.fetchone()[0]
                    print(f"[+] Создана новая команда: {p_team_name}")

            # 3. Генерация пароля и хеша
            raw_password = generate_password()
            password_hash = bcrypt.hashpw(raw_password.encode('utf-8'), bcrypt.gensalt(10)).decode('utf-8')

            # 4. Вставка пользователя
            try:
                cur.execute(
                    """
                    INSERT INTO users (nickname, email, university, password_hash, role, status, team_id, created_at, updated_at)
                    VALUES (%s, %s, %s, %s, 'user', 'active', %s, NOW(), NOW());
                    """,
                    (p_nickname or p_full_name, p_email, p_university, password_hash, team_id)
                )
                
                credentials_list.append({
                    "nickname": p_nickname or p_full_name,
                    "email": p_email,
                    "password": raw_password
                })
                migrated_count += 1
            except Exception as e:
                print(f"[ERROR] Не удалось добавить {p_email}: {e}")
                conn.rollback()
                continue

        conn.commit()
        print(f"\n[УСПЕХ] Миграция завершена. Перенесено пользователей: {migrated_count}")
        
        # 5. Вывод учетных данных
        if credentials_list:
            print("\n" + "="*80)
            print(f"{'NICKNAME':<20} | {'EMAIL':<30} | {'PASSWORD'}")
            print("-" * 80)
            for cred in credentials_list:
                print(f"{cred['nickname']:<20} | {cred['email']:<30} | {cred['password']}")
            print("="*80)
            print("\n[ВАЖНО] Сохраните эти данные! Пароли в базе хранятся в зашифрованном виде.")

    except Exception as e:
        print(f"[FATAL] Ошибка подключения или выполнения: {e}")
    finally:
        if 'conn' in locals():
            cur.close()
            conn.close()

if __name__ == "__main__":
    migrate_users()
