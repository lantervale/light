Measuring light#331 point 2. Never merged.

`KIT` is a folder holding `bin/replay` (`tools/replay` built), `libwgpu_native.dylib` and an empty `wiki/`.

1. Clone `lantervale/v8go-tommie` at `light-dev/plain-callback`, and write a `go.work` that uses it and this tree.
2. New: `python3 measure331/instrument.py measure331`, then
   `GOWORK=<that go.work> CGO_CXXFLAGS=-nostdinc++ go build -tags v8 -o $KIT/bin/light-tally-n ./cmd/light`.
3. Old: `git checkout . && git checkout origin/main -- pkg internal`, then instrument again and build with `GOWORK=off`
   to `$KIT/bin/light-tally-o`. `git reset --hard` after.
4. Record each page once: `WIKI=fr KIT=… python3 measure331/panel.py $KIT/bin/light-tally-o rec record`, then `WIKI=en`.
5. Five rounds, old and new in turn: `WIKI=$w KIT=… python3 measure331/panel.py $KIT/bin/light-tally-$b $w-p$b$i`, with `w` in
   fr en, `b` in o n, `i` from 1 to 5.
6. From `$KIT/wiki`: `python3 <this folder>/read.py`. `share` is the script's time, style and layout left out; `js` what is
   spent in V8, crossings included.
