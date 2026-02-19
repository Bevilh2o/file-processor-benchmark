## Notes

## Naive version
RAM: Picco evidente, poi memoria liberata
Time: 2.7s
CPU: user 1.2 / sys 2.0s
Osservazioni: il programma carica tutto il file in memoria, esecuzione veloce ma con uso RAM elevato.

## Streaming version
RAM: Utilizzo stabile durante tutta l'esecuzione, nessun picco evidente.
Time: 0.9s
CPU: user 0.8 / sys 0.2s
Osservazioni: Lettura streaming ha mantenuto memoria costante e comportamento più efficente rispetto alla versione naive.

##Profiling streaming

Alloc: ~170 KB → ~176 KB
TotalAlloc: invariato
Sys: ~5975 KB
NumGC: 0

Osservazioni: memoria praticamente stabile durante tutta l’esecuzione

##Profiling naive

Alloc: ~170 KB → ~1.95 GB
TotalAlloc: ~1.95 GB
Sys: ~1.96 GB
NumGC: 2

Osservazioni: caricamento completo del file provoca enorme pressione sulla memoria e attivazione del garbage collector, confermando la scarsa scalabilità dell’approccio naive.
