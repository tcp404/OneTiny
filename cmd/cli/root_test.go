package main

import (
	"bytes"
	"errors"
	"flag"
	"log"
	"strings"
	"testing"

	"github.com/fatih/color"
	"github.com/tcp404/OneTiny/internal/app"
	"github.com/tcp404/OneTiny/internal/config"
	"github.com/tcp404/OneTiny/internal/runtime"
	"github.com/urfave/cli/v2"
	"path/filepath"
)

func TestCLIUsageErrorsExitWithCodeTwo(t *testing.T) {
	store := config.NewStore(filepath.Join(t.TempDir(), "config.yml"))
	cfg, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	rt := runtime.New(runtime.SnapshotFromConfig(app.RuntimeConfig(cfg), runtime.Process{Output: &bytes.Buffer{}}))
	cliApp := CLI(store, rt)
	ctx := cli.NewContext(cliApp, flag.NewFlagSet("root", flag.ContinueOnError), nil)

	err = cliApp.OnUsageError(ctx, errors.New("flag provided but not defined: -nope"), false)
	var exitCoder cli.ExitCoder
	if !errors.As(err, &exitCoder) {
		t.Fatalf("OnUsageError error = %v, want an exit coder", err)
	}
	if code := exitCoder.ExitCode(); code != 2 {
		t.Fatalf("usage error exit code = %d, want 2", code)
	}
}

func TestCLIPortOverrideDoesNotPersist(t *testing.T) {
	store := config.NewStore(filepath.Join(t.TempDir(), "config.yml"))
	cfg, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	rt := runtime.New(runtime.SnapshotFromConfig(app.RuntimeConfig(cfg), runtime.Process{Output: &bytes.Buffer{}}))
	set := flag.NewFlagSet("root", flag.ContinueOnError)
	for _, f := range newGlobalFlag(rt.Snapshot()) {
		if err := f.Apply(set); err != nil {
			t.Fatal(err)
		}
	}
	if err := set.Set("port", "31337"); err != nil {
		t.Fatal(err)
	}
	if err := rootAction(cli.NewContext(cli.NewApp(), set, nil), rt); err != nil {
		t.Fatal(err)
	}
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if saved.Port != cfg.Port || rt.Snapshot().Port != 31337 {
		t.Fatalf("stored %d, active %d", saved.Port, rt.Snapshot().Port)
	}
}

func TestRootActionAppliesScratchFlagsToRuntimeOnly(t *testing.T) {
	set := flag.NewFlagSet("root", flag.ContinueOnError)
	set.Int("port", 8192, "")
	set.Bool("allow", false, "")
	set.Int("max", 0, "")
	set.String("road", "/", "")
	set.Bool("secure", false, "")
	set.Int("scratch-max-items", 0, "")
	set.String("scratch-max-item-size", "", "")
	if err := set.Set("scratch-max-items", "77"); err != nil {
		t.Fatalf("set scratch-max-items: %v", err)
	}
	if err := set.Set("scratch-max-item-size", "7MB"); err != nil {
		t.Fatalf("set scratch-max-item-size: %v", err)
	}
	ctx := cli.NewContext(cli.NewApp(), set, nil)
	rt := runtime.New(runtime.Snapshot{ScratchMaxItems: 500, ScratchMaxItemSize: "10MB", ScratchMaxItemBytes: 10 * 1024 * 1024})

	if err := rootAction(ctx, rt); err != nil {
		t.Fatalf("rootAction returned error: %v", err)
	}
	snapshot := rt.Snapshot()
	if snapshot.ScratchMaxItems != 77 || snapshot.ScratchMaxItemSize != "7MB" || snapshot.ScratchMaxItemBytes != 7*1024*1024 {
		t.Fatalf("scratch runtime = %+v", snapshot)
	}
}

func TestRootActionPreservesConfiguredScratchDefaultsWhenFlagsUnset(t *testing.T) {
	defaults := runtime.Snapshot{
		RootPath:            "/tmp/root",
		Port:                8192,
		ScratchMaxItems:     33,
		ScratchMaxItemSize:  "3MB",
		ScratchMaxItemBytes: 3 * 1024 * 1024,
	}
	set := flag.NewFlagSet("root", flag.ContinueOnError)
	for _, cliFlag := range newGlobalFlag(defaults) {
		if err := cliFlag.Apply(set); err != nil {
			t.Fatalf("apply flag: %v", err)
		}
	}
	ctx := cli.NewContext(cli.NewApp(), set, nil)
	rt := runtime.New(defaults)

	if err := rootAction(ctx, rt); err != nil {
		t.Fatalf("rootAction returned error: %v", err)
	}
	snapshot := rt.Snapshot()
	if snapshot.ScratchMaxItems != 33 || snapshot.ScratchMaxItemSize != "3MB" || snapshot.ScratchMaxItemBytes != 3*1024*1024 {
		t.Fatalf("scratch runtime = %+v", snapshot)
	}
}

func TestPrintInfoAlwaysShowsScratchURLWithFallbackHost(t *testing.T) {
	var buf bytes.Buffer
	oldLogWriter := log.Writer()
	oldColorOutput := color.Output
	oldNoColor := color.NoColor
	log.SetOutput(&buf)
	color.Output = &buf
	color.NoColor = true
	t.Cleanup(func() {
		log.SetOutput(oldLogWriter)
		color.Output = oldColorOutput
		color.NoColor = oldNoColor
	})

	printInfo(runtime.Snapshot{
		Port:               8192,
		IP:                 "",
		RootPath:           "/tmp/root",
		ScratchMaxItems:    500,
		ScratchMaxItemSize: "10MB",
	})

	output := buf.String()
	if !strings.Contains(output, "/scratch/") {
		t.Fatalf("printInfo output missing scratch path: %q", output)
	}
	if !strings.Contains(output, "127.0.0.1:8192") {
		t.Fatalf("printInfo output missing fallback host: %q", output)
	}
}
