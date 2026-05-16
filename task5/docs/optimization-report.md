# Optimization report

Задача была не просто написать API, а пройти маленький цикл оптимизации: baseline, нагрузка, pprof/trace, benchmark и сравнение результата.

## Что оптимизировалось

Сервис `/sum` принимает JSON:

```json
{"numbers":[1,2,3,4]}
```

и возвращает:

```json
{"result":10,"count":4}
```

Изначально handler использовал `encoding/json`, из-за чего на большом массиве создавался `[]int`. Для простого endpoint это лишняя работа: нам не нужен весь массив, нужна только сумма и количество.

## Baseline

```text
BenchmarkSumHandler-16    8204    128254 ns/op    38053 B/op    44 allocs/op
```

Главная проблема baseline: лишние выделения памяти и CPU на декодирование JSON-массива в срез.

## Оптимизация 1: ручной parser

Я оставил внешний формат JSON таким же, но начал проходить по `numbers` вручную и считать сумму сразу по body.

```text
BenchmarkSumHandler-16    101634    11813 ns/op    11071 B/op    25 allocs/op
```

Это основной выигрыш: меньше CPU и меньше памяти, потому что `[]int` больше не создается.

## Оптимизация 2: дешевый ответ

Успешный ответ `/sum` маленький и фиксированный по структуре, поэтому вместо `json.Encoder` используется сборка через `strconv.AppendInt`.

```text
BenchmarkSumHandler-16          98494     11736 ns/op    11095 B/op    24 allocs/op
BenchmarkSumNumbers-16         213182      5699 ns/op        0 B/op     0 allocs/op
BenchmarkWriteSumResponse-16 15021103        73.24 ns/op    64 B/op     1 allocs/op
```

На общем handler это уже небольшой выигрыш, но микро-benchmark показывает, что core parser работает без аллокаций.

## Итог

Ручная сводка лежит в `task5/profiles/benchstat-summary.txt`.

```text
time:   128254 ns/op -> 11736 ns/op   около -90.85%
memory: 38053 B/op   -> 11095 B/op    около -70.84%
allocs: 44 allocs/op -> 24 allocs/op  около -45.45%
```

## pprof и trace

В коде подключен `net/http/pprof`, поэтому профили снимаются с живого сервера:

```bash
curl 'http://localhost:8080/debug/pprof/profile?seconds=20' -o task5/profiles/cpu.pprof
curl http://localhost:8080/debug/pprof/heap -o task5/profiles/heap.pprof
curl 'http://localhost:8080/debug/pprof/trace?seconds=5' -o task5/profiles/trace.out
```

Бинарные профили не коммичу, потому что они тяжелые и зависят от конкретного запуска. Команды для воспроизведения лежат в `task5/docs/profiling.md`.
