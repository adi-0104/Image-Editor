#!/bin/bash
#
#SBATCH --mail-user=adii@uchicago.edu
#SBATCH --mail-type=ALL
#SBATCH --job-name=proj1_tp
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

export PATH=$HOME/go/bin:$PATH

DIRS=(small mixture big)
TP_RESULTS="/home/adii/parallel-prog/project-1-adi-0104/proj1/benchmark/tp_results.csv"

# T and Tp units: sequential=seconds (float), parfiles/parslices=milliseconds (int)
echo "mode,datadir,T,Tp,unit" > $TP_RESULTS

# extract_T and extract_Tp work for both "T=8.5678 Tp=..." and "T=3268 ms Tp=..." formats
extract_T()  { echo "$1" | grep 'T='  | sed 's/.*T=\([0-9.]*\).*/\1/'; }
extract_Tp() { echo "$1" | grep 'Tp=' | sed 's/.*Tp=\([0-9.]*\).*/\1/'; }

# sequential (outputs seconds)
for dir in "${DIRS[@]}"; do
    output=$(go run editor.go $dir)
    T=$(extract_T  "$output")
    Tp=$(extract_Tp "$output")
    echo "sequential,$dir,$T,$Tp,s" >> $TP_RESULTS
done

# parfiles (1 thread, outputs milliseconds)
for dir in "${DIRS[@]}"; do
    output=$(go run editor.go $dir parfiles 1)
    T=$(extract_T  "$output")
    Tp=$(extract_Tp "$output")
    echo "parfiles,$dir,$T,$Tp,ms" >> $TP_RESULTS
done

# parslices (1 thread, outputs milliseconds)
for dir in "${DIRS[@]}"; do
    output=$(go run editor.go $dir parslices 1)
    T=$(extract_T  "$output")
    Tp=$(extract_Tp "$output")
    echo "parslices,$dir,$T,$Tp,ms" >> $TP_RESULTS
done

echo "Tp results written to $TP_RESULTS"
