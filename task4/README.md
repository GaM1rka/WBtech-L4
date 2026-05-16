# task4: GC и память через HTTP

Это маленький HTTP-сервис, который показывает состояние памяти и GC в Prometheus-формате. Основные данные берутся из `runtime.ReadMemStats`, процент GC настраивается через `debug.SetGCPercent`, а профили доступны через стандартный `pprof`.

## Запуск

```bash
go run ./task4/cmd/server -addr :8080
```

Можно поменять GOGC:

```bash
go run ./task4/cmd/server -addr :8080 -gc-percent 50
```

То же самое через переменные окружения:

```bash
GCMON_ADDR=:9000 GOGC_PERCENT=200 go run ./task4/cmd/server
```

## Метрики

```bash
curl http://localhost:8080/metrics
```

Пример ответа:

```text
# HELP go_mem_alloc_bytes Current bytes allocated and still in use.
# TYPE go_mem_alloc_bytes gauge
go_mem_alloc_bytes 240824
# HELP go_gc_cycles_total Completed GC cycles.
# TYPE go_gc_cycles_total counter
go_gc_cycles_total 1
```

В ответе есть:

- количество аллокаций: `go_mem_mallocs_total`;
- количество освобождений: `go_mem_frees_total`;
- живые объекты: `go_mem_live_objects`;
- используемая память: `go_mem_alloc_bytes`, `go_mem_heap_alloc_bytes`;
- память, полученная у ОС: `go_mem_sys_bytes`;
- количество сборок GC: `go_gc_cycles_total`;
- принудительные GC: `go_gc_forced_cycles_total`;
- последнее время GC: `go_gc_last_time_seconds`;
- суммарные и последние паузы GC;
- текущий `GOGC`: `go_runtime_gc_percent`;
- число goroutine и `GOMAXPROCS`.

## pprof

Все стандартные ручки pprof тоже подключены:

```bash
curl http://localhost:8080/debug/pprof/
curl http://localhost:8080/debug/pprof/heap
curl http://localhost:8080/debug/pprof/goroutine
```

CPU-профиль на 10 секунд:

```bash
curl 'http://localhost:8080/debug/pprof/profile?seconds=10' -o cpu.pprof
```

Посмотреть профиль:

```bash
go tool pprof cpu.pprof
```

## Проверка

```bash
GOCACHE=/tmp/wbtech-l4-go-cache go test ./...
GOCACHE=/tmp/wbtech-l4-go-cache go vet ./...
GOCACHE=/tmp/wbtech-l4-go-cache go build -o /tmp/gcmon ./task4/cmd/server
```
