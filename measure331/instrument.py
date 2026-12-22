import os,shutil,sys
S=sys.argv[1]
os.makedirs("pkg/tally",exist_ok=True); shutil.copy(S+"/tally.go.txt","pkg/tally/tally.go")
def ed(p,*subs):
    s=open(p).read()
    for a,b in subs:
        assert s.count(a)==1,(p,a); s=s.replace(a,b)
    open(p,"w").write(s)
ed("internal/dom/runtime.go",('	r.asked = name\n	return do(','	r.asked = name\n	defer tally.Begin("op:" + name)()\n	return do('),('	"github.com/lantervale/light/pkg/script"\n','	"github.com/lantervale/light/pkg/script"\n	"github.com/lantervale/light/pkg/tally"\n'))
ed("pkg/script/engine_v8.go",('	outermost := c.depth == 1\n','	outermost := c.depth == 1\n	if outermost {\n		defer tally.Begin("js")()\n	}\n'),('	v8 "github.com/lantervale/v8go-tommie"\n','	v8 "github.com/lantervale/v8go-tommie"\n	"github.com/lantervale/light/pkg/tally"\n'))
