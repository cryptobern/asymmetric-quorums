#!/usr/bin/env python3

from typing import Dict
from matplotlib import pyplot
import numpy as np
import pandas as pd
import scipy.optimize
from numpy.polynomial.polynomial import Polynomial

INPUT_FILES = {
        "data/benchmark_symmetric.csv": "original",
        "data/benchmark_symmetric_trie_slicecache.csv": "trie_slice_cache",
        "data/benchmark_symmetric_trie_nocache.csv": "trie_no_cache",
        "data/benchmark_symmetric_triecache.csv": "trie_trie_cache",
        "data/benchmark_symmetric_powerset_tree.csv": "powerset_tree",
        "data/benchmark_symmetric_powerset_tree_norecurse.csv": "powerset_tree_norecurse",
}
OUTPUT_FILE = "plots/benchmark_symmetric.png"

SERIES = {
        ("b3", "original"):                              { "label": "B3",                                             "marker": "s", "color": "blue" },
        ("tolerated_system", "original"):                { "label": "Tolerated System",                               "marker": "o", "color": "blue" },
        ("tolerated_system", "trie_slice_cache"):        { "label": "Tolerated System (Trie, slice cache)",           "marker": "o", "color": "red" },
        ("tolerated_system", "trie_no_cache"):           { "label": "Tolerated System (Trie, no cache)",              "marker": "o", "color": "orange" },
        ("tolerated_system", "trie_trie_cache"):         { "label": "Tolerated System (Trie, trie cache)",            "marker": "o", "color": "yellow" },
        ("tolerated_system", "powerset_tree"):           { "label": "Tolerated System (Powerset tree)",               "marker": "o", "color": "green" },
        ("tolerated_system", "powerset_tree_norecurse"): { "label": "Tolerated System (Powerset tree, no recursion)", "marker": "o", "color": "lime" },
        ("find_guild", "powerset_tree_norecurse"):       { "label": "Find Guild",                                     "marker": ".", "color": "lime", "plot": False },
}

def main():
    data = get_data()
    predict_params = fit_model(data)

    plot_performance(data, predict_params)

def plot_performance(df: pd.DataFrame, predict_params: Dict):
    fig = pyplot.figure(figsize=(14, 7), layout="constrained")

    fig.add_subplot(1, 1, 1)
    ax = fig.axes[0]

    unique_series = np.unique(df["series"])
    unique_operations = np.unique(df["operation"])

    for operation in unique_operations:
        for series in unique_series:
            df_subset = df[(df["operation"] == operation) & (df["series"] == series)]
            if len(df_subset) == 0:
                continue

            meta = SERIES[(operation, series)]
            if not meta.get("plot", True):
                continue

            label = meta["label"]

            predict_args = predict_params.get((operation, series), None)
            if predict_args is not None:
                # If fit is scipy curve_fit
                # prediction = np.power(10, model(df_subset["n"], *predict_args))
                # ax.plot(df_subset["n"], prediction, '--', color=meta["color"])

                a = round(predict_args[0], 3)
                b = round(predict_args[1], 3)
                label += f" ({a}*x + {b})"

            ax.errorbar(
                    x="n",
                    y="mean_duration_seconds",
                    # yerr="std_duration_seconds",
                    marker=meta["marker"],
                    linestyle="--",
                    data=df_subset,
                    label=label,
                    color=meta["color"],
            )


    ax.set_title("Execution time of operations on symmetric quorum systems with N > 3F")

    ax.set_xlabel("Universe Size")

    ax.set_ylabel("Execution time [s]")
    ax.set_yscale("log")

    ax.legend()


    fig.savefig(OUTPUT_FILE, format="png")

def model(x, a, b):
    return a*x + b

def fit_model(df: pd.DataFrame):
    out = {}

    unique_series = np.unique(df["series"])
    unique_operations = np.unique(df["operation"])
    for operation in unique_operations:
        for series in unique_series:
            df_subset = df[(df["operation"] == operation) & (df["series"] == series)]
            if len(df_subset) == 0:
                continue

            try:
                # We force saner choices of initial guesses to guide the fitting process
                p0 = (0.1, -5)
                # We fit to log10 of the data
                popt, pcov = scipy.optimize.curve_fit(model, df_subset["n"], np.log10(df_subset["mean_duration_seconds"]), p0=p0)
                # print(f"{operation} {series}")
                # print(popt)
                # print(f"Quality check: {np.linalg.cond(pcov)} should be small")
                out[(operation, series)] = popt

            except RuntimeError:
                print("Runtime error :(")


    return out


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

    # df["mean_duration_seconds"] = np.log10(df["mean_duration_seconds"])

    print(df)

    return df

if __name__ == "__main__":
    main()

