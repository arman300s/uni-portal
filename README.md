# Uni Portal - Highload Backend Project

Университетский портал для управления предметами, студентами и преподавателями.

## 🏗️ Архитектура проекта

Проект построен по принципам Clean Architecture и разделен на следующие слои:

### Структура проекта

```
uni-portal/
├── cmd/
│   ├── api/          # HTTP API сервер
│   └── worker/       # Background tasks worker
├── internal/
│   ├── core/
│   │   ├── contracts/    # DTO и интерфейсы
│   │   ├── repositories/ # Слой доступа к данным
│   │   └── services/     # Бизнес-логика
│   ├── http/
│   │   └── controllers/  # HTTP handlers
│   ├── models/           # Модели данных
│   └── seeder/           # Сидеры для БД
└── pkg/
    ├── auth/         # JWT аутентификация
    ├── cache/        # Redis кэширование
    ├── db/           # Подключение к БД
    ├── logger/       # Структурированное логирование
    ├── middleware/   # HTTP middleware
    ├── queue/        # Очередь задач (Redis Queue)
    └── tasks/        # Background tasks
```

### Компоненты системы

```
┌─────────────────────────────────────────────────────────────┐
│                        HTTP API Server                      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  Controllers │→ │   Services   │→ │ Repositories │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
│         │                 │                   │             │
│         └─────────────────┴───────────────────┘             │
│                           │                                 │
└───────────────────────────┼─────────────────────────────────┘
                            │
         ┌──────────────────┼──────────────────┐
         │                  │                  │
    ┌────▼────┐      ┌──────▼─────┐    ┌──────▼──────┐
    │PostgreSQL│      │   Redis    │    │  Worker     │
    │          │      │ (Cache +   │    │ (Asynq)     │
    │  Users   │      │   Queue)   │    │             │
    │ Subjects │      │            │    │ Email tasks │
    │Enrollments│     │            │    │             │
    └──────────┘      └────────────┘    └─────────────┘
```

### Технологический стек

- **Language**: Go 1.24+
- **Web Framework**: Gorilla Mux
- **ORM**: GORM
- **Database**: PostgreSQL
- **Cache**: Redis
- **Queue**: Redis Queue (Asynq)
- **Authentication**: JWT
- **Logging**: Zap (структурированные JSON логи)
- **API Documentation**: Swagger/OpenAPI
- **Containerization**: Docker & Docker Compose

## 📋 Функциональность

### Реализованные требования

#### 1. ✅ CRUD API
- **Users**: Полный CRUD для пользователей (создание, чтение, обновление, удаление)
- **Subjects**: Полный CRUD для предметов
- **Enrollments**: Управление записями студентов на предметы

#### 2. ✅ JWT-аутентификация и валидация прав
- JWT токены для аутентификации
- Роли: `admin`, `teacher`, `student`
- Middleware для проверки прав доступа (RBAC)
- Защита эндпоинтов на основе ролей

#### 3. ✅ Валидация данных
- Валидация email (формат, длина)
- Валидация пароля (минимум 8 символов, требование наличия заглавных, строчных, цифр и спецсимволов)
- Валидация имени пользователя
- Понятные сообщения об ошибках валидации

#### 4. ✅ Логирование
- Структурированное JSON логирование (Zap)
- Логирование всех HTTP запросов/ответов
- Отдельный уровень логирования для ошибок
- Логирование с метаданными (метод, путь, статус, время выполнения, user_id)

#### 5. ✅ Кэширование
- Redis кэширование списка предметов (TTL: 5 минут)
- Redis кэширование списка пользователей (TTL: 5 минут)
- Автоматическая инвалидация кэша при изменениях

#### 6. ✅ Background tasks
- Очередь задач на базе Redis Queue (Asynq)
- Асинхронная отправка welcome email при регистрации
- Worker для обработки фоновых задач

#### 7. ✅ Документация
- Swagger/OpenAPI документация
- README с описанием архитектуры
- Инструкции по запуску

## 🚀 Запуск проекта

### Требования

- Docker и Docker Compose
- Go 1.24+ (для локальной разработки)

### Быстрый старт

1. **Клонируйте репозиторий**
```bash
git clone <repository-url>
cd uni-portal
```

2. **Создайте файл `.env`** (опционально, можно использовать значения по умолчанию из docker-compose.yml)
```env
DB_HOST=db
DB_PORT=5432
DB_USER=arman
DB_PASSWORD=tinder
DB_NAME=tinder
REDIS_HOST=redis
REDIS_PORT=6379
JWT_SECRET=your-secret-key-here
JWT_EXP_HOURS=72
PORT=8079
ENV=development
```

