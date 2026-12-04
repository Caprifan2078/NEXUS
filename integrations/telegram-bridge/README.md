# NEXUS Telegram Bridge (experimental)

Отдельный sidecar между Telegram Bot API и локальным Ollama. Это экспериментальная интеграция, а не утверждение, что полный Flow 0.33 уже перенесён в этот каталог.

Команды:
- /models — список локальных моделей.
- /model ИМЯ — выбрать точную локальную модель.
- /compare ВОПРОС — последовательно сравнить до трёх моделей (активная первая, ответы приходят по одному).
- /clear, /help, /start.
- go run . discover — показать ID ожидающих приватных чатов без вывода текста сообщений.

Безопасность: только приватные чаты из NEXUS_TELEGRAM_ALLOWED_CHAT_IDS (до 8 ID); группы игнорируются. Токен хранится только в NEXUS_TELEGRAM_BOT_TOKEN, не коммитится и не логируется. Ollama разрешён только на 127.0.0.1 или ::1; удалённые адреса и модели с cloud в имени отклоняются. История — максимум 12 сообщений в RAM, без записи на диск. Инструменты, файлы, shell и команды NEXUS не подключены. Существующий webhook не удаляется автоматически.

Ollama использует локальные GET /api/tags и POST /api/chat (stream:false). См. https://docs.ollama.com/api и https://core.telegram.org/bots/api. Telegram передаёт сообщения по сети; для чувствительных данных дополнительно отключите cloud в Ollama и ограничьте его сетевой доступ на уровне ОС.

Нужны Go 1.23+, Telegram bot token от BotFather, Ollama на том же ПК и заранее установленные модели. Переменные: NEXUS_TELEGRAM_BOT_TOKEN (обяз.), NEXUS_TELEGRAM_ALLOWED_CHAT_IDS (обяз., до 8 приватных ID), NEXUS_TELEGRAM_DEFAULT_MODEL (необяз.), NEXUS_OLLAMA_URL (необяз., по умолчанию http://127.0.0.1:11434).

Сначала отправьте боту /start, затем выполните go run . discover и добавьте выведенный ID в allowlist. После этого запустите go run . На Windows можно использовать run-windows.ps1: он запрашивает токен скрытым вводом. Тесты работают только с локальными mock HTTP-серверами.
