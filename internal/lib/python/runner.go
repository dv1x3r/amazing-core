package python

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

type Runner struct {
	logger  *slog.Logger
	venvDir string
	mu      sync.Mutex
}

type Package struct {
	Spec        string
	ImportCheck string
}

func NewRunner(logger *slog.Logger, venvDir string) *Runner {
	return &Runner{
		logger:  logger,
		venvDir: venvDir,
	}
}

func (r *Runner) Ensure(ctx context.Context, packages ...Package) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := r.ensureVenv(ctx); err != nil {
		return err
	}
	return r.ensurePackages(ctx, packages)
}

func (r *Runner) ensureVenv(ctx context.Context) error {
	if _, err := os.Stat(r.pythonPath()); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	r.logger.Info("creating python venv", "path", r.venvDir)
	return run(ctx, nil, false, pythonLauncher(), "-m", "venv", r.venvDir)
}

func (r *Runner) ensurePackages(ctx context.Context, packages []Package) error {
	var missing []string
	for _, pkg := range packages {
		if err := run(ctx, nil, false, r.pythonPath(), "-c", pkg.ImportCheck); err != nil {
			missing = append(missing, pkg.Spec)
		}
	}
	if len(missing) == 0 {
		return nil
	}

	r.logger.Info("installing python packages", "packages", strings.Join(missing, ", "))
	args := append([]string{"-m", "pip", "install"}, missing...)
	if err := run(ctx, nil, false, r.pythonPath(), args...); err != nil {
		return err
	}

	for _, pkg := range packages {
		if err := run(ctx, nil, false, r.pythonPath(), "-c", pkg.ImportCheck); err != nil {
			return fmt.Errorf("verify python package %q: %w", pkg.Spec, err)
		}
	}
	return nil
}

// RunScript runs the script in the venv, streamOutput copies its output to the console.
func (r *Runner) RunScript(ctx context.Context, script []byte, streamOutput bool, args ...string) error {
	args = append([]string{"-"}, args...)
	return run(ctx, bytes.NewReader(script), streamOutput, r.pythonPath(), args...)
}

func (r *Runner) pythonPath() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(r.venvDir, "Scripts", "python.exe")
	}
	return filepath.Join(r.venvDir, "bin", "python")
}

func pythonLauncher() string {
	if runtime.GOOS == "windows" {
		return "python"
	}
	return "python3"
}

func run(ctx context.Context, stdin io.Reader, streamOutput bool, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	var stderr bytes.Buffer
	cmd.Stdin = stdin
	cmd.Stderr = &stderr
	if streamOutput {
		cmd.Stdout = os.Stdout
		cmd.Stderr = io.MultiWriter(&stderr, os.Stderr)
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return nil
}
