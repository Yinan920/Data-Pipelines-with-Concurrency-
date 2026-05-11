# Go Image Processing Pipeline (with / without Goroutines)

Week 6 Assignment — Data Pipelines with Concurrency.
Based on Amrit Singh's CodeHeim Episode 21 ([video](https://www.youtube.com/watch?v=8Rn8yOQH62k), [repo](https://github.com/code-heim/go_21_goroutines_pipeline)), with the following additions:

- `error` return values on all I/O (no more `panic`)
- `-mode=concurrent|sequential` flag — same pipeline runnable with or without goroutines
- `-keep-aspect` flag — optional aspect-ratio-preserving resize
- Unit tests for every helper in `image_processing/`
- Go benchmarks comparing sequential vs concurrent throughput
- Auto-create the `images/output/` directory at startup

## Repository Layout

```
.
├── image_processing/
│   ├── image_processing.go        # ReadImage / WriteImage / Resize / Grayscale
│   └── image_processing_test.go   # unit tests
├── images/                        # 4 input .jpeg files
│   └── output/                    # auto-created; resized + grayscale results
├── main.go                        # pipeline + CLI
├── pipeline_bench_test.go         # benchmarks
├── benchmark.txt                  # captured benchmark results
├── go.mod / go.sum
└── README.md
```

## Requirements

- Go 1.20 or higher (`go version`)
- macOS, Linux, or Windows

## Setup

```bash
git clone https://github.com/Yinan920/Data-Pipelines-with-Concurrency-.git
cd <Data-Pipelines-with-Concurrency->
go mod tidy
```

Drop **4 JPEG files** named `image1.jpeg` … `image4.jpeg` into `images/`.

## Run

```bash
# concurrent (goroutine pipeline)
go run . -mode=concurrent

# sequential baseline
go run . -mode=sequential

# preserve original aspect ratio (longest side → 500px)
go run . -mode=concurrent -keep-aspect
```

Or build a binary and run it:

```bash
go build -o image_pipeline .
./image_pipeline -mode=concurrent
```

## Test

```bash
go test ./...                 # unit tests
go test -v ./image_processing # verbose
```

## Benchmark

```bash
go test -bench=. -benchmem -run=^$ -count=3 .
```

### Results on Apple M4, Go 1.22

```
goos: darwin
goarch: arm64
pkg: goroutines_pipeline
cpu: Apple M4
BenchmarkSequential-10    15    68584806 ns/op    38745908 B/op    1000696 allocs/op
BenchmarkSequential-10    16    68695484 ns/op    38738386 B/op    1000680 allocs/op
BenchmarkSequential-10    16    68634555 ns/op    38737320 B/op    1000678 allocs/op
BenchmarkConcurrent-10    27    41465819 ns/op    38738533 B/op    1000690 allocs/op
BenchmarkConcurrent-10    26    41583117 ns/op    38738320 B/op    1000689 allocs/op
BenchmarkConcurrent-10    27    41615951 ns/op    38738039 B/op    1000688 allocs/op

```

**Summary (averaged over 3 runs):**

| Metric | Sequential | Concurrent | Speedup |
|---|---|---|---|
| Time per run | 68.64 ms | 41.55 ms | **1.65×** |
| Memory per run | 38.74 MB | 38.74 MB | identical |
| Allocations per run | ~1,000,685 | ~1,000,689 | identical |

The goroutine pipeline is **~39% faster** while using the same memory. Memory and allocation counts are essentially unchanged because the work performed is identical — only the scheduling differs. The remaining gap from the theoretical 4× ceiling (four pipeline stages) reflects unequal stage durations: `Resize` (Lanczos3) dominates the pipeline, so total time is bounded by that stage rather than by the sum.

Variance across the three runs is < 0.3% (68.58 / 68.69 / 68.63 ms for sequential), so the measurements are stable enough to treat as a reliable Monte-Carlo-style performance baseline.

## Design Notes

- **Pipeline pattern.** Each stage is a function `func(in <-chan Job) <-chan Job` that owns a goroutine writing to its output channel and `close`s it on completion. This composes cleanly: `saveStage(grayscaleStage(resizeStage(loadImage(paths))))`.
- **Error propagation.** A `Job` carries an `Err` field. If any stage fails, downstream stages skip processing but still forward the job, so `main` sees every input exactly once.
- **Sequential mode** intentionally uses no channels and no goroutines — it's the same logical work serialized into one loop, providing a fair baseline for benchmarking.
- **Aspect ratio (optional).** `ResizeKeepAspect` calls `resize.Resize(maxDim, 0, ...)` (or `0, maxDim`), which the `nfnt/resize` library treats as "scale the other dim to keep ratio".

## GenAI Tools

I used Anthropic's Claude (Claude.ai) to:
1. Plan the refactor of `main.go` into separable sequential/concurrent paths.
2. Sketch the unit-test scaffolding with `t.TempDir()` and a synthetic-image helper to avoid depending on real files.
3. Draft this README.

All code was reviewed line-by-line before committing; no AI-generated code was used without inspection. Conversation log: `genai_log.txt`.

## License

Apache-2.0 (inherited from the upstream CodeHeim repository).