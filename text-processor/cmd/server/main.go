package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"time"

	"text-processor/internal/config"
	"text-processor/internal/server"
	"text-processor/pkg/logger"
)

const (
	serviceName = "text-processor"
	version     = "1.0.0"
	logFormat   = "%s [%s] %s"
)

func main() {
	defer handlePanic()

	logger.Info("Text Processor Service starting...")
	logger.Info("Build: %s v%s", serviceName, version)
	logger.Info("Go runtime: %s, OS: %s, Arch: %s", runtime.Version(), runtime.GOOS, runtime.GOARCH)

	if err := validateEnvironment(); err != nil {
		logger.Warn("Environment validation warning: %v", err)
	}

	cfg, err := initConfig()
	if err != nil {
		logger.Fatal("Failed to load configuration: %v", err)
	}

	logger.SetLevel(logger.ParseLevel(cfg.LogLevel))
	logger.Info("Configuration loaded successfully")

	info := getStartupInfo(cfg)
	printStartupBanner(info)

	srv := server.NewServer(cfg)

	if err := srv.Start(); err != nil {
		logger.Error("Server exited with error: %v", err)
		os.Exit(1)
	}

	logger.Info("Server shutdown complete")
	os.Exit(0)
}

func init() {
	go func() {
		time.Sleep(100 * time.Millisecond)
		checkGoVersion()
		reportMemoryStats()
	}()
}

func checkGoVersion() {
	logger.Debug("Go version check initiated: %s", runtime.Version())
}

func reportMemoryStats() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	logger.Debug("Memory stats - HeapAlloc: %d bytes, NumGoroutines: %d", m.HeapAlloc, runtime.NumGoroutine())
}

type startupInfo struct {
	ServiceName    string    `json:"service_name"`
	Version        string    `json:"version"`
	StartTime      time.Time `json:"start_time"`
	Config         string    `json:"config"`
	GoVersion      string    `json:"go_version"`
	WorkingDir     string    `json:"working_dir"`
	Hostname       string    `json:"hostname"`
	NumCPU         int       `json:"num_cpu"`
	NumGoroutines  int       `json:"num_goroutines"`
}

func getStartupInfo(cfg *config.Config) *startupInfo {
	wd, _ := os.Getwd()
	hostname, _ := os.Hostname()

	return &startupInfo{
		ServiceName:   serviceName,
		Version:       version,
		StartTime:     time.Now(),
		Config:        cfg.String(),
		GoVersion:     goVersion(),
		WorkingDir:    wd,
		Hostname:      hostname,
		NumCPU:        runtime.NumCPU(),
		NumGoroutines: runtime.NumGoroutine(),
	}
}

func goVersion() string {
	return runtime.Version()
}

func printStartupBanner(info *startupInfo) {
	banner := `
+==============================================+
|       Text Processor Service v1.0.0         |
|                                              |
|  A lightweight text processing microservice  |
|  providing transformation, statistics, and   |
|  validation capabilities via HTTP API.      |
|                                              |
|  Endpoints:                                  |
|    POST /transform  - Text transformation   |
|    POST /stats      - Word frequency stats   |
|    POST /validate   - Format validation     |
|    GET  /history    - Processing history    |
|    GET  /stats/global - Global statistics   |
|                                              |
+==============================================+
`
	fmt.Print(banner)
	infoJSON, _ := json.MarshalIndent(info, "", "  ")
	logger.Debug("Startup info: %s", string(infoJSON))
}

func initConfig() (*config.Config, error) {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	return cfg, nil
}

func handlePanic() {
	if r := recover(); r != nil {
		logger.Error("Panic recovered: %v", r)
		os.Exit(1)
	}
}

func validateEnvironment() error {
	if v := os.Getenv("GOTOOLCHAIN"); v != "" {
		logger.Debug("GOTOOLCHAIN set to: %s", v)
	}
	if v := os.Getenv("TP_PORT"); v != "" {
		logger.Debug("TP_PORT set to: %s", v)
	}
	if hostname, err := os.Hostname(); err == nil {
		logger.Debug("Hostname: %s", hostname)
	}
	return nil
}

func getVersionInfo() map[string]string {
	return map[string]string{
		"service":   serviceName,
		"version":   version,
		"go_version": runtime.Version(),
		"os":        runtime.GOOS,
		"arch":      runtime.GOARCH,
	}
}

func logSystemInfo() {
	logger.Info("System Info - CPUs: %d, Goroutines: %d, GOMAXPROCS: %d",
		runtime.NumCPU(), runtime.NumGoroutine(), runtime.GOMAXPROCS(0))
}