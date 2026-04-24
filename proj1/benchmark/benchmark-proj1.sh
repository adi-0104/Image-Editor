#!/bin/bash
#
#SBATCH --mail-user=adii@uchicago.edu
#SBATCH --mail-type=ALL
#SBATCH --job-name=proj1_benchmark_parslices
#SBATCH --output=/home/adii/parallel-prog/project-1-adi-0104/proj1/benchmark/slurm/out/%j.%N.stdout
#SBATCH --error=/home/adii/parallel-prog/project-1-adi-0104/proj1/benchmark/slurm/out/%j.%N.stderr
#SBATCH --chdir=/home/adii/parallel-prog/project-1-adi-0104/proj1/editor
#SBATCH --partition=peanut-cpu
#SBATCH --nodes=1
#SBATCH --ntasks=1
#SBATCH --cpus-per-task=16
#SBATCH --mem-per-cpu=900
#SBATCH --exclusive
#SBATCH --time=00:35:00 


# Note: Make sure to use user-local Go installation before running the benchmark
export PATH=$HOME/go/bin:$PATH

THREADS=(2 4 6 8 12)
DIRS=(small mixture big)
RUNS=2
RESULTS="/home/adii/parallel-prog/project-1-adi-0104/proj1/benchmark/results.csv"

echo "mode,datadir,threads,time" > $RESULTS

# sequential baseline (1 thread, run 5x, take best)
for dir in "${DIRS[@]}"; do
    best=9999
    for i in $(seq 1 $RUNS); do
        t=$(go run editor.go $dir | grep -E '^[0-9]+\.[0-9]+$')
        best=$(echo -e "$best\n$t" | sort -g | head -1)
    done
    echo "sequential,$dir,1,$best" >> $RESULTS
done

# parfiles
for dir in "${DIRS[@]}"; do
    for threads in "${THREADS[@]}"; do
        best=9999
        for i in $(seq 1 $RUNS); do
            t=$(go run editor.go $dir parfiles $threads | grep -E '^[0-9]+\.[0-9]+$')
            best=$(echo -e "$best\n$t" | sort -g | head -1)
        done
        echo "parfiles,$dir,$threads,$best" >> $RESULTS
    done
done

# parslices
for dir in "${DIRS[@]}"; do
    for threads in "${THREADS[@]}"; do
        best=9999
        for i in $(seq 1 $RUNS); do
            t=$(go run editor.go $dir parslices $threads | grep -E '^[0-9]+\.[0-9]+$')
            best=$(echo -e "$best\n$t" | sort -g | head -1)
        done
        echo "parslices,$dir,$threads,$best" >> $RESULTS
    done
done

echo "Done. Results in $RESULTS"

# generate speedup graphs from results
cd /home/adii/parallel-prog/project-1-adi-0104/proj1/benchmark
python3 plot.py
