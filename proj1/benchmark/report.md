# Project 1: Report

## 1. Implementation Strategies

| Strategy | Description | Parallelization Level |
|---|---|---|
| Sequential | Images processed one at a time; effects applied in order | None |
| ParallelFiles | Worker goroutines pull images from a TAS-locked queue; each image is processed fully by one goroutine | Image-level |
| ParallelSlices | Images processed one at a time; each effect is applied to horizontal slices of the image in parallel by multiple goroutines | Effect-level (intra-image) |

## 2. Design and Implementation

### 2.1 Image Processing Pipeline

Each image is processed by applying a sequence of kernel convolutions. The system uses two in-memory image buffers (`in` and `out`) and swaps their pointers between effects via `img.Swap()`. This avoids copying pixel data and allows each effect to read from the previous effect's output as its input.

Convolutions use zero-padding for boundary pixels and clamp output values to `[0, 65535]` for RGBA64.

### 2.2 Job Queue and TAS Lock

A FIFO task queue (`Queue`) is populated sequentially from `effects.txt`. Concurrent access in `RunParallelFiles` is protected by a Test-And-Set (TAS) lock implemented with `atomic.CompareAndSwapUint32`. Each worker goroutine holds the lock only during the `pop()` call, minimising contention.

### 2.3 Image Effects

| Effect | Kernel | Description |
|---|---|---|
| Sharpen (S) | `{0,-1,0,-1,5,-1,0,-1,0}` | Enhances edges and fine detail |
| Edge (E) | `{-1,-1,-1,-1,8,-1,-1,-1,-1}` | Detects boundaries in the image |
| Blur (B) | `{1/9, …, 1/9}` (nine equal weights) | Smooths the image by averaging a 3×3 neighbourhood |
| Grayscale (G) | N/A | Replaces each pixel's RGB channels with their average |

### 2.4 Parallelization Strategies

**Sequential (`RunSequential`):** A single goroutine reads tasks from `effects.txt` and calls `processTask` for each image. Serves as the baseline.

**ParallelFiles (`RunParallelFiles`):** `min(threadCount, numImages)` worker goroutines are spawned. Each goroutine calls `q.pop()` (protected by TAS lock) and processes the retrieved image fully before fetching the next task. A `sync.WaitGroup` synchronises completion.

**ParallelSlices (`RunParallelSlices`):** Images are processed sequentially. For each effect on each image, `threadCount` goroutines are spawned; goroutine `i` applies the effect to rows `[startY, endY)` where `startY = minY + i * (height / threadCount)`. A `sync.WaitGroup` ensures all goroutines finish one effect before the next begins (effect-chain dependency). Image I/O (load and save) is always sequential.

## 3. Performance Analysis

> **How to reproduce:** From `proj1/benchmark/`, submit both jobs simultaneously: `sbatch benchmark-tp.sh && sbatch benchmark-proj1.sh`. The first writes `tp_results.csv` (T and Tp at 1 thread); the second writes `results.csv` and generates the speedup graphs. make sure to change the sbatch paramters to your email address and required paths 

### 3.1 Sequential Baseline

Run 5 times; best (lowest) time reported.

| Dataset | Sequential Time (s) |
|---|---|
| small | 8.66 |
| mixture | 40.14 |
| big | 98.63 |

### 3.2 Amdahl's Law — ParallelFiles

**1-thread measurements** (from `tp_results.csv`, run `benchmark-tp.sh` to populate):

| Dataset | T (ms) | Tp (ms) | P = Tp/T | Upper Bound (∞ threads) |
|---|---|---|---|---|
| small | 8,897 | 8,897 | ≈ 1.000 | ≤ 10× (image count limit) |
| mixture | 34,324 | 34,323 | ≈ 1.000 | ≤ 10× (image count limit) |
| big | 83,698 | 83,698 | ≈ 1.000 | ≤ 10× (image count limit) |

Amdahl's law:

```
Speedup(N) = 1 / ((1 − P) + P/N)
Upper Bound = 1 / (1 − P)
```

For ParallelFiles, Tp captures essentially all image processing (load + convolve + save). The sequential fraction is only JSON parsing and goroutine setup — sub-millisecond and unmeasurable at this resolution — so P ≈ 1.000 and the theoretical Amdahl upper bound is effectively N (linear speedup). However, the practical ceiling is **10×** since there are only 10 images — no matter how many threads are used, at most 10 can be working simultaneously.

**Multi-thread speedup** (speedup = sequential time / parallel time):

