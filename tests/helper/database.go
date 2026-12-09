package helper

import (
	"context"
	"fmt"
	"net/url"
	"os/exec"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"parking/internal/config"
)

const (
	postgresReadyLogOccurrences = 2
	timeoutTerminatePostgres    = 30 * time.Second
)

// StartPostgres starts a PostgreSQL container using the connection settings from cfg.
// Returns a cleanup function that terminates the container.
func StartPostgres(cfg *config.Config) (func() error, error) {
	u, err := url.Parse(cfg.DbURL)
	if err != nil {
		return nil, fmt.Errorf("parse db url: %w", err)
	}

	hostPort := u.Port()
	if hostPort == "" {
		return nil, fmt.Errorf("db url must contain port")
	}

	userPassword, ok := u.User.Password()
	if !ok {
		return nil, fmt.Errorf("db url must contain user password")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	pgContainer, err := postgres.Run(
		ctx,
		"postgres:16-alpine",
		postgres.WithDatabase(u.Path[1:]),
		postgres.WithUsername(u.User.Username()),
		postgres.WithPassword(userPassword),
		testcontainers.WithHostConfigModifier(func(hostConfig *container.HostConfig) {
			hostConfig.PortBindings = network.PortMap{
				network.MustParsePort("5432/tcp"): {
					{
						HostPort: hostPort,
					},
				},
			}
		}),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(postgresReadyLogOccurrences).
				WithStartupTimeout(time.Minute),
		),
	)
	if err != nil {
		return nil, err
	}

	cleanup := func() error {
		terminateCtx, cancelCtx := context.WithTimeout(
			context.Background(),
			timeoutTerminatePostgres,
		)
		defer cancelCtx()

		return pgContainer.Terminate(terminateCtx)
	}

	return cleanup, nil
}

// RunMigrations executes database migrations using the specified configuration file.
func RunMigrations(ctx context.Context, configPath string) error {
	cmd := exec.CommandContext(
		ctx,
		"go",
		"run",
		"./cmd/migrate",
		"-config="+configPath,
	)
	cmd.Dir = ".."

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("migration failed: %w\n%s", err, output)
	}

	return nil
}
