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
	"github.com/jaforsgren/LGTMFaster/internal/auth"
	"github.com/jaforsgren/LGTMFaster/internal/cli"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/editor"
	"github.com/jaforsgren/LGTMFaster/internal/headless"
	"github.com/jaforsgren/LGTMFaster/internal/listing"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/jaforsgren/LGTMFaster/internal/provider/azuredevops"
	"github.com/jaforsgren/LGTMFaster/internal/provider/factory"
	"github.com/jaforsgren/LGTMFaster/internal/repolink"
	"github.com/jaforsgren/LGTMFaster/internal/storage"
	"github.com/jaforsgren/LGTMFaster/internal/ui"
	"github.com/jaforsgren/LGTMFaster/internal/usage"
)

// currentRepository is where -pr looks for the branch to open a pull request from, and what link
// links when given no folder.
const currentRepository = "."

// linkCommand links a local clone: "lgtmfaster link [folder]".
const linkCommand = "link"

var (
	errListingWithPR    = errors.New("-prs and -pl cannot be combined with -pr")
	errLoginWithOptions = errors.New("-login cannot be combined with -pr, -prs, -pl or " + linkCommand)
	errUnknownCommand   = errors.New("unknown command")
	errLinkWithOptions  = errors.New(linkCommand + " cannot be combined with -pr, -prs or -pl")
	errTooManyLinkPaths = errors.New(linkCommand + " takes at most one folder")
)

func main() {
	appFlags, prFlags, listFlags, loginFlags := registerFlags(flag.CommandLine)
	flag.Usage = func() { usage.Write(flag.CommandLine.Output(), helpPage()) }
	flag.Parse()
	if *appFlags.version {
		fmt.Println(versionLine())
		return
	}
	if err := validateFlags(prFlags, listFlags); err != nil {
		exitWithError("Error: %v\n", err)
	}
	if err := validateCommand(flag.Args(), prFlags, listFlags); err != nil {
		exitWithError("Error: %v\n", err)
	}
	loginRequest, loginRequested, err := loginFlags.Request()
	if err != nil {
		exitWithError("Error: %v\n", err)
	}
	if loginRequested && (prFlags.PR || listFlags.Requested() || flag.NArg() > 0) {
		exitWithError("Error: %v\n", errLoginWithOptions)
	}

	if err := logger.Init(*appFlags.logPath); err != nil {
		exitWithError("Error initializing logger: %v\n", err)
	}
	logger.Log("Application starting %s", versionLine())

	repo, err := storage.NewLocalRepository()
	if err != nil {
		logger.LogError("INIT", "storage", err)
		exitWithError("Error initializing storage: %v\n", err)
	}
	logger.Log("Storage initialized successfully")

	settings, err := repo.GetSettings()
	if err != nil {
		logger.LogError("INIT", "settings", err)
		exitWithError("Error reading settings: %v\n", err)
	}
	clientConfig := auth.ResolveClientConfig(settings)
	configDir := filepath.Dir(repo.ConfigPath())

	if loginRequested {
		runLogin(repo, configDir, clientConfig, loginRequest)
		return
	}
	authManager := auth.NewDefaultManager(configDir, clientConfig)

	if flag.NArg() > 0 {
		linkClone(repo, linkFolder(flag.Args()))
		return
	}

	if listFlags.Requested() {
		printListing(listFlags, repo, factory.New(authManager))
		return
	}

	model := ui.NewModel(repo, authManager)
	if prFlags.PR {
		var done bool
		if model, done = openPullRequest(prFlags, repo, factory.New(authManager), model); done {
			return
		}
	}
	runTUI(model)
}

// appFlags are the options that are neither listing nor pull request options.
type appFlags struct {
	logPath *string
	version *bool
}

func registerFlags(fs *flag.FlagSet) (appFlags, *headless.Flags, *listing.Flags, *cli.Flags) {
	flags := appFlags{
		logPath: fs.String(optionLog.Name, "", optionLog.Help),
		version: fs.Bool(optionVersion.Name, false, optionVersion.Help),
	}
	return flags, headless.Register(fs), listing.Register(fs), cli.Register(fs)
}

