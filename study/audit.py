"""Independent exhaustive audit using CPython SequenceMatcher and dense LCS."""
import csv
import hashlib
from itertools import product
from pathlib import Path
import sys

ROOT=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(ROOT/"reference"))
import difflib


def lcs(a,b):
    # Independent dense dynamic programming with explicit table boundaries.
    f=[[0]*(len(b)+1) for _ in range(len(a)+1)]
    for i,x in enumerate(a,1):
        for j,y in enumerate(b,1):
            f[i][j]=1+f[i-1][j-1] if x==y else max(f[i-1][j],f[i][j-1])
    return f[-1][-1]


def greedy(a,b):
    return sum(s.size for s in difflib.SequenceMatcher(None,a,b).get_matching_blocks())


def verify():
    for line in (ROOT/"reference.sha256").read_text().splitlines():
        digest,name=line.split()
        if hashlib.sha256((ROOT/name).read_bytes()).hexdigest()!=digest:
            raise ValueError(f"Reference drift: {name}")


def main():
    verify()
    rows=list(csv.DictReader((ROOT/"evidence/exhaustive.csv").open()))
    if len(rows)!=81:
        raise ValueError("Expected depths 0 through 8")
    total=0
    for index,r in enumerate(rows):
        i,j=divmod(index,9)
        count=worse=asymmetric=worst=0
        wa=wb=""
        for a in product("01",repeat=i):
            for b in product("01",repeat=j):
                g=greedy(a,b)
                delta=2*(lcs(a,b)-g)
                count+=1
                worse+=delta>0
                asymmetric+=g!=greedy(b,a)
                if delta>worst:
                    worst,wa,wb=delta,"".join(a),"".join(b)
        expected=[str(v) for v in (i,j,count,worse,asymmetric,worst,wa,wb)]
        if list(r.values())!=expected:
            raise ValueError((r,expected))
        total+=count
    print(f"Verified {len(rows)} aggregate cells and witnesses from {total} ordered pairs")


if __name__=="__main__":
    main()
