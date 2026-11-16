package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/johanforsgren/lgtmfaster/internal/auth"
	"github.com/johanforsgren/lgtmfaster/internal/cli"
	"github.com/johanforsgren/lgtmfaster/internal/logger"
	"github.com/johanforsgren/lgtmfaster/internal/provider/azuredevops"
	"github.com/johanforsgren/lgtmfaster/internal/storage"
	"github.com/johanforsgren/lgtmfaster/internal/ui"
)

func main() {
	debugLog := flag.String("debug", "", "Enable debug logging to specified file")
	loginProvider := flag.String("login", "", "Sign in from the command line and exit: github or azure")
	clientID := flag.String("clientId", "", "OAuth client ID to sign in with (with --login); saved in the settings")
	tenant := flag.String("tenant", "", "Microsoft Entra tenant ID or domain to sign in to (with --login azure)")
	flag.Parse()

	loginRequest, loginRequested, err := cli.NewLoginRequest(*loginProvider, *clientID, *tenant)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(2)
	}

	if *debugLog != "" {
		if err := logger.Init(*debugLog); err != nil {
			fmt.Printf("Error initializing logger: %v\n", err)
			os.Exit(1)
		}
		defer logger.Close()
		logger.Log("Application starting with debug logging enabled")
	} else {
		logger.EnsureInit()
		logger.Log("Application starting (in-memory logging only)")
	}

	// Enable global HTTP request/response logging
	// This wraps http.DefaultTransport to log all HTTP traffic
	// http.DefaultTransport = common.NewLoggingTransport(http.DefaultTransport)
	// logger.Log("HTTP request logging enabled globally")

	repo, err := storage.NewLocalRepository()
	if err != nil {
		logger.LogError("INIT", "storage", err)
		fmt.Printf("Error initializing storage: %v\n", err)
		os.Exit(1)
	}
	logger.Log("Storage initialized successfully")

	settings, err := repo.GetSettings()
	if err != nil {
		logger.LogError("INIT", "settings", err)
		fmt.Printf("Error reading settings: %v\n", err)
		os.Exit(1)
	}
	clientConfig := auth.ResolveClientConfig(settings)
	configDir := filepath.Dir(repo.ConfigPath())

	if loginRequested {
		err := runLogin(repo, configDir, clientConfig, loginRequest)
		if errors.Is(err, context.Canceled) {
			fmt.Fprintln(os.Stderr, "Sign-in cancelled")
			os.Exit(1)
		}
		if err != nil {
			logger.LogError("CLI_LOGIN", string(loginRequest.Provider), err)
			fmt.Fprintf(os.Stderr, "Sign-in failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	authManager := auth.NewDefaultManager(configDir, clientConfig)

	model := ui.NewModel(repo, authManager)
	p := tea.NewProgram(model, tea.WithAltScreen())

	logger.Log("Starting TUI application")
	if _, err := p.Run(); err != nil {
		logger.LogError("RUN", "application", err)
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}

	logger.Log("Application exiting normally")
}

func runLogin(repo *storage.LocalRepository, configDir string, clientConfig auth.ClientConfig, request cli.LoginRequest) error {
	if request.ClientID != "" {
		clientConfig = clientConfig.WithClientID(request.Provider, request.ClientID)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	login := cli.Login{
		Authenticator: auth.NewDefaultManager(configDir, clientConfig),
		Repository:    repo,
		Organizations: azuredevops.NewOrganizationLister(),
		In:            os.Stdin,
		Out:           os.Stdout,
	}
	return login.Run(ctx, request)
}
