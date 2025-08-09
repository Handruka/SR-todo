
# SR-todo

Простое приложение для управления задачами (To-Do list) на Go с использованием PostgreSQL и Docker.

## Стек технологий
- Go (Fiber)
- PostgreSQL
- Docker & Docker Compose

## Запуск проекта

### 1. Клонировать репозиторий
```bash
git clone <URL_репозитория>
cd SR-todo
```

### 2. Запустить в Docker
```bash
docker compose up --build
```
После успешного запуска:
- Приложение доступно на `http://127.0.0.1:3000`
- PostgreSQL доступен на порту `5432`

## API эндпоинты

### Получить список задач
```
GET /tasks
```

### Создать задачу
```
POST /tasks
Content-Type: application/json

{
  "title": "Новая задача",
  "description": "Описание задачи"
}
```

### Обновить задачу
```
PUT /tasks/:id
Content-Type: application/json

{
  "title": "Обновлённая задача",
  "description": "Новое описание"
}
```

### Удалить задачу
```
DELETE /tasks/:id
```

## Структура проекта
```
SR-todo/
  docker-compose.yml      # Конфигурация сервисов Docker
  Dockerfile              # Сборка приложения
  go.mod / go.sum         # Модули Go
  main.go                 # Точка входа
  db/                     # Подключение к БД и миграции
  handlers/               # HTTP-обработчики
  models/                 # Модели данных
  repository/             # Логика работы с БД
  routes/                 # Маршрутизация
  service/                # Логика приложения
```

## Лицензия
MIT
