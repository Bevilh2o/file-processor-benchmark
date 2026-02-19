# Benchmark Summary

## Naive

Alloc: ~170 KB → ~1.95 GB
TotalAlloc: ~1.95 GB
Sys: ~1.96 GB
NumGC: 2
Time: 2.99s

## Streaming

Alloc: ~170 KB → ~176 KB
TotalAlloc: ~176 KB
Sys: ~6.2 MB
NumGC: 0
Time: 0.99s

## Conclusione

La versione streaming mantiene un utilizzo di memoria costante e riduce drasticamente le allocazioni rispetto alla versione naive.
Il tempo di esecuzione è circa 3x più veloce e non introduce pressione sul garbage collector.

Questo dimostra che la lettura in streaming è significativamente più scalabile e prevedibile per file di grandi dimensioni.
