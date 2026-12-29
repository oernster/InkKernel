# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the other apps is tested in its own repository,
`reMarkablePro-common`, with its own gate. Run every app's gate after changing
it.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree. The formatting is checked
first and stops it; the rest run at the same time, each told in this order. Any
failure fails the gate:

1. `gofmt -l` over `cmd`, `internal`, `testkit` and `tests`: nothing may be
   listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor and naming every
   function short of it.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain`, `internal/application` | 100% | reachable with no network, no device and no clock |
| `internal/infrastructure` | none | its tests read all that is built in; the disk's own faults are the shared module's |
| `internal/ui` | none | the drawing is proved by the golden images and `tests/fit`, which other packages hold |

## What each suite proves

`internal/domain/tools`: the worked examples of REQUIREMENTS.md and what each tool refuses. `allergens`: what a reading found and what it only
suspects stay apart. `cracked`: the share of two weights, none where one is missing or they are the wrong way round. `crops`: who harvests how much in a year. `foods`: which food is of which nut and how far
the tables spread. `measured`: the sets as their papers print them.

`internal/application`: every page that a tap leads to is there; every sentence has its source; Find finds a nut by each of its names; the
103 nuts are each in one class; every caution stands on its nut; the look-alikes stand behind no page of food; rancid oil and mould
stay on two pages; each country's list for allergy is its own; an application is never shown as a protected name; every recipe
goes through the tool that makes it larger; every count is taken from the data; the nut of the day, each of them once before any
comes again. For My nuts it taps, writes and types as a reader would: a tasting with its words, a cracking with its share, that share beside the tables, a recipe begun or copied with its statement on
allergens, entries side by side, a deletion and a copy out and in.

`internal/infrastructure/packed`: what is built in reads back whole and as many of each as there should be; every
photograph is there in both sizes; every recipe is in the settled list of the two readings and every allergen of it is told; damaged data is
refused, each kind of damage by a planted fault.

`tests/fit` starts at the front page of every day and goes everywhere a tap leads, in both layouts: nothing may be cut or
lie on anything else, the fonts must hold every letter, every button must be large enough for a finger and must lead
somewhere, no two ways on a page may go by one name and Back must be there. The pages of My nuts are walked with nothing written, with one of each, with some weeks made up, with very long names, with one unbroken
word and with handwriting alone; every recipe held here is copied and looked at; each page is drawn twice at one time as well. The gate runs without the race detector; `go test -race -run AtOnce ./tests/fit`
finds what two drawings would share. What the loop does for every such app is
tested in reMarkablePro-common.

`cmd/screenshot` compares the screens in both layouts with their golden images. Plain
shapes stand in for the photographs.

`cmd/packkernel` plants a fault in each part of a small list and looks for the command to name
it; it holds the fonts to every letter of the words built in.

`tests/structural` runs the shared guards over this tree. The guards' own tests
plant a violation for each.

## What the tests never do

They never reach the network, the tablet or the clock. Articles and pictures in them
are made up.

How the colours and the text read on the panel is checked by hand on a real tablet.

## Golden images

A deliberate change to a screen is drawn again with `-update`, then each image
in `cmd/screenshot/testdata` is looked at before it is kept.

```powershell
go test ./cmd/screenshot/ -update
```

## Timing the pages on the tablet

`tests/speed` times each kind of page. It holds no checks, so read the times against the 2 seconds of NFR-SPEED-001. Close every other app first.
The tablet slows its processor to save power, so one page can take nearly three times as
long from one draw to the next: run it several times and read the slowest.

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go test -c -o build/speed.test ./tests/speed; Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

```powershell
scp build/speed.test root@<tablet address>:/home/root/speed.test
```

```powershell
ssh root@<tablet address> "chmod +x /home/root/speed.test; /home/root/speed.test -test.run=NONE -test.bench=. -test.benchtime=2x; rm /home/root/speed.test"
```

## Running part of the suite

```powershell
go test ./internal/application/...
```

```powershell
go test -run TestWhatIsBuiltIn ./internal/infrastructure/packed/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
