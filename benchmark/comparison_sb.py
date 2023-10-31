#!/usr/bin/env python3

import numpy as np
import matplotlib.pyplot as plt

SERIES = ['5 (5)','10 (18)','15 (26)','20 (36)', '20 (59)', '20 (134)', '20 (224)']

# SB measurements are in seconds
B3_SB_BRUTEFORCE = np.array([0.0004289590069674887,0.02949886299757054,0.23785929400037276,1.0292101230006665,634.6410075809981,np.nan,np.nan])
B3_SB_BRUTEFORCE_OPTIMIZED = np.array([0.0002906800000346266,0.013687632002984174,0.07711116800055606,0.35154915799648734,17.407587075002084,13.963323789001151,41.45156612899882])
B3_SB_BOUNDED_SEARCHTREE = np.array([0.00050986600399483,0.006707303997245617,0.03380671800550772,0.093757894996088,1.0987030129981576,1.536047800000233,3.441100568001275])

# Our measurements are in milliseconds
B3_GOLANG_BRUTEFORCE = np.array([1,98,689,3408,49400,132802,583517]) / 1000.0
B3_GOLANG_BETTERSET = np.array([1, 47, 353, 1541, 17276, 59251, 285709]) / 1000.0
B3_GOLANG_BITMAPSET = np.array([0.1, 11, 66, 268, 14368, 11915, 60272]) / 1000.0
B3_GOLANG_INPLACE = np.array([0.1, 8, 52, 242, 6198, 10284, 51784]) / 1000.0
B3_GOLANG_CACHE = np.array([0.1, 1, 7, 33, 504, 1568, 7780]) / 1000.0

# From now on in microseconds
B3_GOLANG_NO_CARTESIAN = np.array([7, 665, 4090, 17135, 512259, 711766, 3397462]) / 1000000.0
TOLERATED_GOLANG = np.array([35, 1135, 32609, 1501553, 11888275, 3609751, 5588580]) / 1000000.0
TOLERATED_GOLANG_CACHE = np.array([19, 188, 4283, 131806, 177108, 176508, 160779]) / 1000000.0

# plt.plot(SERIES, SB_BRUTEFORCE, label="SB Bruteforce (naive)", color="blue")
plt.plot(SERIES, B3_SB_BRUTEFORCE_OPTIMIZED, label="[B3] SB Bruteforce", color="cyan")
plt.plot(SERIES, B3_SB_BOUNDED_SEARCHTREE,   label="[B3] SB Bounded Searchtree", color="green")

# plt.plot(SERIES, B3_GOLANG_BRUTEFORCE, label="[B3] Golang Bruteforce (initial)", color="#000")
# plt.plot(SERIES, B3_GOLANG_BETTERSET,  label="[B3] Golang Bruteforce (+ better sets)", color="#222")
# plt.plot(SERIES, B3_GOLANG_BITMAPSET,  label="[B3] Golang Bruteforce (+ bitmap sets)", color="#444")
# plt.plot(SERIES, B3_GOLANG_INPLACE,    label="[B3] Golang Bruteforce (+ inplace operations)", color="#666")
# plt.plot(SERIES, B3_GOLANG_CACHE, label="[B3] Golang Bruteforce (+ cache items)", color="#444")
plt.plot(SERIES, B3_GOLANG_NO_CARTESIAN, label="[B3] Golang Bruteforce (+ don't do duplicate work)", color="#AAA")

plt.plot(SERIES, TOLERATED_GOLANG, '--',  label="[Tolerated] Golang Bruteforce (initial)", color="#000")
plt.plot(SERIES, TOLERATED_GOLANG_CACHE, '--',  label="[Tolerated] Golang Bruteforce (+ skip known not-working)", color="#666")

plt.title("Comparison of Python and Golang B3 checker and tolerated-system construction")
plt.xlabel("Number of processes (sets per process)")
plt.ylabel("Time [s]")
plt.legend()

plt.yscale("log")

plt.show()
