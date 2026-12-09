package tests

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"parking/internal/config"
	"parking/tests/helper"
)

const (
	testConfigPath = "../config/test.yaml"
	appConfigPath  = "config/test.yaml"
)

func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	cfg := config.MustLoadByPath(testConfigPath)

	cleanupDB, err := helper.StartPostgres(cfg)
	if err != nil {
		fmt.Println("start postgres:", err)

		return 1
	}
	defer cleanupDB()

	migrateCtx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	err = helper.RunMigrations(migrateCtx, appConfigPath)
	if err != nil {
		fmt.Println("run migrations:", err)

		return 1
	}

	app, err := helper.StartApp(appConfigPath, cfg.HTTP.Port)
	if err != nil {
		fmt.Println("start app:", err)

		return 1
	}
	defer func() {
		if err = app.Stop(); err != nil {
			fmt.Println("stop app:", err)
		}
	}()

	if err = helper.WaitForApp(app.URL); err != nil {
		fmt.Println("wait for app:", err)

		return 1
	}

	return m.Run()
}
