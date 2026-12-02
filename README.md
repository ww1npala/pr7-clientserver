# Практична робота № 7

## Реалізація міжсервісної взаємодії за протоколом gRPC

**Виконав:** Тарновський Артур  
**Група:** КН-41

### 1. Мета роботи

Ознайомитися з принципами міжсервісної взаємодії за протоколом gRPC, навчитися описувати контракти за допомогою Protocol Buffers, генерувати Go-код за допомогою `protoc` та реалізовувати Unary RPC і Server Streaming.

### 2. Завдання роботи

Розробити сервіс обробки медіафайлів із можливістю створення завдань, перевірки їхнього статусу та відстеження прогресу обробки в реальному часі.

Реалізовано рівні 1 і 2:
- Опис контракту сервісу у форматі Protocol Buffers (`proto/media.proto`).
- Генерація Go-коду за допомогою `protoc`, `protoc-gen-go` та `protoc-gen-go-grpc`.
- Реалізація Unary RPC методів `SubmitJob` та `GetJobStatus`.
- Зберігання завдань у пам'яті з використанням `sync.RWMutex`.
- Генерація унікальних UUID для завдань (`github.com/google/uuid`).
- Реалізація Server Streaming методу `TrackProgress`.
- Імітація чотирьох етапів обробки медіафайлу.
- Створення CLI-клієнта для взаємодії із сервером.
- Обробка помилки `codes.NotFound` для неіснуючих завдань.

### 3. Використані технології

- Go 1.22+
- gRPC (`google.golang.org/grpc`)
- Protocol Buffers (proto3)
- `protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`
- Google UUID (`github.com/google/uuid`)
- `sync.RWMutex`
- PowerShell та Visual Studio Code

### 4. Структура проєкту

```text
pr7-go-grpc-media-service/
├── cmd/
│   ├── client/
│   │   └── main.go
│   └── server/
│       └── main.go
├── internal/
│   └── server/
│       └── server.go
├── proto/
│   ├── media.proto
│   ├── media.pb.go
│   └── media_grpc.pb.go
├── go.mod
├── go.sum
└── README.md
```

### 5. Реалізація

Контракт сервісу описано у файлі `proto/media.proto`. Він містить перелік форматів медіафайлів `MediaFormat`, повідомлення для створення завдання, отримання його статусу та передачі оновлень прогресу.

Сервер працює на порту `50051` і реалізує три RPC-методи:

- `SubmitJob` — створює нове завдання та повертає його UUID зі статусом `QUEUED`.
- `GetJobStatus` — повертає поточний статус завдання або помилку `NotFound`, якщо завдання не знайдено.
- `TrackProgress` — передає клієнту оновлення прогресу через Server Streaming.

Для зберігання завдань використовується map, захищена `sync.RWMutex`. Під час обробки імітуються чотири етапи з інтервалом 2 секунди: завантаження, аналіз, обробка та збереження результату.

CLI-клієнт підключається до сервера, створює завдання, отримує потокові оновлення, перевіряє фінальний статус `COMPLETED` і демонструє обробку помилки `NotFound` для неіснуючого UUID.

### 6. Запуск проєкту

Генерація Go-коду з `.proto` (якщо ще не згенеровано):

```powershell
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/media.proto
```

Встановлення залежностей та перевірка компіляції:

```powershell
go mod tidy
go build ./...
```

Запуск gRPC-сервера:

```powershell
go run ./cmd/server
```

В іншому терміналі запустити клієнт:

```powershell
go run ./cmd/client
```

### 7. Результати виконання та скриншоти

1. **Запуск gRPC-сервера** — повідомлення про запуск на порту `50051`.

![alt text](image.png)

2. **Створення завдання та потокове відстеження прогресу** — отримання UUID, початкового статусу `QUEUED`, 4 етапів прогресу та фінального статусу `COMPLETED`.

![alt text](image-1.png)

3. **Обробка помилки NotFound** — перевірка запиту з неіснуючим UUID.

![alt text](image-2.png)

### Висновок:

Під час виконання практичної роботи було розроблено міжсервісний сервіс обробки медіафайлів на основі gRPC та Protocol Buffers. Реалізовано контракт `proto3`, потокобезпечне сховище завдань із `sync.RWMutex`, методи Unary RPC (`SubmitJob`, `GetJobStatus`) та Server Streaming (`TrackProgress`) з коректною обробкою скасування контексту й помилок `codes.NotFound`.