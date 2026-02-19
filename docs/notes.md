## Notes

## Naive version
RAM: noticeable peak, then memory released  
Time: 2.7s  
CPU: user 1.2s / sys 2.0s  

Observations: the program loads the entire file into memory. Execution is relatively fast but with high RAM usage.

---

## Streaming version
RAM: stable usage throughout the entire execution, no visible peaks  
Time: 0.9s  
CPU: user 0.8s / sys 0.2s  

Observations: streaming the file kept memory usage constant and resulted in a more efficient behavior compared to the naive approach.

---

## Streaming profiling

Alloc: ~170 KB → ~176 KB  
TotalAlloc: unchanged  
Sys: ~5975 KB  
NumGC: 0  

Observations: memory remained essentially stable during the whole execution.

---

## Naive profiling

Alloc: ~170 KB → ~1.95 GB  
TotalAlloc: ~1.95 GB  
Sys: ~1.96 GB  
NumGC: 2  

Observations: loading the entire file into memory caused significant memory pressure and triggered garbage collection, confirming the poor scalability of the naive approach.
