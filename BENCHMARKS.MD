# Benchmarks

Run:
```bash
go test ./internal/worker -bench=. -benchtime=2s -benchmem
ok      api-test/internal/worker        0.306s
```

# Environment

CPU: 12th Gen Intel(R) Core(TM) i5-12400F
RAM: 32 GB
OS: Windows 10
Go: go1.24.5 windows/amd64
Date: 2025-11-13