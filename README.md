# Микросервис “Календарь событий”

## Запуск в Docker
 - создать `.env` по примеру `.env.example`
 - `sudo docker-compose up`

## Запуск локально
 - требуется утилита `migrate`
 - поднять бд
 - создать `.env` по примеру `.env.example`
 - команды миграций прописаны в `Makefile`
 - `go run cmd/l4.3/main.go`

## API
Api есть по пути http://localhost:8080/swagger



 