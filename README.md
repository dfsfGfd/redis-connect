# redis-connect

Минималистичная библиотека для подключения к Redis на Go.

## Установка

```bash
go get github.com/yourusername/redis-connect
```

## Быстрый старт

```go
package main

import (
    "context"
    "log"
    "time"
    
    redisconnect "github.com/yourusername/redis-connect"
)

func main() {
    ctx := context.Background()
    
    // Подключение к Redis
    client, err := redisconnect.NewClient(ctx, redisconnect.Config{
        Host: "localhost",
        Port: 6379,
    })
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()
    
    // Записать значение
    err = client.Set(ctx, "name", "Alice", 0) // 0 = бессрочно
    
    // Прочитать значение
    name, err := client.Get(ctx, "name") // "Alice"
    
    // Удалить ключ
    _, err = client.Del(ctx, "name")
}
```

## Конфигурация

```go
type Config struct {
    Host     string        // хост (default: localhost)
    Port     int           // порт (default: 6379)
    Password string        // пароль (если нужен)
    DB       int           // номер БД 0-15 (default: 0)
    PoolSize int           // размер пула соединений (default: 10)
    Timeout  time.Duration // таймаут (default: 5s)
}
```

## Методы

### Строки (ключ → значение)

| Метод | Описание |
|-------|----------|
| `Set(ctx, key, value, ttl)` | Записать значение. `ttl=0` → бессрочно |
| `Get(ctx, key)` | Прочитать значение |
| `Del(ctx, keys...)` | Удалить ключи |
| `Exists(ctx, keys...)` | Проверить существование |

**Пример:**
```go
// Записать токен на 1 час
client.Set(ctx, "token:abc123", "user_42", time.Hour)

// Прочитать токен
token, err := client.Get(ctx, "token:abc123")

// Проверить существует ли
exists, _ := client.Exists(ctx, "token:abc123") // 1 или 0

// Удалить при logout
client.Del(ctx, "token:abc123")
```

### Хеши (ключ → объект с полями)

| Метод | Описание |
|-------|----------|
| `HSet(ctx, key, field, value)` | Записать поле в хеш |
| `HGet(ctx, key, field)` | Прочитать поле из хеша |
| `HGetAll(ctx, key)` | Прочитать весь хеш (map) |
| `HDel(ctx, key, fields...)` | Удалить поля из хеша |

**Пример:**
```go
// Сохранить пользователя
client.HSet(ctx, "user:42", "name", "Alice")
client.HSet(ctx, "user:42", "email", "alice@example.com")

// Прочитать одно поле
name, _ := client.HGet(ctx, "user:42", "name")

// Прочитать всего пользователя
user, _ := client.HGetAll(ctx, "user:42")
// map[string]string{"name": "Alice", "email": "alice@example.com"}

// Удалить поле
client.HDel(ctx, "user:42", "email")
```

## Паттерны использования

### Кэширование токенов

```go
// internal/cache/token.go
type TokenCache struct {
    redis *redisconnect.Client
}

func (c *TokenCache) Save(ctx context.Context, userID, token string) error {
    key := fmt.Sprintf("token:%s", token)
    return c.redis.Set(ctx, key, userID, 24*time.Hour)
}

func (c *TokenCache) Get(ctx context.Context, token string) (string, error) {
    key := fmt.Sprintf("token:%s", token)
    return c.redis.Get(ctx, key)
}

func (c *TokenCache) Delete(ctx context.Context, token string) error {
    key := fmt.Sprintf("token:%s", token)
    _, err := c.redis.Del(ctx, key)
    return err
}
```

### Кэширование объектов

```go
// internal/cache/user.go
type UserCache struct {
    redis *redisconnect.Client
}

func (c *UserCache) Save(ctx context.Context, user *User) error {
    key := fmt.Sprintf("user:%d", user.ID)
    c.redis.HSet(ctx, key, "name", user.Name)
    c.redis.HSet(ctx, key, "email", user.Email)
    return nil
}

func (c *UserCache) Get(ctx context.Context, id int) (*User, error) {
    key := fmt.Sprintf("user:%d", id)
    data, err := c.redis.HGetAll(ctx, key)
    if err != nil {
        return nil, err
    }
    return &User{
        ID:    id,
        Name:  data["name"],
        Email: data["email"],
    }, nil
}
```

## Важные моменты

### 1. Обработка отсутствующего ключа

```go
value, err := client.Get(ctx, "nonexistent")
if err == redis.Nil {
    // Ключ не найден
}
```

### 2. TTL (время жизни)

```go
// Бессрочно
client.Set(ctx, "key", "value", 0)

// На 10 минут
client.Set(ctx, "key", "value", 10*time.Minute)

// На 1 час
client.Set(ctx, "key", "value", time.Hour)
```

### 3. Контекст

Все методы принимают `context.Context` для отмены операций:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

err := client.Set(ctx, "key", "value", 0)
```

## Примеры

Полный пример в `example/main.go`:

```bash
go run example/main.go
```

## Лицензия

MIT
