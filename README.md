# Meeting Helper

CLI-помощник для загрузки, обработки, поиска и обсуждения материалов встреч.

## Запуск

```bash
docker compose up -d
go run ./cmd/meeting-helper --user-id nikita start
go run ./cmd/meeting-helper health
```

Запуск воркера:

```bash
go run ./cmd/meeting-helper worker
```

## Основной сценарий

```bash
go run ./cmd/meeting-helper --user-id nikita load ./testdata/demo-meeting.txt
go run ./cmd/meeting-helper --user-id nikita status <meeting_id>
go run ./cmd/meeting-helper --user-id nikita list
go run ./cmd/meeting-helper --user-id nikita get <meeting_id>
go run ./cmd/meeting-helper --user-id nikita find релиз
go run ./cmd/meeting-helper --user-id nikita chat --meeting-id <meeting_id> какие задачи договорились сделать?
go run ./cmd/meeting-helper --user-id nikita chat что решили по срокам?
```

`<meeting_id>` из  `load`.

## Сценарий ошибки и retry

```bash
go run ./cmd/meeting-helper --user-id nikita load ./testdata/fail-speech.txt
go run ./cmd/meeting-helper --user-id nikita status <meeting_id>
go run ./cmd/meeting-helper --user-id nikita retry <meeting_id>
```
