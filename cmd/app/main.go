package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
	"github.com/telepuz/mysql-test-application/internal/app"
	"github.com/telepuz/mysql-test-application/internal/logger"
	"github.com/telepuz/mysql-test-application/internal/mysql"
)

var (
	versionFlag *bool
	version     = "devel"
	gitRevision = "devel"
	buildDate   = "devel"
)

func init() {
	versionFlag = flag.Bool("version", false, "Print version")
}

func main() {
	flag.Parse()

	if *versionFlag {
		fmt.Printf(
			"Name: %s\nVersion: %s\ngitRevision: %s\nbuildDate: %s\n",
			"MySQL test application",
			version,
			gitRevision,
			buildDate)
		os.Exit(0)
	}
	envFile, _ := godotenv.Read(".env")

	err := logger.ConfigureSlog()
	if err != nil {
		slog.Error(
			fmt.Sprintf("main(): %s", err))
		os.Exit(1)
	}

	rwDB, err := mysql.New(
		"RW",
		envFile["DB_HOST_RW"],
		envFile["DB_PORT_RW"],
		envFile["DB_USER"],
		envFile["DB_PASS"],
		envFile["DB_NAME"],
	)
	if err != nil {
		slog.Error(
			fmt.Sprintf("main(): %s", err))
		os.Exit(1)
	}
	err = rwDB.Init()
	if err != nil {
		slog.Error(
			fmt.Sprintf("main(): %s", err))
		os.Exit(1)
	}

	roDB, err := mysql.New(
		"RO",
		envFile["DB_HOST_RO"],
		envFile["DB_PORT_RO"],
		envFile["DB_USER"],
		envFile["DB_PASS"],
		envFile["DB_NAME"],
	)
	if err != nil {
		slog.Error(
			fmt.Sprintf("main(): %s", err))
		os.Exit(1)
	}

	app := app.AppContext{
		RW: rwDB,
		RO: roDB,
	}

	slog.Info("main(): Starting app...")
	app.Run()
	slog.Info("main(): Exit")
}
