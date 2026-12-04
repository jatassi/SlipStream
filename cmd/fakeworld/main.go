// Command fakeworld starts and stops Fake worlds from a shell: a thin
// shell over fakes/world, whose supervisor process holds each run.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world"
)

const usageText = `usage: fakeworld <command>
  start --binary <path> --scenario <name> --run-dir <dir> [--timeout 2m]
        [--test-command <command>]
      launch the catalog Scenario against the binary and print the manifest's
      path once the world is ready; --test-command records the command that
      runs the test launching it, which its bundle replays by
  scenarios
      print each catalog Scenario's name and what its world holds
  stop <run-dir> [--timeout 2m]
      stop the run and wait until every process of it has exited
  exec <run-dir> [--proof <feature>/<sub>] -- <command> [<arg>...]
      run the command as a journaled step, its {path} tokens filled from the
      manifest ({{ is a literal brace), and exit with its exit code
  fault set <run-dir> <id> <target>[@<node>] <fault> [--route r] [--param k=v]...
            [--skip n] [--times n] [--after <kind>[,k=v...]]
      set a fault rule, replacing the one with its id; <fault> is one of
      refuse | reset | stall | latency=200ms | throttle=256KiB/s | cut=64KiB |
      tls=untrusted|expired|wrong-name | status=<code>[,retry-after=<dur>]
      [,reset-header=<name>] | hang | delay=15s | malformed | truncate |
      slow-body=<rate> | content-type=<media type>
  fault clear <run-dir> [<id>]
      clear the rule with id, or every rule
  fault list <run-dir>
      print the fault.set record of each rule still set
  fault wait <run-dir> [--rule id] [--node n] [--after seq] [--timeout 2m]
      wait for a fault.fired record after the last step's start
  cue <run-dir> <name> [<args>]
      play a cue a fake declares, its arguments one JSON object
  node stop|kill|start|restart|wipe <run-dir> <node>
      stop the Node with slipstream stop, kill its process, start it again
      on the same config.yaml, restart it with slipstream restart, or empty
      a stopped Node's data dir but its config.yaml, and print its manifest
      entry
  browser <run-dir>
      write the playwright cli config of each shell the manifest's browser
      block names and print their paths
  fs stat <run-dir> <path>
      print the file's path, size, link count and BLAKE3
  fs match <run-dir> <path> --release <name>
      exit 0 when the file's size and BLAKE3 are the release's; a path
      outside the run dir and its scratch dir is refused
  fs rm <run-dir> <path>
  fs mv <run-dir> <from> <to>
  fs cp <run-dir> <from> <to>
      remove, rename or copy a file or folder in the run's media dir, as a
      person changes a library on disk, and print the path removed or made;
      a path is relative to the media dir or absolute inside it, mv and cp
      refuse a <to> that exists, and anything outside the media dir is refused
  site <run-dir> <label> [--node <name>]
      print what an Admin enters to add an Indexer for fixture-site's site
      label: a feed's address and API key, or a catalog site's settings and
      the browser cookie earned on the Node, the first by default
  subtitle <run-dir> <id> [--episode n]
      print the Scenario's catalog subtitle id as its provider's download
      holds it, a season pack's episode n, to upload a subtitle whose cues
      follow a file's speech or other speech
  doctor <run-dir> [--json] [--worktree <dir>] [--timeout 2m]
      run six read-only checks on the live run: it is ours, its build is the
      worktree's, its cluster is its Scenario's, every fake answers, every
      address an Admin entered is a fake's front, and its API key works;
      exit 1 when any fails, and list the fault rules still set
  summary <run-dir>
      write the run's summary.md, text for a PR's Verify section, from its
      files alone, and print its path
  replay <bundle> [--binary <path>] [--run-dir <dir>] [--to N] [--stop]
         [--timeout 2m]
      check the bundle's scenario.yaml and binary against its manifest, then
      for a run fakeworld start launched, start a fresh world from its
      Scenario and run its steps 1 to N again, stopping at the first whose
      exit differs from the one recorded; for a run a Go or browser test
      launched, run the test again against the binary and this fakeworld,
      keeping the test's runs in the replay dir
  fixtures --binary <path>
      encode every catalog Scenario's release payloads and library files
      into this machine's fixture cache with the tools beside the binary,
      so no launch encodes them inside its deadline
  update-builds <dir>
      build the two releases an updates Scenario runs into dir, so a
      machine with no Go toolchain runs those Scenarios with
      TEST_FAKEWORLD_UPDATE_BUILDS naming dir
  setup-loopback [--remove]
      on macOS, alias 127.0.0.2 to 127.0.0.32 now and at every boot (needs root)`

const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 3

	defaultTimeout = 2 * time.Minute
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// verbs are fakeworld's static commands, before the capture readers.
var verbs = map[string]func(args []string) int{
	"start": func(args []string) int {
		f, err := parseStart(args)
		if err != nil {
			return usage(err)
		}
		return failed("start", start(f))
	},
	"stop": func(args []string) int {
		f, err := parseStop(args)
		if err != nil {
			return usage(err)
		}
		return failed("stop", stop(f))
	},
	"exec": func(args []string) int {
		f, err := parseExec(args)
		if err != nil {
			return usage(err)
		}
		return execStep(f)
	},
	"scenarios": scenarios,
	"fault":     faultCommand,
	"cue":       cueCommand,
	"node":      nodeCommand,
	"fs":        fsCommand,
	"sse":       captureCommand(sseReader),
	"doctor":    doctor,
	"summary":   summary,
	"replay":    replay,
	"fixtures": func(args []string) int {
		binary, err := parseFixtures(args)
		if err != nil {
			return usage(err)
		}
		return failed("fixtures", world.EncodeFixtures(context.Background(), binary))
	},
	"update-builds": func(args []string) int {
		out, err := parseUpdateBuilds(args)
		if err != nil {
			return usage(err)
		}
		return failed("update-builds", world.ShipUpdateBuilds(context.Background(), out))
	},
	"setup-loopback": func(args []string) int {
		remove, err := parseSetupLoopback(args)
		if err != nil {
			return usage(err)
		}
		return failed("setup-loopback", setupLoopback(remove))
	},
	"supervise": func(args []string) int {
		f, err := parseSupervise(args)
		if err != nil {
			return usage(err)
		}
		return supervise(f)
	},
	"browser":  browserCommand,
	"site":     siteCommand,
	"subtitle": subtitleCommand,
}