| Threads | small speedup | mixture speedup | big speedup | Practical limit (10 images) |
|---|---|---|---|---|
| 2 | 1.96 | 1.59 | 1.96 | 2.00 |
| 4 | 3.17 | 2.85 | 3.19 | 4.00 |
| 6 | 4.87 | 3.20 | 4.46 | 6.00 |
| 8 | 5.85 | 3.34 | 5.16 | 8.00 |
| 12 | 7.66 | 3.46 | 6.82 | 10.00 |

![ParallelFiles Speedup](speedup-images.png)

### 3.3 Amdahl's Law — ParallelSlices

**1-thread measurements** (from `tp_results.csv`):

| Dataset | T (ms) | Tp (ms) | P = Tp/T | Upper Bound (∞ threads) |
|---|---|---|---|---|
| small | 8,884 | 5,536 | 0.623 | 2.65× |
| mixture | 34,379 | 17,783 | 0.517 | 2.07× |
| big | 83,239 | 43,235 | 0.519 | 2.08× |

For ParallelSlices, Tp captures only the convolution work inside `wg.Wait()` blocks. Image I/O (Load and Save) is excluded and forms the sequential fraction (Ts = T − Tp), so P is substantially lower than for ParallelFiles. For the big dataset, Ts ≈ 40,004 ms — nearly half the runtime is sequential I/O.

**Multi-thread speedup:**

| Threads | small speedup | mixture speedup | big speedup | Amdahl limit (big, P=0.519) |
|---|---|---|---|---|
| 2 | 1.25 | 1.30 | 1.32 | 1.35 |
| 4 | 1.56 | 1.55 | 1.58 | 1.64 |
| 6 | 1.72 | 1.68 | 1.71 | 1.76 |
| 8 | 1.72 | 1.72 | 1.77 | 1.83 |
| 12 | 1.94 | 1.79 | 1.85 | 1.91 |

![ParallelSlices Speedup](speedup-slice.png)

## 4. Summary & Analysis

### Hotspots and Bottlenecks in the Sequential Program

The sequential runtime is dominated by two operations: **file I/O** (loading and saving PNG files) and **CPU-bound convolution** (applying 3×3 kernels to every pixel). Both must happen for every image and cannot be avoided. The JSON parsing overhead is negligible by comparison.

### Which Parallel Implementation Performs Better, and Why

**ParallelFiles achieves significantly higher speedup** (up to ~7.66× on 12 threads for the small dataset; ~6.82× for big) compared to ParallelSlices (~1.94× across all datasets). The reason is the fraction of parallelisable work:

- In ParallelFiles, each goroutine handles an entire image — both its I/O and its convolution. The sequential overhead is only queue management (sub-millisecond), so P ≈ 1.000 and the theoretical ceiling is effectively linear (≈ N).
- In ParallelSlices, image Load and Save always execute on the main goroutine. This sequential I/O fraction limits P to 0.52–0.62 (depending on dataset), directly capping speedup at 2.07–2.65× by Amdahl's law no matter how many threads are used.

### Effect of Problem Size on Performance

- **ParallelFiles:** Larger images (big dataset) have more computation per image relative to queue-access overhead, so the effective P is lower for large images and higher for small ones. Paradoxically, the big dataset shows *lower* actual speedup at high thread counts than small, suggesting that with fewer total images the queue empties before all threads can be usefully occupied.
- **ParallelSlices:** Problem size has little effect on speedup because the I/O fraction (Ts) scales proportionally with image size — bigger images take longer to load and save *and* longer to convolve. P stays roughly constant across datasets, which is confirmed by the near-identical speedup curves for small/mixture/big in the parslices graph.

### Closeness to Amdahl's Law Predictions

- **ParallelSlices** closely tracks its Amdahl's law limit. The big dataset predicts a cap of 2.08× at ∞ threads; actual speedup at 12 threads is 1.85×, which closely approaches it. The model fits tightly because the sequential I/O fraction is well-defined and significant.
- **ParallelFiles** deviates from the Amdahl prediction (which would suggest linear speedup). Actual speedups fall well short of N because: (1) TAS lock contention on `q.pop()` grows with thread count, and (2) the queue has only 10 images 

### Potential Performance Improvements

- **Lock-free queue (ParallelFiles):** Replacing the TAS busy-spin with a **compare-and-swap** linked-list queue or **channel-based** work distribution would reduce contention at high thread counts.
- **GOMAXPROCS tuning:** Ensuring `GOMAXPROCS` equals the physical core count allows goroutines to truly run in parallel rather than time-sharing on fewer OS threads.
