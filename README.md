[![codecov](https://codecov.io/github/LifeforDream/pract-gophermart/graph/badge.svg?token=QTO4KC39YB)](https://codecov.io/github/LifeforDream/pract-gophermart)

# go-musthave-diploma-tpl

Репозиторий для индивидуального дипломного проекта курса «Go-разработчик»

# Описание

Ключевой функционал - начисление и списание баллов лояльности пользователя.

Исчерпывающее описание сервиса - в [SPECIFICATION.md](SPECIFICATION.md)

# Зависимости

Для работы требуется БД на PostgreSQL и сервис, вычисляющий бонусные начисления

# Быстрый старт

## Требования

- Go 1.26+
- PostgreSQL
- бинарник сервиса accrual для локального запуска (`cmd/accrual/accrual_<os>_<arch>`)

## Поднять PostgreSQL

```sh
docker run --name gophermart-postgres \
  -e POSTGRES_USER=gophermart \
  -e POSTGRES_PASSWORD=gophermart \
  -e POSTGRES_DB=gophermart \
  -p 5432:5432 -d postgres
```

Миграции применяются автоматически при старте сервиса — накатывать их вручную не нужно.

## Сборка

```sh
cd cmd/gophermart && go build -o gophermart
```

## Запуск

Каждый параметр задаётся флагом или переменной окружения; если задано и то, и другое — побеждает переменная окружения.

| Флаг | Переменная окружения    | Назначение                       | По умолчанию               |
|------|--------------------------|-----------------------------------|-----------------------------|
| `-a` | `RUN_ADDRESS`             | адрес и порт HTTP-сервера         | `localhost:8080`            |
| `-d` | `DATABASE_URI`            | строка подключения к PostgreSQL   | —                            |
| `-r` | `ACCRUAL_SYSTEM_ADDRESS`  | адрес сервиса accrual             | —                            |
| `-b` | `ACCRUAL_BATCH_SIZE`      | размер батча при опросе accrual   | `20`                         |
| `-i` | `ACCRUAL_POLL_INTERVAL`   | интервал опроса accrual           | `2s`                         |
| `-w` | `WORKER_COUNT`            | число воркеров опроса accrual     | `5`                          |
| `-s` | `JWT_SECRET`              | секрет для подписи JWT            | `secret` (обязательно смените перед реальным запуском) |
| `-t` | `JWT_TTL`                 | время жизни JWT                   | `3h`                        |

```sh
./gophermart \
  -a localhost:8080 \
  -d "postgres://gophermart:gophermart@localhost:5432/gophermart?sslmode=disable" \
  -r http://localhost:8081 \
  -s "<замените на свой секрет>"
```

Сервис accrual запускается отдельным процессом — на адресе, указанном в `-r`/`ACCRUAL_SYSTEM_ADDRESS`.

# Тесты

В проекте два независимых набора тестов.

**Юнит-тесты** — без внешних зависимостей:

```sh
go test ./...
```

**Интеграционные тесты** — поднимают настоящий PostgreSQL в Docker через testcontainers-go (файлы за тегом сборки `integration`, лежат в `internal/repository/postgres`). Нужен запущенный Docker:

```sh
go test -tags=integration ./...
```