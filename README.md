# yandex-disk-sync

Консольная утилита на Go для синхронизации локальной папки с [Yandex Disk REST API](https://yandex.ru/dev/disk-api/). Работает через REST API и авторизуется по OAuth-токену (device flow).

## Возможности

- **`login`** — авторизация через Yandex OAuth (device flow): печатает ссылку и код, ожидает подтверждения, сохраняет токены в конфиг.
- **`status`** — сравнение локальной и удалённой папок: показывает, какие файлы отличаются, в какую сторону (загрузить/скачать) и почему.
- **`sync`** — применяет различия: загружает/скачивает файлы, создаёт недостающие папки.

Сравнение файлов учитывает **дату изменения и размер**:
- файл есть только с одной стороны → синхронизируется в эту сторону;
- дата изменения новее → более актуальный файл побеждает;
- даты равны, размеры равны → файл актуален, пропускается;
- даты равны, размеры различаются → **конфликт**: `sync` интерактивно спрашивает, какой файл считать источником (`l` — локальный, `r` — удалённый).

После синхронизации время изменения локальных файлов выравнивается по удалённому, чтобы повторный `status` не показывал ложных различий.

## Установка

```bash
go install ./cmd/yandex-disk-sync
```

Бинарник появится в `$GOBIN` (по умолчанию `~/go/bin`). Либо запускайте через `go run ./cmd/yandex-disk-sync`.

## Конфигурация

Настройки берутся из конфиг-файла и могут быть переопределены через переменные окружения и флаги. Приоритет: **флаг > переменная окружения > конфиг-файл**.

По умолчанию конфиг лежит в `~/.config/yandex-disk-sync.yaml`. Если файла нет — он создаётся автоматически с шаблоном при первом запуске. Путь можно переопределить флагом `--config`.

| Параметр | Флаг | Переменная окружения | Описание |
|---|---|---|---|
| `client_id` | `--client-id` | `YDS_CLIENT_ID` | OAuth client ID приложения |
| `client_secret` | `--client-secret` | `YDS_CLIENT_SECRET` | OAuth client secret приложения |
| `local` | `--local` | `YDS_LOCAL` | Локальная папка для синхронизации |
| `remote` | `--remote` | `YDS_REMOTE` | Удалённый путь на диске |
| `token` | — | — | OAuth access token |
| `refresh_token` | — | — | Refresh token для продления доступа |
| `token_expires_at` | — | — | Метка времени истечения access token |

Параметры `token`, `refresh_token` и `token_expires_at` не задаются флагами и переменными окружения — они заполняются автоматически командой `login`.

## Использование

### Авторизация

Для `login` нужны `client_id` и `client_secret` OAuth-приложения Яндекс:

```bash
yandex-disk-sync login
```

Утилита выведет ссылку и код подтверждения. После подтверждения в браузере токены будут сохранены в конфиг.

Пример вывода:

```
Open the link and enter the code:

https://oauth.yandex.ru/device

Code: 4X2-8H7D

Waiting for confirmation...
Authorization successful, tokens saved.
```

### Проверка различий

```bash
yandex-disk-sync status
```

Пример вывода:

```
download  local: 0 B        -                 <-  remote: 3.41 KB    2026-11-29 21:41  vacation_photo.jpg
conflict  local: 1024 B     2026-11-29 09:15  ?   remote: 1024 B     2026-11-29 09:15  report.txt
upload    local: 2.00 KB    2026-11-30 08:00  ->  remote: 1.50 KB    2026-11-28 19:00  notes.md
```

### Синхронизация

```bash
yandex-disk-sync sync
```

Пример вывода (сначала план, затем результат синхронизации):

```
download  local: 0 B        -                 <-  remote: 3.41 KB    2026-11-29 21:41  vacation_photo.jpg
upload    local: 2.00 KB    2026-11-30 08:00  ->  remote: 1.50 KB    2026-11-28 19:00  notes.md
downloaded vacation_photo.jpg
uploaded   notes.md
```

Если различий нет:

```
No differences
```

### Переопределение параметров

```bash
# через флаги
yandex-disk-sync sync --local ~/Documents --remote /disk/Documents

# через переменные окружения
YDS_LOCAL=~/Documents YDS_REMOTE=/disk/Documents yandex-disk-sync sync

# свой файл конфигурации
yandex-disk-sync status --config ~/.config/yds-prod.yaml
```

В локальном пути поддерживается `~` (раскрывается в домашнюю директорию).
