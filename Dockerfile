# Dockerfile

# Базовый образ Go
FROM golang:1.24

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем Go-файлы
COPY . .

# Загружаем зависимости
RUN go mod tidy

# Собираем бинарник
RUN go build -o main .

# Указываем команду запуска
CMD ["./main"]