// commands are set in init, since replay dispatches through them.
var commands map[string]func(args []string) int

func init() { commands = withCaptures(verbs) }

func run(args []string) int {
	if len(args) == 0 {
		return usage(errors.New("no command"))
	}
	if args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		fmt.Printf("%s\n%s%s\n", usageText, captureUsage, captureNames())
		return exitOK
	}
	command, ok := commands[args[0]]
	if !ok {
		return usage(fmt.Errorf("unknown command %q", args[0]))
	}
	return command(args[1:])
}

func failed(name string, err error) int {
	if err == nil {
		return exitOK
	}
	_, _ = fmt.Fprintf(os.Stderr, "fakeworld %s: %v\n", name, err)
	return exitFailed
}

func usage(err error) int {
	_, _ = fmt.Fprintf(os.Stderr, "fakeworld: %v\n%s\n%s%s\n", err, usageText, captureUsage, captureNames())
	return exitUsage
}

func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, fmt.Errorf("%s: %w", fs.Name(), err)
		}
		if fs.NArg() == 0 {
			return positional, nil
		}
		positional = append(positional, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

func noArguments(fs *flag.FlagSet, args []string) error {
	positional, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(positional) > 0 {
		return fmt.Errorf("%s: unexpected argument %q", fs.Name(), positional[0])
	}
	return nil
}

func positiveTimeout(fs *flag.FlagSet, d time.Duration) error {
	if d <= 0 {
		return fmt.Errorf("%s: --timeout %s is not positive", fs.Name(), d)
	}
	return nil
}

func required(fs *flag.FlagSet, names ...string) error {
	for _, name := range names {
		if fs.Lookup(name).Value.String() == "" {
			return fmt.Errorf("%s: --%s is required", fs.Name(), name)
		}
	}
	return nil
}

type startFlags struct {
	binary, runDir string
	scenario       scenario.Scenario
	// scenarioFile holds the Scenario when it is not the catalog's, as
	// for a replay.
	scenarioFile string
	timeout      time.Duration
	testCommand  string
}

func parseStart(args []string) (startFlags, error) {
	fs := newFlagSet("start")
	var f startFlags
	var name string
	fs.StringVar(&f.binary, "binary", "", "")
	fs.StringVar(&name, "scenario", "", "")
	fs.StringVar(&f.runDir, "run-dir", "", "")
	fs.DurationVar(&f.timeout, "timeout", defaultTimeout, "")
	fs.StringVar(&f.testCommand, "test-command", "", "")
	if err := noArguments(fs, args); err != nil {
		return startFlags{}, err
	}
	if err := required(fs, "binary", "scenario", "run-dir"); err != nil {
		return startFlags{}, err
	}
	s, err := scenario.Load(name)
	if err != nil {
		return startFlags{}, fmt.Errorf("start: %w", err)
	}
	f.scenario = s
	return f, positiveTimeout(fs, f.timeout)
}

type stopFlags struct {
	runDir  string
	timeout time.Duration
}

func parseStop(args []string) (stopFlags, error) {
	fs := newFlagSet("stop")
	var f stopFlags
	fs.DurationVar(&f.timeout, "timeout", defaultTimeout, "")
	positional, err := parse(fs, args)
	if err != nil {
		return stopFlags{}, err
	}
	if len(positional) != 1 {
		return stopFlags{}, errors.New("stop: takes one run dir")
	}
	f.runDir = positional[0]
	return f, positiveTimeout(fs, f.timeout)
}

func parseFixtures(args []string) (string, error) {
	fs := newFlagSet("fixtures")
	binary := fs.String("binary", "", "")
	if err := noArguments(fs, args); err != nil {
		return "", err
	}
	return *binary, required(fs, "binary")
}

func parseUpdateBuilds(args []string) (string, error) {
	fs := newFlagSet("update-builds")
	positional, err := parse(fs, args)
	if err != nil {
		return "", err
	}
	if len(positional) != 1 {
		return "", errors.New("update-builds: takes one dir")
	}
	return positional[0], nil
}

func parseSetupLoopback(args []string) (bool, error) {
	fs := newFlagSet("setup-loopback")
	remove := fs.Bool("remove", false, "")
	return *remove, noArguments(fs, args)
}

type superviseFlags struct {
	binary, scenario, scenarioFile, runDir string
	testCommand                            string
}

func parseSupervise(args []string) (superviseFlags, error) {
	fs := newFlagSet("supervise")
	var f superviseFlags
	fs.StringVar(&f.binary, "binary", "", "")
	fs.StringVar(&f.scenario, "scenario", "", "")
	fs.StringVar(&f.scenarioFile, "scenario-file", "", "")
	fs.StringVar(&f.runDir, "run-dir", "", "")
	fs.StringVar(&f.testCommand, "test-command", "", "")
	if err := noArguments(fs, args); err != nil {
		return superviseFlags{}, err
	}
	return f, required(fs, "binary", "scenario", "run-dir")
}

func interrupted() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}