// runLogin signs in from the command line as request asks and exits; ctrl+c cancels it.
func runLogin(repo *storage.LocalRepository, configDir string, clientConfig auth.ClientConfig, request cli.LoginRequest) {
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
	err := login.Run(ctx, request)
	if errors.Is(err, context.Canceled) {
		exitWithError("%v\n", errors.New("sign-in cancelled"))
	}
	if err != nil {
		logger.LogError("CLI_LOGIN", string(request.Provider), err)
		exitWithError("Sign-in failed: %v\n", err)
	}
}

func validateFlags(prFlags *headless.Flags, listFlags *listing.Flags) error {
	if err := prFlags.Validate(flag.CommandLine); err != nil {
		return err
	}
	if err := listFlags.Validate(); err != nil {
		return err
	}
	if prFlags.PR && listFlags.Requested() {
		return errListingWithPR
	}
	return nil
}

// validateCommand accepts no arguments, or the link command with at most one folder and no other
// mode.
func validateCommand(args []string, prFlags *headless.Flags, listFlags *listing.Flags) error {
	if len(args) == 0 {
		return nil
	}
	if args[0] != linkCommand {
		return fmt.Errorf("%w: %s", errUnknownCommand, args[0])
	}
	if len(args) > 2 {
		return errTooManyLinkPaths
	}
	if prFlags.PR || listFlags.Requested() {
		return errLinkWithOptions
	}
	return nil
}

func linkFolder(args []string) string {
	if len(args) > 1 {
		return args[1]
	}
	return currentRepository
}

// linkClone links the clone folder is in to the repository its origin points at, so the TUI can
// check out that repository's pull requests there.
func linkClone(repo domain.Repository, folder string) {
	link, err := repolink.LinkClone(repo, folder)
	if err != nil {
		exitWithError("Error: %v\n", err)
	}
	fmt.Printf("Linked %s to %s\n", link.RepoFullName, link.LocalPath)
}

// printListing prints the pull requests or pipelines the flags ask for; ctrl+c cancels the requests.
func printListing(listFlags *listing.Flags, repo domain.Repository, newProvider domain.ProviderFactory) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	accounts, err := repo.ListAccounts()
	if err != nil {
		exitWithError("Error reading accounts: %v\n", err)
	}

	if listFlags.Pipelines {
		err = listing.PrintPipelines(ctx, accounts, newProvider, os.Stdout)
	} else {
		settings, settingsErr := repo.GetSettings()
		if settingsErr != nil {
			exitWithError("Error reading settings: %v\n", settingsErr)
		}
		err = listing.PrintPRs(ctx, accounts, newProvider, settings, os.Stdout)
	}
	if err != nil {
		logger.LogError("LISTING", "accounts", err)
		exitWithError("Error: %v\n", err)
	}
}

// openPullRequest creates the pull request the flags describe, or with -i returns the model that
// opens the form for it; done means there is no TUI to run.
func openPullRequest(prFlags *headless.Flags, repo domain.Repository, newProvider domain.ProviderFactory, model ui.Model) (ui.Model, bool) {
	draft, err := headless.Draft(currentRepository, prFlags, editor.Edit)
	if err != nil {
		exitWithError("Error: %v\n", err)
	}
	accounts, err := repo.ListAccounts()
	if err != nil {
		exitWithError("Error reading accounts: %v\n", err)
	}

	if prFlags.Interactive {
		account, err := headless.SelectedAccount(accounts, draft)
		if err != nil {
			exitWithError("Error: %v\n", err)
		}
		return model.WithNewPullRequest(draft, account.ID), false
	}

	if err := headless.Create(context.Background(), accounts, newProvider, draft, os.Stdout); err != nil {
		logger.LogError("HEADLESS_PR", draft.SourceBranch, err)
		exitWithError("Error: %v\n", err)
	}
	return model, true
}

func runTUI(model ui.Model) {
	p := tea.NewProgram(model, tea.WithAltScreen())

	logger.Log("Starting TUI application")
	if _, err := p.Run(); err != nil {
		logger.LogError("RUN", "application", err)
		exitWithError("Error running program: %v\n", err)
	}

	logger.Log("Application exiting normally")
}

func exitWithError(format string, err error) {
	fmt.Fprintf(os.Stderr, format, err)
	os.Exit(1)
}
