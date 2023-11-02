#!/usr/bin/env python3

from matplotlib import pyplot
import matplotlib
import numpy as np
import pandas as pd

INPUT_FILE = "data/benchmark_symmetric.csv"
OUTPUT_FILE = "plots/benchmark_symmetric.png"

def main():
    data = get_data()
    plot_performance(data)

def plot_performance(df: pd.DataFrame):
    fig = pyplot.figure(figsize=(14, 7), layout="constrained")

    fig.add_subplot(1, 1, 1)
    ax = fig.axes[0]

    for operation, label in [("b3", "B3"), ("tolerated_system", "Tolerated System")]:
        df_subset = df[df["operation"] == operation]

        ax.errorbar(
                x="n", y="mean_duration_seconds", yerr="std_duration_seconds",
                fmt=".--",
                data=df_subset, label=label
        )

    ax.set_title("Execution time of operations on symmetric quorum systems with N > 3F")

    ax.set_xlabel("Universe Size")

    ax.set_ylabel("Execution time [s]")
    ax.set_yscale("log")

    ax.legend()


    fig.savefig(OUTPUT_FILE, format="png")


def get_data():
    df = pd.read_csv(INPUT_FILE)

    n = df["system"]
    n = n.apply(lambda x: int(x.split("_")[-1]))
    df["n"] = n

    df["duration_seconds"] = df["duration_microseconds"] / 1_000_000

    df = df \
            .groupby(["n", "system", "operation"]) \
            .agg({
                "duration_seconds": ["mean", "std"],
            }) \
            .reset_index()

    df.columns = ["n", "system", "operation", "mean_duration_seconds", "std_duration_seconds"]

    return df

if __name__ == "__main__":
    main()

