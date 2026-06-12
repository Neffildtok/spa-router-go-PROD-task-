# SPA-роутер на Go

Симулятор роутинга для одностраничного приложения: читает маршруты и переходы из stdin, выводит контент или `404 Not Found`.

Параметры в пути (`/user/:id`) — значение из запроса подставляется в контент (`UserPage 42` или замена `{id}`).

## Запуск

```bash
go run main.go < input.txt
```

## Файлы

- `main.go` — решение
- `input.txt` — пример ввода

## Пример

**Ввод:**

```
3
/ HomePage
/profile ProfilePage
/user/:id UserPage {id}
4
/
/profile
/user/42
/settings
```

**Вывод:**

```
HomePage
ProfilePage
UserPage 42
404 Not Found
```
