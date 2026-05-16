# Profiling notes

Эта папка нужна как рабочая история профилирования: сюда можно класть вывод benchmark и заметки по pprof/trace. Большие бинарные профили лучше не коммитить, но команды для их получения должны быть рядом.

## Baseline benchmark

```bash
GOCACHE=/tmp/wbtech-l4-go-cache go test -bench=BenchmarkSumHandler -benchmem ./task5/internal/api | tee task5/profiles/baseline.bench.txt
```

## Нагрузка

В одном терминале запускаем API:

```bash
go run ./task5/cmd/server -addr :8080
```

Во втором терминале запускаем нагрузку:

```bash
go run ./task5/cmd/load -url http://localhost:8080/sum -c 32 -duration 30s -numbers 1000
```

## CPU profile

Пока нагрузка идет, снимаем профиль:

```bash
curl 'http://localhost:8080/debug/pprof/profile?seconds=20' -o task5/profiles/cpu.pprof
go tool pprof -top task5/profiles/cpu.pprof
```

## Heap profile

```bash
curl http://localhost:8080/debug/pprof/heap -o task5/profiles/heap.pprof
go tool pprof -top task5/profiles/heap.pprof
```

## Trace

```bash
curl 'http://localhost:8080/debug/pprof/trace?seconds=5' -o task5/profiles/trace.out
go tool trace task5/profiles/trace.out
```

## benchstat

После оптимизаций сохраняем новый результат:

```bash
GOCACHE=/tmp/wbtech-l4-go-cache go test -bench=BenchmarkSumHandler -benchmem ./task5/internal/api | tee task5/profiles/optimized.bench.txt
benchstat task5/profiles/baseline.bench.txt task5/profiles/optimized.bench.txt
```

Первый оптимизационный замер лежит в `task5/profiles/manual-parser.bench.txt`.
Замер после оптимизации ответа лежит в `task5/profiles/response-optimized.bench.txt`.
Финальный замер лежит в `task5/profiles/final.bench.txt`.

Если `benchstat` не установлен, можно посмотреть ручную сводку в `task5/profiles/benchstat-summary.txt`.
