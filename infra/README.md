# Локальная инфраструктура

> Общий локальный запуск PWA, Go API и PostgreSQL через Docker Compose и Task.

Единственный шлюз Caddy отдаёт PWA и направляет `/api` в Go API на одном локальном адресе. Конфигурация предназначена для разработки: внешний HTTPS и CD настраиваются отдельно. API поддерживает гостевую сессию, остатки, проверку шампуня и пересчёт оценки. Для распознавания нужны [параметры внешнего сервиса](../docs/recognition.md).

## Содержание

- [Сервисы](#сервисы)
- [Запуск](#запуск)
- [Два экземпляра API](#два-экземпляра-api)
- [Миграции](#миграции)
- [Доступ к PostgreSQL](#доступ-к-postgresql)
- [Остановка и данные](#остановка-и-данные)
- [Образы](#образы)

## Сервисы

| Сервис     | Назначение                                                    | Адрес по умолчанию      |
| ---------- | ------------------------------------------------------------- | ----------------------- |
| `postgres` | PostgreSQL 18.6, локальные роли и база `posostavu`            | `127.0.0.1:5432`        |
| `api`      | Go API, Docker target `api`                                   | `http://127.0.0.1:8081` |
| `gateway`  | Caddy и готовая статика PWA, Docker target `runtime`          | `http://127.0.0.1:8080` |
| `migrate`  | Одноразовая команда, Docker target `migrate`, профиль `tools` | Порт не публикуется     |

API ждёт готовности PostgreSQL, шлюз — healthcheck API. `GET /livez` проверяет жизнь API, `GET /readyz` — доступность БД. Через шлюз эти методы доступны как `/api/livez` и `/api/readyz`. Docker healthcheck API использует `/livez`: отказ БД не должен выдавать работающий процесс за остановившийся.

`GET /healthz` на шлюзе проверяет сам Caddy. PWA и эта проверка остаются доступны при отказе API. `/api` и `/api/*` передаются в Go с удалением префикса `/api`. Неизвестные API-маршруты, в том числе с расширением `.js`, возвращают JSON 404 от API без HTML приложения. Если шлюз не может получить ответ API, он возвращает короткую ошибку 503 с `Cache-Control: no-store`. Ошибка readiness самого API сохраняется как JSON 503.

Контейнер API работает с UID/GID `10001:10001`, файловая система доступна только для чтения, Linux capabilities сняты. В образ не копируются `.env`, локальные бинарники и зависимости PWA.

Шлюз также работает с UID/GID `10001:10001`, read-only файловой системой и снятыми capabilities. В `infra/Caddyfile` отключены admin API, сохранение конфигурации и автоматический HTTPS. Защитные заголовки и правила кэширования PWA сохранены. API не кэшируется service worker.

## Запуск

Нужны Docker с Compose v2.30 или новее, Linux containers и Task 3.54.0. Все команды выполняются из корня репозитория. Установка Task описана в [README API](../apps/api/README.md#требования). Ниже также приведён запуск напрямую через Compose.

[Настройки модели](../docs/recognition.md) Compose берёт из `apps/api/.env` только для контейнера API. Если файла или ключа нет, внешние вызовы отключены. Подключение контейнера API к БД задаёт Compose.

Если `infra/.env` ещё нет, создать его из [примера](.env.example)

```sh
test -f infra/.env || cp infra/.env.example infra/.env
```

Заполнить три пустых поля разными локальными паролями. Без паролей `task up` останавливается на проверке конфигурации до создания БД. `.env` исключён из Git. Для паролей с символом `$` использовать одинарные кавычки в env-файле, чтобы Compose не выполнил подстановку. Не публиковать вывод `docker compose config`: он содержит подставленные значения. Для проверки синтаксиса есть `config --quiet`.

| Переменная             | Назначение                         | По умолчанию |
| ---------------------- | ---------------------------------- | ------------ |
| `POSTGRES_PASSWORD`    | Пароль администратора локальной БД | Обязательна  |
| `APP_DB_PASSWORD`      | Пароль рабочей роли API            | Обязательна  |
| `MIGRATOR_DB_PASSWORD` | Пароль роли миграций               | Обязательна  |
| `POSTGRES_PORT`        | Порт БД на компьютере              | `5432`       |
| `API_PORT`             | Порт API на компьютере             | `8081`       |
| `WEB_PORT`             | Общий адрес PWA и API через шлюз   | `8080`       |

Порты публикуются только на `127.0.0.1`. Если порт занят, изменить его в `infra/.env`. Внутри Compose PostgreSQL продолжает слушать `5432`, API — `8081`, шлюз — `8080`.

После заполнения конфигурации:

```sh
task up
```

Команда проверяет конфигурацию, собирает образ PostgreSQL и ждёт готовности БД, выполняет миграции отдельным контейнером, собирает и запускает API со шлюзом, затем проверяет `/healthz`, страницу PWA и `/api/readyz` через шлюз. Ошибка любого шага останавливает команду. При ошибке миграции следующий шаг запуска приложений не выполняется.

Эквивалентный запуск без Task:

```sh
docker compose --env-file infra/.env -f infra/compose.yaml config --quiet
docker compose --env-file infra/.env -f infra/compose.yaml up -d --build --wait postgres
docker compose --env-file infra/.env -f infra/compose.yaml run --rm --build migrate up
docker compose --env-file infra/.env -f infra/compose.yaml up -d --build --wait --wait-timeout 90 gateway
docker compose --env-file infra/.env -f infra/compose.yaml exec -T gateway wget -q -T 5 -O /dev/null http://127.0.0.1:8080/healthz
docker compose --env-file infra/.env -f infra/compose.yaml exec -T gateway wget -q -T 5 -O /dev/null http://127.0.0.1:8080/
docker compose --env-file infra/.env -f infra/compose.yaml exec -T gateway wget -q -T 5 -O /dev/null http://127.0.0.1:8080/api/readyz
```

Открыть `http://127.0.0.1:8080`: доступны экраны PWA `/`, `/profile` и `/limits`. `http://127.0.0.1:8080/api/readyz` при доступной БД возвращает HTTP 200 и `{"status":"ok"}`. `--wait` проверяет контейнерные healthchecks, поэтому readiness отдельно проверяется через шлюз. Первая миграция загружает [демонстрационный каталог](../docs/catalog.md). Повторная команда `up` пропускает уже применённые миграции.

```sh
task check
task ps
task logs
```

`task check` проверяет шлюз, страницу PWA и готовность API с БД. Общие команды `up`, `check`, `ps`, `logs` и `down` относятся ко всему приложению.

Для запуска Go на компьютере достаточно поднять `postgres`. В конфигурации API указать `DB_HOST=127.0.0.1`, опубликованный `DB_PORT`, `DB_USER=posostavu_app`, соответствующий пароль и `DB_SSLMODE=disable`. Подробнее — [README API](../apps/api/README.md).

Для работы над интерфейсом остаётся `npm run dev` из `apps/pwa` на `http://127.0.0.1:5173`. Это отдельный режим с hot reload, без общего reverse proxy. Контейнерный шлюз отдаёт готовую PWA. После изменения интерфейса выполнить `task up`, чтобы пересобрать образ.

`DB_SSLMODE=disable` применяется только к этой локальной конфигурации. Для внешней БД нужна проверка TLS. Настройки окружения развёртывания определяются отдельно.

Команды отдельных сервисов сохраняются: `task db:up`, `task migrate:up`, `task api:up`. Для другого env-файла передать `COMPOSE_ENV=путь/к/.env` любой инфраструктурной задаче Task. Общая остановка — `task down`.

## Два экземпляра API

Для проверки переключения в отдельном проекте Compose подключите `-f infra/compose.replicas.yaml` после основного файла. Используйте отдельные порты, пароли и данные. Выполните миграции один раз до запуска API. Рабочие контейнеры не меняйте. Обычный запуск остаётся с одним API.

```sh
docker compose -p posostavu-qa --env-file infra/.env.qa -f infra/compose.yaml -f infra/compose.replicas.yaml up -d --build --wait postgres
docker compose -p posostavu-qa --env-file infra/.env.qa -f infra/compose.yaml -f infra/compose.replicas.yaml run --build --rm migrate up
docker compose -p posostavu-qa --env-file infra/.env.qa -f infra/compose.yaml -f infra/compose.replicas.yaml up -d --build --wait api peer gateway
```

`infra/.env.qa` — локальные значения по образцу `.env.example`. Храните их вне Git. Обоим API по умолчанию доступен локальный `apps/api/.env`. Для испытания отказов отключите этот источник через отдельный тестовый override с `env_file: !reset []` у обоих сервисов. Используйте только синтетические данные и ответы тестового сервиса.

Caddy по очереди выбирает готовые узлы из `API_UPSTREAMS`. Раз в секунду он проверяет `/readyz`. Сетевая ошибка исключает узел на три секунды. При остановке `api` ту же гостевую сессию обслужит `peer`. Публиковать его порт не требуется.

На установку соединения в локальной сети отведено 650 мс. Если установить его не удалось, шлюз может ещё раз выбрать узел через 100 мс. Общий интервал выбора ограничен 1,3 с. После отправки запроса при обрыве связи [повтор разрешён](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy#load-balancing) только для GET и HEAD. Чтобы транспорт не воспроизвёл POST без тела с ключом идемпотентности, Caddy открывает новое соединение к API на каждый запрос. Ответы приложения, включая 409, передаются без повтора.

Проверяйте переключение на отдельном стенде с двумя готовыми API.

1. В одной гостевой сессии получите пакет. Сохраните ключ операции в памяти теста. Читайте `GET /api/v1/limits` через шлюз каждые 150 мс
2. Не останавливая чтение, остановите `api`. Проверьте ответы 200 и неизменный остаток. Повторите покупку с прежним ключом и сверьте остаток отдельным GET
3. Запустите узел. После его возврата в пул повторите проверку с остановкой `peer`
4. При отключении обоих узлов проверьте 503 с `Cache-Control: no-store` и доступность PWA. Верните узлы и проверьте сессию ещё раз
5. Если доступна только статика, проверьте `/livez` и `/readyz` каждого API напрямую. При отказе общей БД процессы могут работать без готовности принимать запросы

В [production](../docs/cd.md) каждый цвет использует отдельный Caddyfile с одним API. Шлюз одного цвета не обращается к другому. Повторы с тем же ключом в любом окружении проверяет сервер через PostgreSQL.

## Миграции

Каталог `apps/api/migrations` смонтирован в `/migrations` только для чтения. Каждая команда запускает отдельный контейнер с миграционной ролью. `task up` вызывает этот шаг до запуска приложений. Entrypoint и перезапуск API миграций не выполняют.

```sh
docker compose --env-file infra/.env -f infra/compose.yaml run --rm migrate version
docker compose --env-file infra/.env -f infra/compose.yaml run --rm migrate up
docker compose --env-file infra/.env -f infra/compose.yaml run --rm migrate down
```

`down` откатывает один шаг. Новую пару SQL-файлов создают на компьютере командой `task migrate:create NAME=add_profiles`. Полный порядок, команды без Task, обработка dirty-состояния и аварийные операции — в [README API](../apps/api/README.md#миграции).

## Доступ к PostgreSQL

Инициализация создаёт роли только в новом пустом volume:

| Роль                 | Права                                                                                                                            |
| -------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `postgres`           | Администрирование локальной БД. API эту роль не использует                                                                       |
| `posostavu_migrator` | Подключение к `posostavu`, владение схемой `public` и созданными в ней объектами. Без superuser, создания БД, ролей и обхода RLS |
| `posostavu_app`      | Подключение к `posostavu`, использование `public`. Без создания схем, таблиц, временных таблиц, ролей и административных прав    |

Рабочая роль не получает автоматический доступ ко всем таблицам. Каждая продуктовая миграция явно выдаёт необходимые права на свои таблицы и последовательности. Например, миграция, создающая изменяемую API таблицу, выдаёт ей `SELECT, INSERT, UPDATE, DELETE`. Для последовательности при необходимости — `USAGE`. `TRUNCATE`, DDL и доступ к `schema_migrations` рабочей роли не нужны.

Пароли передаются инициализатору через окружение и читаются `psql` без включения в аргументы команды. Изменение пароля в `.env` не меняет пароль уже созданной роли: его нужно согласованно сменить в PostgreSQL и конфигурации приложения. Для локальной БД без нужных данных допустима повторная инициализация после осознанного удаления её volume.

## Остановка и данные

Остановка через Task:

```sh
task down
```

Эквивалентная команда Compose:

```sh
docker compose --env-file infra/.env -f infra/compose.yaml down
```

Команда останавливает и удаляет контейнеры и сеть, сохраняя именованный volume `postgres_data`. Его фактическое имя содержит имя Compose-проекта. Повторный запуск использует прежнюю БД, скрипт создания ролей повторно не выполняется.

Добавление `--volumes` к `down` удаляет локальные данные этого Compose-проекта. Использовать его только для намеренного сброса ненужной БД. Резервную копию и миграции это не заменяет. Имеющиеся общие volume вручную не удалять.

## Образы

Dockerfile API использует Go `1.27.5` для сборки и Alpine `3.24.4` для выполнения. Локальный образ PostgreSQL собирается из официального `18.6-alpine3.24` через [`postgres/Dockerfile`](postgres/Dockerfile). Эти базовые образы зафиксированы digest. В runtime API, миграций, PostgreSQL и шлюза устанавливается `zlib >= 1.4-r0`. Обновление образов проверяется сборкой и запуском. Локальные образы — `posostavu-api:local`, `posostavu-migrate:local`, `posostavu-postgres:local` и `posostavu-pwa:local`.

```sh
docker build --target api -t posostavu-api:local apps/api
docker build --target migrate -t posostavu-migrate:local apps/api
docker build --target runtime -t posostavu-postgres:local infra/postgres
docker build -f apps/pwa/Dockerfile --target runtime -t posostavu-pwa:local .
```

Контекст API и миграций — `apps/api`, PostgreSQL — `infra/postgres`. Dockerfile PostgreSQL не копирует локальные файлы, его `.dockerignore` исключает весь контекст. Скрипт инициализации ролей монтируется Compose только для чтения. Образ шлюза собирается существующим `apps/pwa/Dockerfile` из корня: Node.js собирает PWA, Caddy раздаёт статику и использует `infra/Caddyfile`. Отдельного Caddy в Go или второго веб-сервера нет. Корневой `.dockerignore` разрешает из `infra` только Caddyfile и файлы сборки в `caddy/`. Env-файлы не входят в образ.

Базовые образы PWA и ограничения их аудита описаны в [отчёте каркаса PWA](../openspec/changes/bootstrap-pwa/security-audit.md). Исправления и результаты повторной проверки четырёх образов приведены в [отчёте по контейнерам](../docs/container-security.md). Для выкладки используется [production Compose](../docs/cd.md).
