package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	redisconnect "redis-connect"
)

func main() {
	ctx := context.Background()

	// Создание клиента
	client, err := redisconnect.NewClient(ctx, redisconnect.Config{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
		PoolSize: 10,
		Timeout:  5 * time.Second,
	})
	if err != nil {
		log.Fatalf("Ошибка подключения к Redis: %v", err)
	}
	defer client.Close()

	// Проверка соединения
	if err := client.Ping(ctx); err != nil {
		log.Fatalf("Ошибка ping: %v", err)
	}
	fmt.Println("✓ Подключение к Redis успешно")

	// === Работа со строками ===
	fmt.Println("\n=== Работа со строками ===")

	// Set (TTL = 0 означает "без срока жизни")
	err = client.Set(ctx, "mykey", "Hello, Redis!", 0)
	if err != nil {
		log.Printf("Ошибка Set: %v", err)
	} else {
		fmt.Println("✓ Set: mykey = 'Hello, Redis!'")
	}

	// Set с TTL
	err = client.Set(ctx, "tempkey", "Временное значение", 10*time.Second)
	if err != nil {
		log.Printf("Ошибка Set с TTL: %v", err)
	} else {
		fmt.Println("✓ Set с TTL: tempkey = 'Временное значение' (10 сек)")
	}

	// Get
	value, err := client.Get(ctx, "mykey")
	if err != nil {
		if err == redis.Nil {
			fmt.Println("✓ Get: ключ не найден")
		} else {
			log.Printf("Ошибка Get: %v", err)
		}
	} else {
		fmt.Printf("✓ Get: mykey = '%s'\n", value)
	}

	// Get несуществующего ключа
	_, err = client.Get(ctx, "nonexistent")
	if err == redis.Nil {
		fmt.Println("✓ Get (nonexistent): ключ не найден (redis.Nil)")
	}

	// Exists
	exists, err := client.Exists(ctx, "mykey", "nonexistent")
	if err != nil {
		log.Printf("Ошибка Exists: %v", err)
	} else {
		fmt.Printf("✓ Exists: найдено %d ключей\n", exists)
	}

	// Del
	deleted, err := client.Del(ctx, "tempkey")
	if err != nil {
		log.Printf("Ошибка Del: %v", err)
	} else {
		fmt.Printf("✓ Del: удалено %d ключей\n", deleted)
	}

	// === Работа с хешами ===
	fmt.Println("\n=== Работа с хешами ===")

	// HSet
	err = client.HSet(ctx, "user:1", "name", "Alice")
	if err != nil {
		log.Printf("Ошибка HSet: %v", err)
	} else {
		fmt.Println("✓ HSet: user:1.name = 'Alice'")
	}

	err = client.HSet(ctx, "user:1", "age", "25")
	if err != nil {
		log.Printf("Ошибка HSet: %v", err)
	} else {
		fmt.Println("✓ HSet: user:1.age = '25'")
	}

	// HGet
	name, err := client.HGet(ctx, "user:1", "name")
	if err != nil {
		log.Printf("Ошибка HGet: %v", err)
	} else {
		fmt.Printf("✓ HGet: user:1.name = '%s'\n", name)
	}

	// HGetAll
	user, err := client.HGetAll(ctx, "user:1")
	if err != nil {
		log.Printf("Ошибка HGetAll: %v", err)
	} else {
		fmt.Printf("✓ HGetAll: user:1 = %v\n", user)
	}

	// HDel
	deleted2, err := client.HDel(ctx, "user:1", "age")
	if err != nil {
		log.Printf("Ошибка HDel: %v", err)
	} else {
		fmt.Printf("✓ HDel: удалено %d полей из user:1\n", deleted2)
	}

	fmt.Println("\n=== Готово! ===")
}
