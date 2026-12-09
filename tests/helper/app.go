package helper

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"syscall"
	"time"
)

const (
	timeoutShutdownApp = 10 * time.Second
	timeoutStartupApp  = 30 * time.Second
	timeoutCheckApp    = 300 * time.Millisecond
)

// Application manages the lifecycle of a running application process.
type Application struct {
	cmd  *exec.Cmd
	done chan error
	URL  string
}

// StartApp starts the application with the specified configuration file and HTTP port.
func StartApp(configPath string, port int) (*Application, error) {
	cmd := exec.Command(
		"go",
		"run",
		"./cmd/parking",
		"-config="+configPath,
	)
	cmd.Dir = ".."

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	app := &Application{
		cmd:  cmd,
		done: make(chan error, 1),
		URL:  fmt.Sprintf("http://localhost:%d", port),
	}

	go func() {
		app.done <- cmd.Wait()
	}()

	return app, nil
}

// Stop sends SIGTERM to the application process and waits for it to exit.
// Returns an error if the process cannot be stopped or the shutdown times out.
func (app *Application) Stop() error {
	if err := app.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		return err
	}

	select {
	case err := <-app.done:
		return err

	case <-time.After(timeoutShutdownApp):
		_ = app.cmd.Process.Kill()

		return errors.New("application shutdown timeout")
	}
}

// WaitForApp waits until the application responds with HTTP 200 on the /health endpoint.
// Returns an error if the application does not become ready within 30 seconds.
func WaitForApp(url string) error {
	client := &http.Client{
		Timeout: time.Second,
	}

	deadline := time.Now().Add(timeoutStartupApp)

	for time.Now().Before(deadline) {
		resp, err := client.Get(url + "/health")
		if err == nil {
			resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}

		time.Sleep(timeoutCheckApp)
	}

	return errors.New("application startup timeout")
}
