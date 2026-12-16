# Практическая работа № 3 — Docker и Docker Compose

Мазаев Павел Константинович, БСБО-25-25.

Go API раздаёт статичный frontend и читает таблицу `items` из PostgreSQL 16.
Образ `mazaev-fullstack:1.0.0` собран в два этапа. Runtime — distroless,
пользователь `65532:65532`, без shell и компилятора. Зависимости загружаются
до копирования исходников. База не публикует порты, frontend подключён read-only.

## Запуск на своём компьютере

Нужен Docker Engine/Desktop с Docker Compose v2.

1. Скопируйте `.env.example` в `.env`.
2. Задайте в `.env` свой `DB_PASSWORD` (не публикуйте этот файл).
3. Выполните:

```sh
docker compose config -q
docker compose up -d --build --wait
```

Откройте http://localhost:8080/ и http://localhost:8080/api/items.
Если порт занят, измените `APP_PORT` в `.env`, например на `3000`.
Две начальные записи: `first item`, `second item`.

```sh
docker compose ps
docker compose logs --tail 20 app
docker compose exec db psql -U app -d appdb -c 'SELECT * FROM items;'
docker image inspect mazaev-fullstack:1.0.0 --format '{{.Size}} {{.Config.User}}'
docker compose down
```

Обычный `down` сохраняет именованный том `db_data`. Удаление тома через
`down -v` уничтожает данные и здесь для проверки не требуется.

## Проверка, выполненная в облачной среде

- HTTP 200: frontend, JavaScript, CSS, `/healthz`.
- `/api/items` возвращает JSON из PostgreSQL.
- Образ: 7 807 404 байта (7,81 МБ), non-root, нет `sh`, `bash`, Go.
- PostgreSQL healthy, не имеет опубликованных портов.
- Тестовая запись пережила удаление и повторное создание контейнеров.
- `.env` исключён из Git и архива с исходниками.

В облаке внешний порт — 3000, внутренний — 8080 (8080 на хосте занят).
Облачный HTTPS-прокси потребовал передать корневые сертификаты через временный
BuildKit secret. Для этого использована отдельная копия Dockerfile; основной
`backend/Dockerfile` остаётся переносимым. Сертификат не входит в итоговый образ.
Для bind mounts каталогам frontend/init нужны права чтения и обхода (обычно
755 для каталогов и 644 для файлов). Реальный `.env` оставлен с правами 600.

В приложенном PDF-примере тема GitHub Actions, а задание dockerfile-lesson.pdf
посвящено Docker. Реализация соответствует заданию; номер отчёта сохранён как № 3.
