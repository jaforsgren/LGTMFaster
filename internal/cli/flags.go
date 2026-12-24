package cli

import (
	"flag"

	"github.com/jaforsgren/LGTMFaster/internal/usage"
)

var (
	optionLogin    = usage.Option{Name: "login", Value: "github|azure", Help: "sign in with the browser (OAuth device flow), save the account(s) and exit"}
	optionClientID = usage.Option{Name: "clientId", Value: "id", Help: "OAuth application to sign in with (with -login); saved in the settings"}
	optionTenant   = usage.Option{Name: "tenant", Value: "tenant", Help: "Microsoft Entra tenant ID or domain (with -login azure)"}
)

// Flags are the sign-in flags as given on the command line.
type Flags struct {
	Login    string
	ClientID string
	Tenant   string
}

// Options are the sign-in flags as the help lists them.
func Options() []usage.Option {
	return []usage.Option{optionLogin, optionClientID, optionTenant}
}

// Register adds the sign-in flags to fs.
func Register(fs *flag.FlagSet) *Flags {
	f := &Flags{}
	fs.StringVar(&f.Login, optionLogin.Name, "", optionLogin.Help)
	fs.StringVar(&f.ClientID, optionClientID.Name, "", optionClientID.Help)
	fs.StringVar(&f.Tenant, optionTenant.Name, "", optionTenant.Help)
	return f
}

// Request validates the flags; false means no command-line sign-in was asked for.
func (f *Flags) Request() (LoginRequest, bool, error) {
	return NewLoginRequest(f.Login, f.ClientID, f.Tenant)
}
