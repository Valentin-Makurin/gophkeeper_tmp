# Сервер
SERVER_HOST     - Хост для запуска сервера\
SERVER_PORT     - Порт для запуска сервера

# База данных
DB_HOST         - Хост базы данных\
DB_PORT         - Порт базы данных\
DB_USER         - Пользователь базы данных\
DB_PASSWORD     - Пароль базы данных\
DB_NAME         - Название базы данных\
DB_SSLMODE      - Режим SSL подключения

# JWT
JWT_SECRET      - Секретный ключ для подписи JWT-токенов\
JWT_EXPIRES_IN  - Время жизни токена в часах

# Команды
client register\
client login\
client logout

client add login --title Google --username user@mail.com --password pass\
client add text --title Заметка --content "текст"\
client add card --title Карта --number 4111... --holder Иван --expiry 12/25 --cvv 123\
client add file --title Документ --file document.pdf

client list          # Список секретов\
client get --id      # Конкретная запись \
client update ...    # Обновить секрет \
client update login --id 550e8400-e29b-41d4-a716-446655440000 --password "НовыйПароль123"\
client delete --id   # Удалить секрет \
client sync          # Синхронизация клиента и сервера