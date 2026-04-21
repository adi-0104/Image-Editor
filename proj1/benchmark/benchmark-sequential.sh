#!/bin/bash
#
#SBATCH --mail-user=adii@uchicago.edu
#SBATCH --mail-type=ALL
#SBATCH --job-name=proj1_benchmark_sequential
#SBATCH --output=/home/adii/parallel-prog/project-1-adi-0104/proj1/benchmark/slurm/out/%j.%N.stdout
#SBATCH --error=/home/adii/parallel-prog/project-1-adi-0104/proj1/benchmark/slurm/out/%j.%N.stderr
#SBATCH --chdir=/home/adii/parallel-prog/project-1-adi-0104/proj1/editor
#SBATCH --partition=peanut-cpu
#SBATCH --nodes=1
#SBATCH --ntasks=1
#SBATCH --cpus-per-task=16
#SBATCH --mem-per-cpu=900
#SBATCH --exclusive
#SBATCH --time=00:20:00

# use user-local Go installation
export PATH=$HOME/go/bin:$PATH

DIRS=(small mixture big)
RUNS=5
RESULTS="/home/adii/parallel-prog/project-1-adi-0104/proj1/benchmark/results.csv"
TP_RESULTS="/home/adii/parallel-prog/project-1-adi-0104/proj1/benchmark/tp_results.csv"

# write sequential results to a fresh results.csv
echo "mode,datadir,threads,time" > $RESULTS

# write Tp measurements separately for Amdahl's law spreadsheet
echo "datadir,T,Tp" > $TP_RESULTS

for dir in "${DIRS[@]}"; do
    best_T=9999
    best_Tp=9999

    for i in $(seq 1 $RUNS); do
        # go run prints Tp=X.XXXX on first line, T on second line
        output=$(go run editor.go $dir)
        tp=$(echo "$output" | grep "Tp=" | sed 's/Tp=//')
        t=$(echo "$output" | grep -v "Tp=")

        # keep best (lowest) T and Tp using awk for float comparison
        best_T=$(echo -e "$best_T\n$t" | awk 'NR==1{min=$1} $1<min{min=$1} END{print min}')
        best_Tp=$(echo -e "$best_Tp\n$tp" | awk 'NR==1{min=$1} $1<min{min=$1} END{print min}')
    done

    echo "sequential,$dir,1,$best_T" >> $RESULTS
    echo "$dir,$best_T,$best_Tp" >> $TP_RESULTS
done

echo "Sequential benchmarks done."
echo "Results in $RESULTS"
echo "Tp measurements in $TP_RESULTS"
