import csv
import matplotlib.pyplot as plt
from collections import defaultdict

# Load results
data = defaultdict(lambda: defaultdict(dict))  # data[mode][dir][threads] = time

with open("results.csv") as f:
    reader = csv.DictReader(f)
    for row in reader:
        mode    = row["mode"]
        dir_    = row["datadir"]
        threads = int(row["threads"])
        time    = float(row["time"])
        data[mode][dir_][threads] = time

dirs    = ["small", "mixture", "big"]
threads = [2, 4, 6, 8, 12]

def plot_speedup(mode, outfile):
    plt.figure(figsize=(8, 5))
    for dir_ in dirs:
        baseline = data["sequential"][dir_][1]
        speedups = [baseline / data[mode][dir_][t] for t in threads]
        plt.plot(threads, speedups, marker="o", label=dir_)

    plt.title(f"Speedup Graph — {mode}")
    plt.xlabel("Number of Threads")
    plt.ylabel("Speedup")
    plt.xticks(threads)
    plt.legend()
    plt.grid(True)
    plt.tight_layout()
    plt.savefig(outfile)
    print(f"Saved {outfile}")

plot_speedup("parfiles", "speedup-images.png")
plot_speedup("parslices", "speedup-slice.png")