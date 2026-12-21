//go:build mage

package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/cockroachdb/errors"
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

var Default = Build

const (
	appDevPort   = "8000"
	coveragePath = "docs/coverage.txt"
	pkg          = "./cmd/scratch"
	service      = "scratch.service"
	testsPath    = "docs/tests.txt"
)

var devPorts = []devPort{
	{Name: "app", Path: filepath.Join("tmp", "app", "app"), Port: appDevPort},
	{Name: "scratch", Path: filepath.Join("tmp", "scratch"), Port: "8888"},
}

func bin() string { return filepath.Join(os.Getenv("HOME"), "go", "bin", "scratch") }

func port() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "8888"
}

func unitDir() string {
	return filepath.Join(os.Getenv("HOME"), ".config", "systemd", "user")
}

func unitPath() string { return filepath.Join(unitDir(), service) }

func Build() error {
	mg.Deps(Generate)
	return sh.RunV("go", "build", "-o", bin(), pkg)
}

func Dev() error {
	if err := cleanDevPorts(); err != nil {
		return err
	}
	return runDevCommands([]devCommand{
		{Args: []string{"go", "tool", "air", "-c", "cmd/app/.air.toml"}, Name: "app"},
		{Args: []string{"go", "tool", "air", "-c", "cmd/scratch/.air.toml"}, Name: "scratch"},
	})
}

type devCommand struct {
	Args []string
	Name string
}

type devPort struct {
	Name string
	Path string
	Port string
}

type devProcess struct {
	Cmd  *exec.Cmd
	Name string
}

type devResult struct {
	Err  error
	Name string
}

func cleanDevPorts() error {
	root, err := os.Getwd()
	if err != nil {
		return errors.Wrap(err, "get working directory")
	}
	for _, devPort := range devPorts {
		if err := cleanDevPort(root, devPort); err != nil {
			return err
		}
	}
	return nil
}

func cleanDevPort(root string, devPort devPort) error {
	pids, err := listenPIDs(devPort.Port)
	if err != nil {
		return err
	}
	expected := filepath.Join(root, devPort.Path)
	for _, pid := range pids {
		ppid, command, err := processInfo(pid)
		if err != nil {
			return err
		}
		if ppid != 1 || !strings.Contains(command, expected) {
			return errors.Errorf("port %s is in use by pid %d (%s); not killing because it is not an orphaned %s", devPort.Port, pid, command, expected)
		}
		fmt.Printf("killing orphaned %s dev server pid %d on port %s\n", devPort.Name, pid, devPort.Port)
		if err := killProcess(pid); err != nil {
			return err
		}
	}
	return nil
}

func killProcess(pid int) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return errors.Wrapf(err, "find process %d", pid)
	}
	if err := proc.Signal(syscall.SIGTERM); err != nil {
		return errors.Wrapf(err, "terminate process %d", pid)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if !processExists(pid) {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err := proc.Signal(syscall.SIGKILL); err != nil {
		return errors.Wrapf(err, "kill process %d", pid)
	}
	return nil
}

func runDevCommands(commands []devCommand) error {
	done := make(chan devResult, len(commands))
	processes := make([]devProcess, 0, len(commands))
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	for _, command := range commands {
		process, err := startDevProcess(command, done)
		if err != nil {
			return errors.WithSecondaryError(err, stopDevProcesses(processes))
		}
		processes = append(processes, process)
	}

	var err error
	remaining := len(processes)
	stopping := false
	for remaining > 0 {
		select {
		case result := <-done:
			remaining--
			if result.Err != nil && !stopping {
				err = errors.CombineErrors(err, errors.Wrapf(result.Err, "%s dev server", result.Name))
			}
			if !stopping {
				stopping = true
				err = errors.CombineErrors(err, stopDevProcesses(processes))
			}
		case sig := <-signals:
			if !stopping {
				fmt.Printf("stopping dev servers after %s\n", sig)
				stopping = true
				err = errors.CombineErrors(err, stopDevProcesses(processes))
			}
		}
	}
	return errors.CombineErrors(err, cleanDevPorts())
}

func signalProcessGroup(process devProcess, sig syscall.Signal) error {
	if process.Cmd.Process == nil {
		return nil
	}
	pgid, err := syscall.Getpgid(process.Cmd.Process.Pid)
	if err != nil {
		if err == syscall.ESRCH {
			return nil
		}
		return errors.Wrapf(err, "inspect %s dev server process group", process.Name)
	}
	if err := syscall.Kill(-pgid, sig); err != nil {
		if err == syscall.ESRCH {
			return nil
		}
		return errors.Wrapf(err, "signal %s dev server process group", process.Name)
	}
	return nil
}

func startDevProcess(command devCommand, done chan<- devResult) (devProcess, error) {
	cmd := exec.Command(command.Args[0], command.Args[1:]...)
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return devProcess{}, errors.Wrapf(err, "start %s dev server", command.Name)
	}
	process := devProcess{Cmd: cmd, Name: command.Name}
	go func() {
		done <- devResult{Err: cmd.Wait(), Name: command.Name}
	}()
	return process, nil
}

func stopDevProcesses(processes []devProcess) error {
	var err error
	for _, process := range processes {
		if signalErr := signalProcessGroup(process, syscall.SIGTERM); signalErr != nil {
			err = errors.CombineErrors(err, signalErr)
			continue
		}
		go func(process devProcess) {
			time.Sleep(2 * time.Second)
			if processExists(process.Cmd.Process.Pid) {
				_ = signalProcessGroup(process, syscall.SIGKILL)
			}
		}(process)
	}
	return err
}

