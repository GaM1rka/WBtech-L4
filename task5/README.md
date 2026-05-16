# task5: оптимизация простого API с профилировкой

Проект будет развиваться по шагам. В первом коммите тут лежит базовый HTTP API: он принимает JSON со списком чисел и возвращает сумму.

История сделана как серия из пяти шагов: baseline, нагрузка/профили, оптимизация парсинга, оптимизация ответа и финальный отчет.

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

### 3. Более дешевый JSON-ответ

Для успешного `/sum` заменил `json.Encoder` на ручную сборку маленького ответа через `strconv.AppendInt`. Еще убрал лишнюю аллокацию на `Header.Set`, записывая `Content-Type` напрямую в header map.

```text
BenchmarkSumHandler-16          100125     11595 ns/op    11095 B/op    24 allocs/op
BenchmarkSumNumbers-16          215384      5619 ns/op        0 B/op     0 allocs/op
BenchmarkWriteSumResponse-16  16207236        74.29 ns/op    64 B/op     1 allocs/op
```

## Финальный результат

Итоговый замер сохранен в [profiles/final.bench.txt](profiles/final.bench.txt), ручная сводка для `benchstat` лежит в [profiles/benchstat-summary.txt](profiles/benchstat-summary.txt), а нормальный отчет по шагам — в [docs/optimization-report.md](docs/optimization-report.md).

Коротко:

```text
time:   128254 ns/op -> 11736 ns/op
memory: 38053 B/op   -> 11095 B/op
allocs: 44 allocs/op -> 24 allocs/op
```

Если установлен `benchstat`, можно получить официальный diff:

```bash
benchstat task5/profiles/baseline.bench.txt task5/profiles/final.bench.txt
```
