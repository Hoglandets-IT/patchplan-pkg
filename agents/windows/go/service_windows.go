package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
)

// Service mode (MSI-installed, LocalSystem). Idles until registration writes runner.json
// next to the executable, then runs the PowerShell runner like the scheduled task did.
const (
	serviceName     = "PatchplanAgent"
	serviceInterval = 60 * time.Second
	runnerTimeout   = 12 * time.Hour // the scheduled task's ExecutionTimeLimit
	serviceLogLimit = 64 * 1024
)

type agentService struct{ dir string }

func runService() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}
	return svc.Run(serviceName, agentService{dir: filepath.Dir(exe)})
}

func (s agentService) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	// runner.json holds the agent token; Program Files is readable by Users by default.
	if err := lockDown(s.dir); err != nil {
		s.log("could not restrict the agent directory: %v", err)
		return true, 1
	}
	ctx, cancel := context.WithCancel(context.Background())
	var done sync.WaitGroup
	done.Add(1)
	go func() { defer done.Done(); s.loop(ctx) }()
	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for request := range requests {
		switch request.Cmd {
		case svc.Interrogate:
			status <- request.CurrentStatus
		case svc.Stop, svc.Shutdown:
			status <- svc.Status{State: svc.StopPending}
			cancel() // kills a running Runner.ps1; pending.json / pending-go.json recover the job
			done.Wait()
			return false, 0
		}
	}
	cancel()
	done.Wait()
	return false, 0
}

func (s agentService) loop(ctx context.Context) {
	for {
		// ponytail: runs Runner.ps1; replace with the Go agent loop when the port lands
		if _, err := runOnce(ctx, s.dir, policyArgs(localMachinePolicy())); err != nil && ctx.Err() == nil {
			s.log("%v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(serviceInterval):
		}
	}
}

// runOnce starts Runner.ps1 when the agent is registered; ran is false while unregistered.
func runOnce(ctx context.Context, dir string, policy []string) (ran bool, err error) {
	config := filepath.Join(dir, "runner.json")
	if _, err := os.Stat(config); errors.Is(err, os.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(ctx, runnerTimeout)
	defer cancel()
	args := append([]string{"-NoLogo", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden"}, policy...)
	args = append(args, "-File", filepath.Join(dir, "Runner.ps1"), "-Config", config)
	command := exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), `System32\WindowsPowerShell\v1.0\powershell.exe`), args...)
	command.Dir = dir
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	command.WaitDelay = 5 * time.Second
	output, err := command.CombinedOutput()
	if err != nil {
		text := strings.TrimSpace(string(output))
		if len(text) > 2000 {
			text = text[len(text)-2000:]
		}
		return true, fmt.Errorf("Runner.ps1 failed: %w: %s", err, text)
	}
	return true, nil
}

// policyArgs mirrors Get-AgentExecutionPolicyArgument in Install-Runner.ps1: only relax an
// unset or RemoteSigned LocalMachine policy. Group Policy still takes precedence.
func policyArgs(localMachine string, err error) []string {
	if err != nil || localMachine == "" || strings.EqualFold(localMachine, "RemoteSigned") {
		return []string{"-ExecutionPolicy", "RemoteSigned"}
	}
	return nil
}

func localMachinePolicy() (string, error) {
	key, err := open(syscall.HKEY_LOCAL_MACHINE, `SOFTWARE\Microsoft\PowerShell\1\ShellIds\Microsoft.PowerShell`, readOnly|syscall.KEY_WOW64_64KEY)
	if err != nil {
		return "", err
	}
	defer syscall.RegCloseKey(key)
	return value(key, "ExecutionPolicy")
}

// lockDown gives SYSTEM and Administrators full control and drops inherited access,
// the same ACL Install-Runner.ps1 sets on the agent directory.
func lockDown(dir string) error {
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)")
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
}

func (s agentService) log(format string, args ...any) {
	path := filepath.Join(s.dir, "service.log")
	if info, err := os.Stat(path); err == nil && info.Size() >= serviceLogLimit {
		_ = os.Rename(path, path+".1")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return // logging must not stop the service
	}
	defer file.Close()
	fmt.Fprintf(file, "%s %s\n", time.Now().UTC().Format(time.RFC3339), fmt.Sprintf(format, args...))
}
