"""Rebuild the technical report from the checked-in CSV and JSON artifacts."""
import csv
import json
import random
import statistics
import textwrap
from pathlib import Path

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
from matplotlib.backends.backend_pdf import PdfPages

ROOT = Path(__file__).resolve().parents[1]
DATA = ROOT/"evidence"
INK, BLUE, GREEN, RED, GREY = "#132944","#315EB0","#007865","#BE482A","#51667A"
plt.rcParams.update({"font.family":"DejaVu Sans","font.size":9,"text.color":INK,
                     "axes.labelcolor":INK,"legend.frameon":False,"axes.edgecolor":"#A6BBCC",
                     "axes.spines.top":False,"axes.spines.right":False,
                     "ytick.color":GREY,"xtick.color":GREY,"pdf.fonttype":42})


def rows(name):
    with (DATA/name).open() as f:
        return list(csv.DictReader(f))


def summary():
    out=[]
    rng=random.Random(741)
    for family in ["sparse","wide","rotation","prefix","periodic"]:
        values=[r for r in rows("sweep.csv") if r["family"]==family]
        def delta(n):
            return {int(r["seed"]):int(r["auto"])-int(r["plain"]) for r in values if int(r["size"])==n}
        first,second=delta(199),delta(200)
        if first.keys()!=second.keys():raise ValueError("unpaired sweep")
        effect=[second[i]-first[i] for i in first]
        lo=hi=""
        if len(effect)>1:
            means=sorted(statistics.mean(rng.choices(effect,k=len(effect))) for _ in range(4000))
            lo,hi=means[99],means[3899]
        out.append([family,len(effect),statistics.mean(effect),lo,hi])
    with (DATA/"contrast.csv").open("w",newline="") as f:
        w=csv.writer(f,lineterminator="\n")
        w.writerow(["family","pairs","mean_change_in_excess","p025","p975"])
        w.writerows(out)
    return out


def page(index,title,sub):
    fig=plt.figure(figsize=(8.5,11))
    fig.text(.085,.935,"DELTA LAB    /    SOFTWARE EXPERIMENTS",color=GREEN,weight="bold")
    fig.text(.915,.935,f"0{index}   /   04",ha="right",color=GREY)
    fig.text(.085,.861,title,weight="bold",fontsize=22)
    fig.text(.085,.815,sub,fontsize=11)
    ax=fig.add_axes([.163,.487,.728,.26])
    ax.set_axisbelow(True)
    ax.grid(axis="y",color="#E2EAF1")
    return fig,ax


def finish(pdf,fig,ax,name,sections):
    for (title,body),y in zip(sections,[.375,.212]):
        fig.text(.085,y,title,color=GREEN,fontsize=13,weight="bold")
        fig.text(.085,y-.022,textwrap.fill(body,width=86),va="top",linespacing=1.42,fontsize=10.4)
    fig.text(.085,.047,"AI-ASSISTED ENGINEERING STUDY     /     SYNTHETIC BENCHMARKS",size=8,color=GREY)
    fig.text(.915,.047,name.upper(),ha="right",size=8,color=GREEN)
    pdf.savefig(fig)
    fig.canvas.draw()
    bounds=ax.get_tightbbox(fig.canvas.get_renderer()).transformed(fig.dpi_scale_trans.inverted())
    fig.savefig(DATA/(name+".png"),bbox_inches=bounds.padded(.13),dpi=180)
    plt.close(fig)


