#!/usr/bin/env python3

import numpy as np
import matplotlib.pyplot as plt

SERIES = ['5 (5 sets)','10 (18 sets)','15 (26 sets)','20 (36 sets)', '20 (59 sets)', '20 (134 sets)', '20 (224 sets)']

# SB measurements are in seconds
SB_BRUTEFORCE = np.array([0.0004289590069674887,0.02949886299757054,0.23785929400037276,1.0292101230006665,634.6410075809981,np.nan,np.nan])
SB_BRUTEFORCE_OPTIMIZED = np.array([0.0002906800000346266,0.013687632002984174,0.07711116800055606,0.35154915799648734,17.407587075002084,13.963323789001151,41.45156612899882])
SB_BOUNDED_SEARCHTREE = np.array([0.00050986600399483,0.006707303997245617,0.03380671800550772,0.093757894996088,1.0987030129981576,1.536047800000233,3.441100568001275])

# Our measurements are in milliseconds
GOLANG_BRUTEFORCE = np.array([1,98,689,3408,49400,132802,583517]) / 1000.0
GOLANG_BETTERSET = np.array([1, 47, 353, 1541, 17276, 59251, 285709]) / 1000.0
GOLANG_BITMAPSET = np.array([0.1, 11, 66, 268, 14368, 11915, 60272]) / 1000.0
GOLANG_INPLACE = np.array([0.1, 8, 52, 242, 6198, 10284, 51784]) / 1000.0
GOLANG_CACHE = np.array([0.1, 1, 9, 39, 608, 1747, 8032]) / 1000.0

#plt.plot(SERIES, SB_BRUTEFORCE, label="SB Bruteforce (naive)", color="blue")
plt.plot(SERIES, SB_BRUTEFORCE_OPTIMIZED, label="SB Bruteforce", color="cyan")
plt.plot(SERIES, SB_BOUNDED_SEARCHTREE, label="SB Bounded Searchtree", color="green")

plt.plot(SERIES, GOLANG_BRUTEFORCE, label="Golang Bruteforce", color="#000")
plt.plot(SERIES, GOLANG_BETTERSET, label="Golang Bruteforce (better sets)", color="#333")
plt.plot(SERIES, GOLANG_BITMAPSET, label="Golang Bruteforce (bitmap sets)", color="#666")
plt.plot(SERIES, GOLANG_INPLACE, label="Golang Bruteforce (bitmap sets, inplace operations)", color="#999")
plt.plot(SERIES, GOLANG_CACHE, label="Golang Bruteforce (bitmap sets, inplace operations, cache items)", color="#CCC")

plt.title("Comparison of Python and Golang B3 checker")
plt.xlabel("Number of processes (sets)")
plt.ylabel("Time [s]")
plt.legend()

plt.yscale("log")

plt.show()
