# MusicBridge

Кроссплатформенное приложение для переноса музыки между стриминговыми сервисами.

## Возможности

- Перенос лайкнутых треков и плейлистов между сервисами
- Предпросмотр результатов перед переносом
- Экспорт библиотеки в популярных форматах
- Двусторонний перенос
- История всех операций

## Поддерживаемые платформы

- Android
- Windows
- Web

## Быстрый старт

### Требования

- [Go](https://go.dev/dl/) 1.23+
- [Flutter](https://flutter.dev/docs/get-started/install) 3.27+
- [Docker](https://docs.docker.com/get-docker/) и Docker Compose

### Запуск

```bash
cp .env.example .env
# Заполните .env реальными значениями

docker compose up -d

cd app
flutter pub get
flutter run
```

## Тестирование

```bash
cd backend
go test ./...
```

## Лицензия

MIT
