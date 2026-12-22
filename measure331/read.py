import statistics as st
def row(f):
    d={}
    for l in open(f):
        k,c,t=l.split("\t"); d[k]=(int(c),float(t))
    skip={"op:computed","op:box","op:laid","op:viewport","op:clientBox"}
    return dict(share=sum(t for k,(c,t) in d.items() if k not in skip),js=d["js"][1],calls=sum(c for k,(c,t) in d.items() if k[:3]=="op:"))
for w in("fr","en"):
    for b in "on":
        r=[row(f"tally-{w}-p{b}{i}.tsv") for i in range(1,6)]
        print(w,"new" if b=="n" else "old",{k:round(st.median(x[k] for x in r),1) for k in r[0]},"js",[round(x["js"]) for x in r],"share",[round(x["share"]) for x in r])
