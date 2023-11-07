#!/usr/bin/env python3

from matplotlib import pyplot
import matplotlib
import numpy as np
import pandas as pd

INPUT_FILES = {
        "data/benchmark_symmetric.csv": "original",
        "data/benchmark_symmetric_trie_slicecache.csv": "trie + slice cache",
        "data/benchmark_symmetric_trie_nocache.csv": "trie - cache",
        "data/benchmark_symmetric_triecache.csv": "trie + trie cache",
        "data/benchmark_symmetric_powerset_tree.csv": "powerset tree",
}
OUTPUT_FILE = "plots/benchmark_symmetric.png"

def main():
    data = get_data()
    plot_performance(data)

def plot_performance(df: pd.DataFrame):
    fig = pyplot.figure(figsize=(14, 7), layout="constrained")

    fig.add_subplot(1, 1, 1)
    ax = fig.axes[0]

    unique_series = np.unique(df["series"])

    for operation, label in [("b3", "B3"), ("tolerated_system", "Tolerated System")]:
        for series in unique_series:
            df_subset = df[(df["operation"] == operation) & (df["series"] == series)]
            if len(df_subset) == 0:
                continue

            plot_label = f"{label} ({series})"

            ax.errorbar(
                    x="n", y="mean_duration_seconds", yerr="std_duration_seconds",
                    fmt=".--",
                    data=df_subset, label=plot_label
            )

    ax.set_title("Execution time of operations on symmetric quorum systems with N > 3F")

    ax.set_xlabel("Universe Size")

    ax.set_ylabel("Execution time [s]")
    ax.set_yscale("log")

    ax.legend()


    fig.savefig(OUTPUT_FILE, format="png")


def get_data():
    df = pd.DataFrame()

    for input_file, series in INPUT_FILES.items():
        df_local = pd.read_csv(input_file)
        df_local["series"] = series

        df = pd.concat([df, df_local])

    n = df["system"]
    n = n.apply(lambda x: int(x.split("_")[-1]))
    df["n"] = n

    df["duration_seconds"] = df["duration_microseconds"] / 1_000_000

    df = df \
            .groupby(["n", "system", "operation", "series"]) \
            .agg({
                "duration_seconds": ["mean", "std"],
            }) \
            .reset_index()

    df.columns = ["n", "system", "operation", "series", "mean_duration_seconds", "std_duration_seconds"]

    print(df)

    return df

if __name__ == "__main__":
    main()

