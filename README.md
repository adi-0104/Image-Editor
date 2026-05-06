# Parallel Image Editor

A concurrent image processing system in Go that applies convolution-based effects (sharpen, blur, edge detection, grayscale) to batches of PNG images. The project explores two parallelization strategies and benchmarks them against a sequential baseline.

## How It Works

The editor reads a JSON manifest (`effects.txt`) that lists input images and the effects to apply to each one. It supports three execution modes:

| Mode | Description |
|------|-------------|
| `sequential` | Processes images one at a time (baseline) |
| `parfiles` | Multiple images processed in parallel — goroutines pull tasks from a shared queue |
| `parslices` | Each image is split into horizontal row slices and processed by multiple goroutines |

Effects are applied using 3×3 kernel convolution (zero-padded boundaries), with pointer-swapping between successive effects to avoid copying pixel data.

## Architecture

```
editor/editor.go        Entry point — parses CLI args, builds config
scheduler/
  scheduler.go          Dispatches to the correct mode
  sequential.go         Sequential baseline
  parfiles.go           File-level parallelism (goroutine worker pool)
  parslices.go          Slice-level parallelism (row-chunked goroutines)
  tas.go                Custom Test-And-Set spinlock + thread-safe task queue
  task.go               Task struct and shared image processing logic
png/
  png.go                Image loading, saving, buffer management
  effects.go            Convolution kernels and effect application
```

**File-level parallelism (`parfiles`):** A task queue is populated from the JSON manifest. Worker goroutines (up to `min(thread_count, num_images)`) pop tasks from the queue, protected by a custom TAS lock built on `atomic.CompareAndSwapUint32`. Each goroutine fully processes one image before grabbing the next. A `sync.WaitGroup` coordinates shutdown.

**Slice-level parallelism (`parslices`):** Images are processed one at a time, but each effect is applied in parallel. The image is divided into horizontal row chunks, one per goroutine. A `WaitGroup` barrier between effects ensures correctness — since convolutions read from neighboring rows, all goroutines must finish effect *E<sub>i</sub>* before any starts *E<sub>i+1</sub>*.

## Running It

```bash
# download the data folder (not included in repo) and place it in proj1/
cd proj1/editor

# sequential
go run editor.go small

# file-level parallelism with 8 threads
go run editor.go small parfiles 8

# slice-level parallelism with 4 threads
go run editor.go big parslices 4

# multiple datasets
go run editor.go big+small parfiles 6
```

Output images are written to `proj1/data/out/`.

## Performance

Benchmarked on UChicago's Peanut HPC cluster. Sequential baseline: **8.7s** (small), **40.1s** (mixture), **98.6s** (big).

### File-level parallelism

Near-linear speedup — up to **7.7×** on 12 threads. The entire pipeline (load → convolve → save) runs in parallel, so nearly 100% of the work is parallelizable. The practical ceiling is 10× since there are only 10 images in the batch.

![ParallelFiles Speedup](proj1/benchmark/speedup-images.png)

### Slice-level parallelism

More modest gains — up to **1.9×** on 12 threads. Image I/O (load/save) stays sequential and accounts for roughly half the runtime, capping the theoretical speedup at ~2× by Amdahl's law.

![ParallelSlices Speedup](proj1/benchmark/speedup-slice.png)