func listenPIDs(port string) ([]int, error) {
	cmd := exec.Command("lsof", "-tiTCP:"+port, "-sTCP:LISTEN")
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && len(bytes.TrimSpace(exit.Stderr)) == 0 && len(bytes.TrimSpace(out)) == 0 {
			return nil, nil
		}
		return nil, errors.Wrapf(err, "list listeners on port %s", port)
	}
	lines := strings.Fields(string(out))
	pids := make([]int, 0, len(lines))
	for _, line := range lines {
		pid, err := strconv.Atoi(line)
		if err != nil {
			return nil, errors.Wrapf(err, "parse pid %q", line)
		}
		pids = append(pids, pid)
	}
	return pids, nil
}

func processExists(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

func processInfo(pid int) (int, string, error) {
	out, err := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "ppid=", "-o", "command=").Output()
	if err != nil {
		return 0, "", errors.Wrapf(err, "inspect process %d", pid)
	}
	line := strings.TrimSpace(string(out))
	parts := strings.Fields(line)
	if len(parts) < 2 {
		return 0, "", errors.Errorf("unexpected process info for pid %d: %q", pid, line)
	}
	ppid, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", errors.Wrapf(err, "parse parent pid for %d", pid)
	}
	return ppid, strings.TrimSpace(strings.TrimPrefix(line, parts[0])), nil
}

func Generate() error {
	if err := sh.RunV("go", "generate", "./pkg/db/...", "./pkg/ui/...", "./ui/utils", "./uikit/..."); err != nil {
		return err
	}
	return sh.RunV("go", "generate", "./pkg/api/...")
}

func Check() error {
	mg.Deps(Generate)
	if err := sh.RunV("go", "vet", "./..."); err != nil {
		return err
	}
	pkgs, err := ownPackages()
	if err != nil {
		return err
	}
	if err := sh.RunV("go", append([]string{"run", "./cmd/checks"}, pkgs...)...); err != nil {
		return err
	}
	if err := Tests(); err != nil {
		return err
	}
	untracked, err := sh.Output("git", "ls-files", "--others", "--exclude-standard", "--", testsPath)
	if err != nil {
		return err
	}
	if untracked != "" || exec.Command("git", "diff", "--quiet", "--", testsPath).Run() != nil {
		return errors.Errorf("%s is out of date; run mage tests and commit it", testsPath)
	}
	return nil
}

func Cover() error {
	mg.Deps(Generate)
	var out bytes.Buffer
	if _, err := sh.Exec(nil, io.MultiWriter(&out, os.Stdout), os.Stderr, "go", "test", "-count=1", "-cover", "./..."); err != nil {
		return err
	}
	var b strings.Builder
	for _, line := range strings.Split(out.String(), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.Contains(line, "coverage:") {
			continue
		}
		path := fields[0]
		if path == "ok" {
			path = fields[1]
		}
		path = strings.TrimPrefix(path, "github.com/housecat-inc/scratch/")
		fmt.Fprintf(&b, "%-48s %s\n", path, fields[slices.Index(fields, "coverage:")+1])
	}
	return errors.Wrap(os.WriteFile(coveragePath, []byte(b.String()), 0o644), "write coverage")
}

func Tests() error {
	out, err := sh.Output("go", "run", "./cmd/checks", "spec", ".")
	if err != nil {
		return err
	}
	return errors.Wrap(os.WriteFile(testsPath, []byte(out+"\n"), 0o644), "write tests")
}

func Install() error {
	mg.Deps(Build)
	return nil
}

func Service() error {
	if err := os.MkdirAll(unitDir(), 0o755); err != nil {
		return err
	}
	unit := fmt.Sprintf(`[Unit]
Description=scratch web UI
After=default.target

[Service]
ExecStart=%s --port %s
Restart=on-failure
RestartSec=2s

[Install]
WantedBy=default.target
`, bin(), port())
	if err := os.WriteFile(unitPath(), []byte(unit), 0o644); err != nil {
		return err
	}
	if err := sh.RunV("systemctl", "--user", "daemon-reload"); err != nil {
		return err
	}
	return sh.RunV("systemctl", "--user", "enable", service)
}

func Deploy() error {
	mg.SerialDeps(Build, Service, Restart, Status)
	return nil
}

func Restart() error {
	return sh.RunV("systemctl", "--user", "restart", service)
}

func Status() error {
	return sh.RunV("systemctl", "--user", "--no-pager", "status", service)
}

func Logs() error {
	return sh.RunV("journalctl", "--user", "-u", service, "-f")
}

func Uninstall() error {
	sh.RunV("systemctl", "--user", "disable", "--now", service)
	if err := os.Remove(unitPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return sh.RunV("systemctl", "--user", "daemon-reload")
}

// ownPackages is every package but ui/'s snapshot of housecat's shared UI,
// which follows housecat's conventions rather than this repo's; ui/app and
// ui/landing are this repo's own.
func ownPackages() ([]string, error) {
	out, err := sh.Output("go", "list", "./...")
	if err != nil {
		return nil, err
	}
	module, err := sh.Output("go", "list", "-m")
	if err != nil {
		return nil, err
	}
	pkgs := []string{}
	for _, pkg := range strings.Fields(out) {
		rel := strings.TrimPrefix(pkg, module)
		if strings.HasPrefix(rel, "/ui/") && !strings.HasPrefix(rel, "/ui/app") && !strings.HasPrefix(rel, "/ui/landing") {
			continue
		}
		pkgs = append(pkgs, pkg)
	}
	return pkgs, nil
}
