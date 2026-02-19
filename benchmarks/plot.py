import csv
import matplotlib.pyplot as plt

versions = []
alloc = []
time = []

with open("benchmarks/metrics.csv") as f:
    reader = csv.DictReader(f)
    for row in reader:
        versions.append(row["version"])
        alloc.append(float(row["alloc_kb"]))
        time.append(float(row["time_s"]))

# Memory graph
plt.figure()
plt.bar(versions, alloc)
plt.title("Memory Usage (KB)")
plt.ylabel("KB")
plt.savefig("docs/graphs/memory.png")

# Time graph
plt.figure()
plt.bar(versions, time)
plt.title("Execution Time (s)")
plt.ylabel("Seconds")
plt.savefig("docs/graphs/time.png")

print("Graphs generated")