3. **Запустите проект через Docker Compose**
```bash
docker-compose up -d
```

4. **Проверьте статус контейнеров**
```bash
docker-compose ps
```

### Доступ к сервисам

- **API**: http://localhost:8079
- **Swagger документация**: http://localhost:8079/swagger/index.html
- **PostgreSQL**: localhost:5434
- **Redis**: localhost:6379
- **Portainer** (опционально): http://localhost:9000

### Локальная разработка

1. **Установите зависимости**
```bash
go mod download
```

2. **Запустите PostgreSQL и Redis через Docker**
```bash
docker-compose up -d db redis
```

3. **Настройте переменные окружения** (создайте `.env` файл)

4. **Запустите миграции и сидеры** (выполняются автоматически при старте API)

5. **Запустите API сервер**
```bash
go run cmd/api/main.go
```

6. **Запустите Worker** (в отдельном терминале)
```bash
go run cmd/worker/main.go
```

## 📡 API Эндпоинты

### Публичные эндпоинты

- `POST /signup` - Регистрация нового пользователя
- `POST /login` - Авторизация и получение JWT токена

### Защищенные эндпоинты

#### Аутентифицированные пользователи
- `GET /me` - Получить информацию о текущем пользователе

#### Администратор (`/admin/*`)

**Управление пользователями:**
- `GET /admin/users` - Список всех пользователей
- `GET /admin/users/{id}` - Получить пользователя по ID
- `POST /admin/users/create` - Создать пользователя
- `PUT /admin/users/{id}` - Обновить пользователя
- `DELETE /admin/users/{id}` - Удалить пользователя

**Управление предметами:**
- `GET /admin/subjects` - Список всех предметов
- `GET /admin/subjects/{id}` - Получить предмет по ID
- `POST /admin/subjects` - Создать предмет
- `PUT /admin/subjects/{id}` - Обновить предмет
- `DELETE /admin/subjects/{id}` - Удалить предмет

**Статистика:**
- `GET /admin/stats` - Получить статистику системы

#### Студент (`/student/*`)
- `GET /student/subjects` - Список доступных предметов
- `GET /student/enrollments` - Мои записи на предметы
- `POST /student/enrollments` - Записаться на предмет
- `DELETE /student/enrollments/{id}` - Отписаться от предмета

#### Преподаватель (`/teacher/*`)
- `GET /teacher/subjects` - Мои предметы
- `GET /teacher/subjects/{id}/students` - Список студентов на предмете

## 🔐 Аутентификация

Для доступа к защищенным эндпоинтам необходимо передавать JWT токен в заголовке:

```
Authorization: Bearer <your-jwt-token>
```

Токен выдается при успешной авторизации через `/login` и действителен 72 часа (настраивается через `JWT_EXP_HOURS`).

## 📊 Модели данных

### User
- ID, Name, Email, Password (hashed)
- Role (admin, teacher, student)

### Subject
- ID, Name, Description
- Teachers (many-to-many relationship)

### Enrollment
- ID, StudentID, SubjectID
- Student, Subject (relationships)

### Role
- ID, Name

## 🧪 Тестирование

### Пример запросов

**Регистрация:**
```bash
curl -X POST http://localhost:8079/signup \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "SecurePass123!"
  }'
```

**Авторизация:**
```bash
curl -X POST http://localhost:8079/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "SecurePass123!"
  }'
```

**Получить список предметов (как студент):**
```bash
curl -X GET http://localhost:8079/student/subjects \
  -H "Authorization: Bearer <your-token>"
```

## 🔍 Логирование

Все логи выводятся в структурированном JSON формате. Пример:

```json
{
  "level": "info",
  "timestamp": "2024-01-15T10:30:00Z",
  "caller": "middleware/logging_mw.go:45",
  "message": "HTTP request",
  "method": "GET",
  "path": "/student/subjects",
  "status": 200,
  "duration_ms": 45.2,
  "user_id": 1
}
```

## 🛠️ Разработка

### Добавление новых эндпоинтов

1. Создайте DTO в `internal/core/contracts/`
2. Добавьте методы в соответствующий Repository
3. Реализуйте бизнес-логику в Service
4. Создайте handler в Controller
5. Зарегистрируйте маршрут в `cmd/api/routes.go`
6. Добавьте Swagger аннотации

### Структура кода

Проект следует принципам Clean Architecture:
- **Contracts**: Интерфейсы и DTO
- **Repositories**: Доступ к данным (GORM)
- **Services**: Бизнес-логика
- **Controllers**: HTTP handlers

## 📝 Лицензия

Этот проект создан для образовательных целей в рамках курса Highload Backend.

## 👤 Автор

Uni Portal Development Team
