# pkg

Small, reusable Go packages shared across projects.

| Package | Import path | Purpose |
|---|---|---|
| `assert` | `github.com/i-zaitsev/pkg/assert` | Test assertions, plain or fluent |
| `cmd` | `github.com/i-zaitsev/pkg/cmd` | Subcommand registry, dispatch, and flag helpers |
| `dotenv` | `github.com/i-zaitsev/pkg/dotenv` | `.env` file reader with process environment overrides |
| `undoc` | `github.com/i-zaitsev/pkg/undoc` | Finder of Go functions without a doc comment, and the `undoc` command |

```sh
go get github.com/i-zaitsev/pkg@latest
```

## assert

```go
func TestSum(t *testing.T) {
	got, err := Sum(1, 2)

	assert.NotErr(t, err)
	assert.Eq(t, got, 3)
	assert.Val(t, got).NotZero().Eq(3)
}

func TestOpen(t *testing.T) {
	_, err := Open("missing.txt")

	var pe *fs.PathError
	assert.ErrVal(t, err).Is(fs.ErrNotExist).As(&pe).Fatal()
	assert.Eq(t, pe.Path, "missing.txt")
}
```

### Features
* Every assertion reports through `t.Errorf`
* The test continues after a failure
* In an `ErrVal` chain, `Fatal()` stops the test if any earlier check in the chain failed

## cmd

```go
type Env struct{ out io.Writer }

type greet struct{ name string }

func (g *greet) Name() string { return "greet" }
func (g *greet) Desc() string { return "Print a greeting" }
func (g *greet) Args() string { return "<name>" }

func (g *greet) Parse(args []string) error {
	fs := cmd.NewFlagSet(g)
	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		return err
	}
	if err != nil {
		return cmd.ScopedError(g, err)
	}
	g.name, err = cmd.RequiredArg(g, fs, "name")
	return err
}

func (g *greet) Run(e *Env) error {
	_, err := fmt.Fprintf(e.out, "hello, %s\n", g.name)
	return err
}

func main() {
	reg := map[string]cmd.Command[*Env]{}
	if err := cmd.Register(reg, &greet{}); err != nil {
		log.Fatal(err)
	}

	var c cmd.Command[*Env]
	if len(os.Args) > 1 {
		c = reg[os.Args[1]]
	}
	if c == nil {
		fmt.Print("Commands:\n", cmd.Usage(slices.Collect(maps.Values(reg))...))
		return
	}
	if err := c.Parse(os.Args[2:]); err != nil {
		log.Fatal(err)
	}
	if err := c.Run(&Env{out: os.Stdout}); err != nil {
		log.Fatal(err)
	}
}
```

### Features
* A command describes itself, parses its own arguments, and runs in the tool's env
* The tool owns the registry, dispatch, global flags, and help text


| Function | Purpose |
|---|---|
| `Register(reg, cmds...)` | Adds commands to the caller's registry. Fails on empty or duplicate names and leaves `reg` unchanged |
| `Usage(cmds...)` | Aligned `name  args  desc` lines, sorted by name |
| `NewFlagSet(c)` | Flag set named after the command that prints nothing and `-h` returns `flag.ErrHelp` |
| `RequiredArg(c, fs, name)` | First positional argument or an `ArgMissing` error |
| `ScopedError(c, err)` | Prefixes `err` with the command name and wraps it, so `errors.Is` and `errors.As` still match |
| `ArgMissing(arg)`, `ArgInvalid(arg)`, `ArgMutuallyExclusive(args...)` | Argument errors: the caller matches the kind with `errors.As`, e.g. `*cmd.ErrArgMissing` |

## dotenv

```go
vars, err := dotenv.New()
if err != nil {
	log.Fatal(err)
}
dsn := vars["DATABASE_URL"]
```

### Features
* `New` reads `.env` (see `DefaultFileName`) and lets non-empty process environment variables override the keys found in the file
* A missing file is not an error 
* Quotes and inline comments are not interpreted
* `NewWithEnviron(false)` skips the override, and `Populate(vars, fileName)` fills an existing map from any file

## undoc

```sh
go install github.com/i-zaitsev/pkg/undoc/cmd/undoc@latest
undoc -exported
```

```
1. cmd/errors.go:16 ArgInvalid
2. cmd/errors.go:22 *ErrArgInvalid.Error
```

```go
funcs, err := undoc.Find(os.DirFS("."), undoc.Options{Exported: true})
```

### Features
* Lists functions and methods without a doc comment, one numbered `path:line name` per line
* A comment with only directives, such as `//go:noinline`, counts as missing
* Skips generated files, `_test.go` files unless `-tests`, and `vendor`, `testdata`, and hidden directories
* `-exported` keeps exported names on exported types only

## License

[MPL-2.0](LICENSE)
