# light: building, testing and releasing

## Build from source

You need Go 1.27, [Task](https://taskfile.dev) (`brew install go-task`), a C and C++ compiler, and a
[WebGPU-capable GPU](https://github.com/lantervale/ember/blob/main/docs/01-getting-started/README.md).

light is worked on beside ember, through a Go workspace. `go.mod` pins a commit of ember; inside the workspace
the ember beside light is used instead.

```sh
mkdir lantervale && cd lantervale
git clone https://github.com/lantervale/ember.git ember
git clone https://github.com/lantervale/light.git light
go work init ./ember ./light
(cd ember && task wgpu)        # ember's WebGPU library, one time only
cd light
task run                       # light with its JavaScript engine (the v8 build tag)
task run -- https://csszengarden.com
task run:plain                 # light without a JavaScript engine: go run ./cmd/light
task app                       # macOS: dist/light.app, as a release ships it, then `open dist/light.app`
```

`task run` is `CGO_CXXFLAGS=-nostdinc++ go run -tags v8 ./cmd/light`: V8's headers need their own libc++. Without
the tag light builds on every system and runs no script; `light://config` then says no engine is built in.

### On Windows

The V8 light links on Windows (x86-64) is built for the MSVC ABI, so light is compiled there with LLVM's clang,
which targets MSVC, linking with LLD, and not with mingw-w64. You need:

- [LLVM](https://github.com/llvm/llvm-project/releases) 21 or later, from its Windows installer
  (`LLVM-<version>-win64.exe`), its `bin` folder on `PATH`: Go splits `CC` on spaces, so clang is named, not given
  by its path;
- the Microsoft C runtime and the Windows SDK, which the Visual Studio Build Tools install (the "Desktop
  development with C++" workload);
- Git Bash, or another POSIX shell, for Task and the release scripts.

```sh
export CGO_ENABLED=1 CC="clang -fuse-ld=lld" CXX="clang++ -fuse-ld=lld" CGO_CXXFLAGS=-nostdinc++
export CGO_CFLAGS="-O2 -g -DWINBOOL=BOOL -D_CRT_SECURE_NO_WARNINGS" CGO_LDFLAGS="-O2 -g -luser32 -lshell32 -ladvapi32"
go run -tags v8 ./cmd/light
```

`-fuse-ld=lld` must be in `CC`, for Go to pass the linker flags LLD takes. GLFW is written for mingw-w64: its own
copy of mingw's XInput header names `WINBOOL`, and it leaves out the system libraries mingw links by default, hence
`CGO_CFLAGS` and `CGO_LDFLAGS`. `tools/release/llvm-windows.sh` sets the same for the `windows` and `release`
workflows. On Windows on arm64 V8 is not built in: light builds there without the tag, and runs no script.

## Driving it

`light drive` serves [W3C WebDriver](https://www.w3.org/TR/webdriver2/), the protocol the web-platform-tests
runner speaks. A light started any other way serves nothing.

```sh
task run -- drive --address 127.0.0.1:4444
EMBER_HIDDEN=1 go run -tags v8 ./cmd/light drive --address 127.0.0.1:4444   # without a window on screen
```

It listens on this machine only (`127.0.0.1`, `::1` or `localhost`; any other address is refused at launch),
answers 403 to a request whose `Host` is not this machine or that carries an `Origin`, and keeps its settings,
history and cookies in memory unless `--dir` names a folder. It logs each script it stops for running too long, and
each timer that goes with one. [WebDriver](reference.md#webdriver) lists the commands.

### Measuring a page's load

A site's network moves a load's time more than most changes do. `tools/replay` records the answers a page gets, with
the time each took, and serves them again as every host they came from, so two builds load the same page over the
same network:

```sh
go run ./tools/replay -dir rec -record                 # forwards to the real hosts and keeps what they answer
go run ./tools/replay -dir rec                         # answers from rec, 404 for anything not kept
LIGHT_TIMING=1 EMBER_HIDDEN=1 go run -tags v8 ./cmd/light drive --address 127.0.0.1:4444 \
  --host-map 'wikipedia.org=127.0.0.1:8443;wikimedia.org=127.0.0.1:8443' --trust-ca rec/ca.pem
```

It listens on `127.0.0.1:8443` (`-listen`) with certificates of its own authority, `rec/ca.pem`, made the first time.
Record through light itself, driven to the page once, so the answers kept are those light asks for. A recording holds
whatever the site sent, the cookies it set apart: keep it out of the repository.

### The rendering bench's corpus

The rendering bench (`tools/bench`, the harness of ember's rendering speed strategy, ember#751) measures a fixed
corpus of pages: Wikipedia's home page, a long Wikipedia article, a GitHub repository page, ember's kit pages and
light's developer tools over the home page. `task bench:record` records it into `.bench/corpus`, one folder a
recording, with the replay tool above: each site is loaded once in a driven light and walked to its bottom, so what
it fetches as it scrolls is kept; the kit pages are exported from the ember light builds with (`EMBER_UI_EXPORT`) and
served as `kit.ember.test`. `task bench:record -- wikipedia-home` records one page again.

Beside each recording lies `looks.json`: how many elements its pages have, and how many of them are out of the flow
(`absolute` or `fixed`), as the light that recorded them laid them out. Before a page is timed it is loaded once in
each light and counted again. One that is off by more than a tenth is named as looking wrong, at the top of the report:
its times are of a broken page. With `-check` it is not timed: the check names it
last and exits 4, whatever the budgets say of the other pages. `task bench:looks -- -light BIN` keeps the counts of
recordings made before, or by a light that showed a page wrongly; use one that shows them right, as a release does.

The recordings are third-party content and stay out of the repository (`.bench/` is ignored). Each machine records
its own; `.bench/corpus/corpus.sum` lists the SHA-256 of each recording, and `tools/bench/corpus.sum` is the list of
the machine whose numbers the budgets are, so a run says when it measures another corpus than the budgets were set on.

`task bench` then runs the scenarios on the corpus: on each page, loaded in a hidden light paced at 60 frames a
second, its load (recorded until three and a half seconds after the page is complete, on every page and build, so that
what counts does not depend on when a late burst lands), its reload (the page loaded a second time in the same light,
what the light kept of the first showing in its time to shown), then five seconds at rest, four scrolls down the page (below), a pointer sweep, a hover on its first link, a
resize sweep of the window, typing in its first field, a key every 60 ms (`typing`) and every 600 (`slow-typing`: a
page that has the time to end what each key began, so what is measured is the work and not how much of it is done
before the next key), and on the devtools page a drag of the tools' split, then the
scroll again with an element selected in the Inspector. Each scenario is a recording of the Performance tab ([over WebDriver](reference.md#webdriver)),
measured in milliseconds a frame for style, layout, paint, the GPU and garbage collection, the median and 95th
percentile frame time, light's CPU per second over the scenario (from the recording's profile), kilobytes allocated a
frame, as the mean (`alloc.kb`) and the median (`alloc.median.kb`), the elements restyled, how often the window was
drawn again and for which of ember's reasons (`repaint.live`, `repaint.changed`, `repaint.input`…), and the frames
drawn. The load and the reload add the time to the page shown (`shown.ms`) and the tail (`tail.ms`): how long after the
page was complete the last frame that restyled an element began, 0 when none came after. The run's log names a page
that still restyled in the last half second of its recording. A report and the budgets keep the
number of the rule loads are recorded by (`loadRule`, 2 today, none before 28 December 2026): the load and reload rows
of two rules do not compare, and `-check` leaves them out and says so. A frame
with a garbage collection in it can count some 5 MB, which moves the mean of a scenario at rest and not its median:
read the two together. Every scenario runs three times (`-runs`), and the
table prints each measure's median with its **spread**, the median absolute deviation across the runs as a share of
the median: a budget tighter than the spread measures noise. The report goes to `.bench/report.json` with where it
ran (both commits, the machine, the load average before and after, the corpus's checksums).

```sh
task bench                                            # every page and scenario, three runs
task bench -- -pages wikipedia-home -scenarios rest,scroll -runs 5
task bench:build -- -out /path/to/other/light         # in the other checkout: the light to compare with
task bench -- -against /path/to/other/light           # the other is the base, such as main; .bench/light, or -light BIN, has the change
```

The four scrolls are told apart, as light does not do the same work for each:

- `scroll-trackpad` is a hand's: five swipes of small steps, one a frame, each with the glide that the system sends
  after the fingers, and the pointer over the middle of the page.
- `scroll-program` goes the same way in as many frames, by a script of the page, with the pointer at the same place.
  What the first costs beside it is the input's.
- `scroll-notches` is a mouse's: five spins of six notches, 80 ms apart, the page gliding from one to the next. A light
  older than its command (`light/wheel`) has it left out, and the report says so.
- `scroll` is the older one, kept as the budgets are set on it: the wheel by 120 pixels at a time, the pointer in the
  page's corner.

With `-against` the two lights alternate run by run, and a scenario has three rows: `-against`, `-light` and the
difference, which says in words which way it goes: "less with -light" is the change taking less, with every run of it
below every run of the base. It wants three runs a side at least, and of three beside three one pair in ten stands
apart by chance: take `-runs 5` to decide something. The budgets allow more than this, 5 % or twice the spread.

Build a light to compare with `task bench:build`, not `go build`. In a workspace Go names no commit for ember, so the
task writes the one it builds with into the binary. The report reads it there and calls the ember of any other
workspace build "not stamped". `light --version` names it too.

Numbers compare within one machine: the gate machine's are the budgets', a seat's own serve its before and after.
Build nothing beside a run, and run one bench at a time.

`tools/bench/budgets.json` holds the budgets: for every cost measure of every scenario (the frames are no cost), the
gate machine's median, the spread it was measured at and the **allowance**, how much worse a run may be before it is
over budget: twice that spread, five percent at least, so a noisy measure is held to its noise and a steady one close
(a change under what the bench tells apart, a twentieth of a millisecond a frame, is never over).
`task bench:budgets` sets the file from the last report (the gate machine's, after `task bench -- -runs 5`), and
`task bench -- -check` prints each measure against its budget, the ones over first, with its value, the budget, the
change, the allowance and both spreads, then the measures without a budget, and exits 3 when one is over; the gate
runs it on each rendering PR. A budget made tighter by hand, as a phase's target is met, fails until the work lands.

### Real pages before a pin

A pin of ember lands only once real pages were compared with the last release. `task pages` opens a dozen in both
lights, some very long and some of large sites, and gives a table for the pull request:

```sh
task pages -- -against /path/to/the/last/release/light
```

It counts what a reader would see: the page's height, the elements that show, those taken out of the flow, and the
widest icon. A number that differs by more than a fiftieth is a difference, and so is a page that only the new light
fails to show; the task fails then. The pages are live, so one that differs is opened twice, nothing of them is kept,
and one that the last release did not reach either is named. It takes about four minutes and needs the Internet.

## Development

The tests need no GPU and no network: pages are served by a local test server, and clicks and keys are simulated.
They write nothing in your config or Downloads folders, and open no file.

```sh
task test             # go vet ./... and go test ./..., without and with the v8 tag
task lint             # golangci-lint of go.mod, without and with the v8 tag; writes .golangci.yaml when missing
task model:build      # light-model, the helper that runs the model, into dist/ (its own Go module)
task model:test       # its vet and tests
task wpt              # the web-platform-tests of tools/wpt/subset.txt (see "Web platform tests")
task wpt:css          # css's directories named after --, on the ember beside light, against all of css's last run
task wpt:triage       # the failures of the last task wpt grouped by cause, ranked by the tests each unlocks
task wpt:table        # the README's table: light's latest dated result and whole-area runs beside wpt.fyi's
task wpt:test         # the tests of the Python scripts of tools/wpt
```

`.github/workflows/lint.yml` lints every pull request to `main`, and `.github/workflows/windows.yml` builds light with
the `v8` tag on Windows and runs every test there, those of `pkg/script` and `internal/dom` first, on every pull
request to `main`. `.github/workflows/pages.yml` publishes `site/`, the project's page, when it changes and after a
release. Go's own clock moves on Windows with the system's timer tick, 15.6 ms at most: a frame of a recording and its
parts are timed by ember's `clock`, what light records in order by `pkg/instant`, built on it, and a test that measures
a step with `time.Now` holds it longer than a tick. A path in a test is built from `t.TempDir()` with `filepath`, never
written out.

`.github/workflows/look.yml` takes pictures of light on Linux and on Windows, one light and one dark on each, where
nobody of the studio has a screen: `gh workflow run look -f tab=caches -f clicks='#dt-cache-measured'`, then
`gh run download`. It runs by hand only and compares nothing: a person looks at them. The tool behind it is
`tools/look`, which takes the same pictures here: `go run ./tools/look -light dist/light -tab caches -out pictures`. A
runner has no GPU and few fonts, so what depends on either is not as a person there has it.

- With the `v8` tag, every `go` command needs `CGO_CXXFLAGS=-nostdinc++`; the Taskfile sets it. By hand:
  `CGO_CXXFLAGS=-nostdinc++ go test -tags v8 ./...`.
- `go test -tags "v8 gpu" ./cmd/light` also drives the real program, hidden, over WebDriver and compares its
  screenshots; it needs ember's WebGPU library.
- A screenshot without opening a window:
  `EMBER_HIDDEN=1 EMBER_CAPTURE=shot.png EMBER_CAPTURE_FRAME=30 go run ./cmd/light`.
- ember's switches that help with light (its `platform/desktop` lists them all): `EMBER_HIDDEN_FPS=120` paces a
  hidden run's frames, which otherwise never wait; `EMBER_TRACE_WAKES=1` prints what asked for each frame of a
  window, light's own wakes among them, since a window draws only when asked
  ([Under the hood](reference.md#under-the-hood)); `EMBER_CPUPROFILE=f` writes a CPU profile of the frames after
  the 60th, which ember leaves out as its warm-up, while the Performance tab records its frames without one.
  `LIGHT_MODEL_VERBOSE=1` lets llama.cpp write its own log from `light-model`.
- The packages and how a page goes through them are in [Under the hood](reference.md#under-the-hood). Dependencies go one
  way: `cmd` → `internal` → `pkg`.

## Releasing

A tag `v*` pushed to GitHub runs `.github/workflows/release.yml`: each target is built on its own system (light is
cgo, so nothing cross compiles between systems) by `goreleaser build`, whose post hook (`tools/release/bundle.sh`)
packs the binary with `light-model` and the wgpu-native library, checked against
`tools/release/wgpu-native.sha256`, into a `.dmg` holding `light.app` on macOS (its SBOM made there, from the app:
syft reads no DMG), a `.tar.gz` on Linux and a `.zip` on Windows; the next job adds the other archives' SBOMs, the
source archive and the checksums (`tools/release/assemble.sh`), and the last signs them and publishes the GitHub
release (`tools/release/publish.sh`), once every target built. Under the notes GitHub lists what changed since the last
release published.
Run by hand from the Actions tab, the workflow does the same as a snapshot and publishes nothing, unless it runs on
a `v*` tag with `publish` set.

A release is tagged by `.github/workflows/tag.yml`, run by hand from the Actions tab ("tag a release"): once
`main`'s checks are green it takes the next patch version after the last `v*` tag. While `tools/release/notes.md`
is not that version's, it drafts them from the conventional commits since the last tag
(`tools/release/draft-notes.sh`: `feat`, `fix` and `perf` under "What is new", the rest of the notes kept) into a
pull request that merges itself once green; rewrite the draft there, then run the workflow again. With the notes on
`main`, it tags `main` and runs `release.yml` on the tag with `publish`.

So notes ready on `main` are the last step before a release: from then on, one run of the workflow tags and publishes.
Until the release is decided, draft them in an issue.

It needs [GoReleaser](https://goreleaser.com) v2 (the open-source one), and syft for the SBOMs:
`brew install goreleaser syft`.

```sh
task release:snapshot                            # this system's archive in dist/, as the workflow builds it (a .dmg on a Mac)
sh tools/release/draft-notes.sh v0.2.6           # the notes drafted by hand, from the commits since the last tag
```

The Homebrew cask, `brew install --cask lantervale/tap/light`, lives in
[lantervale/homebrew-tap](https://github.com/lantervale/homebrew-tap): a workflow there reads light's latest release
every hour and points the cask at its DMGs and their checksums, so a release needs nothing more.

A release builds from `go.mod` and `go.sum` alone, without the workspace: `tools/release/preflight.sh` stops it
early, saying so, while light needs an ember later than the one pinned.

`.github/workflows/bump-ember.yml` keeps that pin on ember's `main`: every hour, and when run by hand, it pins
ember's `main` once it moved, as it is done by hand (`tools/release/bump-ember.sh`: `go get` that commit, `go mod
tidy`, then the preflight), and opens the pull request `bump/ember`, or updates the one open, which merges itself
once its checks are green. `DRY_RUN=1 sh tools/release/bump-ember.sh` says whether the pin is behind, changing
nothing.
