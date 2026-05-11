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
cd Data-Pipelines-with-Concurrency-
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

Before involving any AI, I worked through the source material directly:

1. Watched Amrit Singh's CodeHeim Episode 21 video end-to-end to understand
   the pipeline pattern (load → resize → grayscale → save), and re-watched
   the goroutine/channel sections to make sure I could explain *why* each
   stage owns its own goroutine and closes its own output channel.
2. Cloned the upstream repository and read `main.go` and
   `image_processing/image_processing.go` line by line, then ran the program
   unchanged to see the four `Success!` lines and inspect the output images.
3. Reviewed the Go documentation on channels, `flag`, `testing`, and
   benchmarking (`go test -bench`) so I understood the standard library
   tools the assignment expects me to use.

After this baseline, I used Anthropic's Claude (claude.ai) as a study
partner for the parts of the assignment that went beyond the original
tutorial:

- **Error handling design.** The original code `panic`s on I/O failure.
  I asked Claude to compare panic-vs-error-return for this kind of pipeline,
  then decided to add an `Err` field on the `Job` struct so errors
  propagate through channels without stopping the pipeline.
- **Sequential vs concurrent toggle.** I knew I needed both modes to
  benchmark them fairly, but wasn't sure how to share code between the two
  paths without making `main.go` messy. Claude suggested keeping the
  channel-based stages for concurrent mode and writing a separate
  `RunSequential` that does the same four steps in one loop — a clearer
  fair comparison than trying to disable goroutines from inside a single
  code path.
- **Test scaffolding.** I had not used `t.TempDir()` or synthetic image
  generation in Go before. Claude showed me the idiomatic pattern, which I
  then adapted into `makeSyntheticImage` and the round-trip test.
- **Aspect-ratio resize (optional).** I asked Claude how `nfnt/resize`
  handles a zero argument; the answer (it auto-scales to preserve ratio)
  is what `ResizeKeepAspect` relies on.
- **README polish.** Claude reviewed an early draft and suggested adding
  the speedup table and the variance note.

Every line of code in this repository was typed (or pasted and then
modified) by me, and I ran every change locally before committing.
I treated Claude the way I would treat a TA in office hours: I came in
with a specific question, evaluated the answer, and only kept the parts
I understood. The full conversation transcript is in `genai_log.txt`.

## License

Apache-2.0 (inherited from the upstream CodeHeim repository).
