# task5: оптимизация простого API с профилировкой

Проект будет развиваться по шагам. В первом коммите тут лежит базовый HTTP API: он принимает JSON со списком чисел и возвращает сумму.

Дальше я буду фиксировать историю оптимизаций отдельными коммитами: сначала baseline и профили, потом нагрузка/trace, потом CPU/memory улучшения и финальное сравнение через benchmark/benchstat.

## Запуск

```bash
go run ./task5/cmd/server -addr :8080
```

Или через env:

```bash
SUM_API_ADDR=:9000 go run ./task5/cmd/server
```

## API

Проверка сервиса:

```bash
curl http://localhost:8080/health
```

Посчитать сумму:

```bash
curl -X POST http://localhost:8080/sum \
  -H 'Content-Type: application/json' \
  -d '{"numbers":[1,2,3,4,5]}'
```

Ответ:

```json
{"result":15,"count":5}
```

## pprof

`net/http/pprof` уже подключен:

```bash
curl http://localhost:8080/debug/pprof/
curl http://localhost:8080/debug/pprof/heap
curl 'http://localhost:8080/debug/pprof/profile?seconds=10' -o cpu.pprof
curl 'http://localhost:8080/debug/pprof/trace?seconds=5' -o trace.out
```

## Benchmark baseline

```bash
GOCACHE=/tmp/wbtech-l4-go-cache go test -bench=. -benchmem ./task5/...
```

Пока это исходная версия, без оптимизаций.

Текущий baseline на моей машине:

```text
BenchmarkSumHandler-16    8204    128254 ns/op    38053 B/op    44 allocs/op
```

## Нагрузка и профили

Для pprof нужен живой сервер и отдельная нагрузка:

```bash
go run ./task5/cmd/server -addr :8080
go run ./task5/cmd/load -url http://localhost:8080/sum -c 32 -duration 30s -numbers 1000
```

Подробные команды для CPU/heap/trace лежат в [docs/profiling.md](docs/profiling.md). Baseline benchmark сохранен в [profiles/baseline.bench.txt](profiles/baseline.bench.txt).

## История оптимизаций

### 1. Baseline

Первая версия использовала `encoding/json` и раскладывала входной массив в `[]int`.

```text
BenchmarkSumHandler-16    8204    128254 ns/op    38053 B/op    44 allocs/op
```

### 2. Ручной parser чисел

В горячем endpoint `/sum` убрал декодирование в `[]int`: теперь обработчик читает body и считает числа прямо в JSON-массиве. Это уменьшило CPU-время и память, потому что большой срез чисел больше не создается.

```text
BenchmarkSumHandler-16    101634    11813 ns/op    11071 B/op    25 allocs/op
```
