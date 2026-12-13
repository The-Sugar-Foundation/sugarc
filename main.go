package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"sugar/core"
)

type cliFlags struct {
	run      bool
	build    bool
	keepC    bool
	emitOnly bool
	filePath string
}

func parseArgs(args []string) (cliFlags, error) {
	var cfg cliFlags
	for _, arg := range args {
		switch arg {
		case "-r":
			cfg.run = true
		case "-b":
			cfg.build = true
		case "-kc":
			cfg.keepC = true
		case "-ec":
			cfg.emitOnly = true
		default:
			if strings.HasPrefix(arg, "-") {
				return cfg, fmt.Errorf("unknown flag %q", arg)
			}
			if cfg.filePath != "" {
				return cfg, fmt.Errorf("unexpected extra argument %q", arg)
			}
			cfg.filePath = arg
		}
	}

	if cfg.filePath == "" {
		return cfg, fmt.Errorf("missing input .su file")
	}
	if !cfg.run && !cfg.build {
		return cfg, fmt.Errorf("at least one of -r or -b is required")
	}
	return cfg, nil
}

func main() {
	cfg, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "usage: sugarc (-r | -b) [-kc] [-ec] <file.su>\nerror: %v\n", err)
		os.Exit(1)
	}

	if _, err := os.Stat(cfg.filePath); err != nil {
		fmt.Fprintf(os.Stderr, "error reading %s: %v\n", cfg.filePath, err)
		os.Exit(1)
	}

	resolver := core.NewImportResolver(filepath.Dir(cfg.filePath))
	prog, err := resolver.ResolveFile(cfg.filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "import/parse error: %v\n", err)
		os.Exit(1)
	}

	c99Code, err := core.CheckAndEmitC99(prog)
	if err != nil {
		fmt.Fprintf(os.Stderr, "compile error: %v\n", err)
		os.Exit(1)
	}

	base := strings.TrimSuffix(cfg.filePath, filepath.Ext(cfg.filePath))
	cPath := base + ".c"
	if err := os.WriteFile(cPath, []byte(c99Code), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "error writing %s: %v\n", cPath, err)
		os.Exit(1)
	}

	if cfg.emitOnly {
		return
	}

	outBin := base
	if runtime.GOOS == "windows" && filepath.Ext(outBin) == "" {
		outBin += ".exe"
	}

	cmd := exec.Command("gcc", "-std=c99", cPath, "-o", outBin)
	if out, err := cmd.CombinedOutput(); err != nil {
		if !cfg.keepC {
			_ = os.Remove(cPath)
		}
		fmt.Fprintf(os.Stderr, "gcc compiler error: %v\n%s\n", err, string(out))
		os.Exit(1)
	}

	if !cfg.keepC {
		if err := os.Remove(cPath); err != nil {
			fmt.Fprintf(os.Stderr, "error removing %s: %v\n", cPath, err)
			os.Exit(1)
		}
	}

	if cfg.run {
		binPath := outBin
		if !strings.Contains(binPath, string(filepath.Separator)) {
			binPath = "." + string(filepath.Separator) + binPath
		}
		runCmd := exec.Command(binPath)
		runCmd.Stdin = os.Stdin
		runCmd.Stdout = os.Stdout
		runCmd.Stderr = os.Stderr
		if err := runCmd.Run(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				os.Exit(exitErr.ExitCode())
			}
			fmt.Fprintf(os.Stderr, "execution error: %v\n", err)
			os.Exit(1)
		}
	}
}
