# File Processor — Memory Efficient Streaming vs Naive

## Overview

This project compares two file processing strategies to evaluate their impact on memory usage and performance:

- **Naive approach** — loads the entire file into memory  
- **Streaming approach** — processes the file line by line  

The goal is to demonstrate how different approaches affect scalability when working with large files.

---

## Key Findings

- The streaming version kept memory usage almost constant (~170KB)
- Execution time improved by ~3x
- Streaming avoided garbage collector pressure

---

## Conclusion

Processing large files using a streaming approach provides:

- predictable memory usage  
- improved scalability  
- better performance  

This highlights the importance of understanding data flow and memory behavior when designing backend systems.

---

## Tech Stack

- Go  
- Linux (WSL2)  
- Python (for visualization)  

---

## How to Run

```bash
go run cmd/naive/main.go
go run cmd/streaming/main.go