def main():
    sweep=rows("sweep.csv")
    stats=summary()
    with PdfPages(ROOT/"DeltaLab_Report.pdf",metadata={"Title":"DeltaLab | The price of compatibility"}) as pdf:
        fig,ax=page(1,"One changed line, 400 edits","What happens when a diff engine stops using frequent lines as anchors?")
        for key,color,label in [("auto",RED,"Python-compatible"),("exact",GREEN,"Minimum edit cost")]:
            xs=sorted({int(r["size"]) for r in sweep if 192<=int(r["size"])<=202})
            ys=[statistics.mean(int(r[key]) for r in sweep if r["family"]=="prefix" and int(r["size"])==x) for x in xs]
            ax.plot(xs,ys,color=color,marker="o",lw=2,label=label)
        ax.set(xlabel="Tokens per input",ylabel="Mean insertions + deletions",ylim=(-18,470),xticks=xs)
        ax.legend(loc="upper left")
        ax.annotate("Filter switches on",xy=(200,400),xytext=(195,290),arrowprops={"arrowstyle":"->","color":INK})
        finish(pdf,fig,ax,"threshold",[
            ("A boundary in the matching rule","Both inputs share the same tail. Only the first token changes. At length 199, matching retains the tail. At 200, all four common symbols in these runs become ineligible as anchor seeds. The first pair differs, so boundary extension cannot recover the tail. The result replaces both complete sequences."),
            ("Compatibility and edit cost answer different questions","The port preserves this behavior to match CPython 3.10.14. The separate patch tool uses an exact longest common subsequence. One deletion and one insertion suffice at either length. The curve averages 32 synthetic prefix pairs at each sampled size. Connecting lines guide the eye.")])
        ex=rows("exhaustive.csv")
        if len(ex)!=81:raise ValueError("Run the default exhaustive design first")
        fig,ax=page(2,"How often is the greedy script longer?","Each square gives the fraction of ordered binary word pairs with excess edits.")
        z=[[100*int(x["suboptimal"])/int(x["pairs"]) for x in ex[k:k+9]] for k in range(0,81,9)]
        ax.grid(False)
        im=ax.imshow(z,origin="lower",cmap="Blues",aspect="auto")
        for i,line in enumerate(z):
            for j,v in enumerate(line):
                ax.text(j,i,f"{v:.0f}",ha="center",va="center",color="white" if v>13 else INK,size=8)
        ax.set(xlabel="Right length",ylabel="Left length",xticks=range(9),yticks=range(9))
        fig.colorbar(im,ax=ax,label="Suboptimal pairs (%)",pad=.03)
        total,bad,asym=[sum(int(r[k]) for r in ex) for k in ("pairs","suboptimal","asymmetric")]
        finish(pdf,fig,ax,"enumeration",[
            ("An exact finite population",f"Of {total:,} ordered pairs of binary words up to length eight, {bad:,} ({bad/total:.2%}) use more edits than necessary. Swapping inputs changes the greedy cost for {asym:,} pairs ({asym/total:.2%}). None reaches the popularity threshold. Local anchor choice alone explains these differences."),
            ("A reproducible counterexample","Compare 01011010 with 01110010, one symbol per record. The greedy script costs eight more edits than the minimum. The Go study compares two exact solvers. A separate Python program recomputes all 81 aggregate cells and checks the first maximum-gap witness in each. Percentages in the chart are rounded.")])
        fig,ax=page(3,"Frequency filtering changes the result","Compare each input pair with filtering enabled and disabled, then cross the threshold.")
        for i,(family,num,value,lo,hi) in enumerate(stats):
            ax.barh(i,value,color=BLUE if num>1 else GREY,height=.53)
            if num>1:ax.errorbar(value,i,xerr=[[value-lo],[hi-value]],color=INK,capsize=4)
            ax.text(value+14,i,f"{value:.1f}",va="center")
        ax.set(yticks=range(len(stats)),yticklabels=[r[0].capitalize() for r in stats],
               xlim=(0,470),xlabel="Change in mean excess edits from 199 to 200")
        ax.grid(False);ax.grid(axis="x",color="#E2EAF1")
        finish(pdf,fig,ax,"contrast",[
            ("An ablation isolates the filter","For each matched seed, subtract the unfiltered cost from the default cost at both lengths. Subtract the first difference from the second. Inputs at length 199 are prefixes of their length-200 counterparts. Wide uses 64 symbols. Sparse uses four. Both change roughly one in ten positions."),
            ("What the intervals cover","Whiskers are percentile ranges from 4,000 resamples of 32 paired seeds. Several collapse to one value. Periodic is one deterministic construction without an interval. The experiment describes these generators. It cannot estimate how often similar changes occur in actual software repositories.")])
        comp=json.loads((DATA/"compatibility.json").read_text())
        fig,ax=page(4,"What did the port reproduce?","Four renderers were compared by running the Python and Go CLIs as separate processes.")
        names=["Context","Unified","ndiff","HTML"]
        counts=[0]*4
        for r in comp["rows"]:
            if r["policy"]!="exact" or not r["passed"] or not r["label"].startswith(("seed-",)):continue
            flags="".join(arg for arg in r["argv"] if arg.startswith("-"))
            counts[1 if "u" in flags else 2 if "n" in flags else 3 if "m" in flags else 0]+=1
        ax.bar(names,counts,color=[GREEN,BLUE,INK,RED],width=.58)
        for i,v in enumerate(counts):ax.text(i,v+3,str(v),ha="center",weight="bold")
        ax.set(ylim=(0,170),ylabel="Exact matches on seeded inputs")
        finish(pdf,fig,ax,"compatibility",[
            ("Separate exact and policy-based checks",f"Of {comp['total']} subprocess comparisons, {comp['passes']['exact']} matched status, stdout and stderr exactly. Four compare final exception lines and four check the decoding error class. Two require different behavior for negative context size and escaping HTML file labels. The plot covers only the 48 seeded inputs, each run with eight flag combinations."),
            ("Limits of the evidence","Tests use fixed modification times, UTC, UTF-8 and 80-column help. They inspect input bytes, mode and modification time after each process. The synthetic cases cannot establish universal equivalence. The patch format is an independent extension. Its round-trip and rejection tests use raw bytes.")])

if __name__=="__main__":
    main()
