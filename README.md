# Go Middleware Example

## Описание
Этот проект демонстрирует архитектуру веб-приложения на Go с использованием фреймворка Echo и кастомного middleware для проверки ролей пользователей.

## Структура проекта

```
middleware/
├── cmd/
│   └── test_task/
│       └── main.go         # Точка входа
├── interlan/
│   ├── app/
│   │   ├── endpoint/       # HTTP-эндпоинты
│   │   │   └── endpoint.go
│   │   ├── mw/             # Middleware
│   │   │   └── mw.go
│   │   └── service/        # Бизнес-логика
│   │       └── service.go
│   └── pkg/
│       └── app/
│           └── app.go      # Инициализация приложения
├── go.mod
├── go.sum
└── README.md
```

## Быстрый старт

1. Клонируйте репозиторий:
	```sh
	git clone https://github.com/AndreyPristromko/middleware.git
	cd middleware
	```
2. Установите зависимости:
	```sh
	go mod tidy
	```
3. Запустите приложение:
	```sh
	go run ./cmd/test_task
	```

## Пример запроса

Проверьте статус сервера:

```
GET http://localhost:8080/status
User-role: admin
```
Ответ:
```
Days left: 2
```

## Используемые технологии
- Go 1.18+
- Echo v5

## Особенности
- Кастомный middleware для проверки роли пользователя через заголовок `User-role`
- Пример DI (dependency injection) для сервисов
- Строгая структура проекта

---
Автор: Andrey Pristromko