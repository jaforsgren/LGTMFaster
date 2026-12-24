package storage

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/jaforsgren/LGTMFaster/internal/session"
)

// legacySessionState is what config.json kept before the session moved to session.json: the
// session itself (saved under its Go field names) and the top bar setting.
type legacySessionState struct {
	Session      *legacySession
	TopBarHidden bool
}

type legacySession struct {
	View                 string
	PRKey                string
	PipelineKey          string
	RunKey               string
	PRListPaneOpen       bool
	PipelineListPaneOpen bool
	PipelineRunsPaneOpen bool
}

type legacySessionFields struct {
	Session  *legacySession `json:"session"`
	Settings struct {
		TopBarHidden *bool `json:"top_bar_hidden"`
	} `json:"settings"`
}

// readLegacySession finds the session state a config file still keeps, nil when it keeps none.
// It expects the settings keys already migrated to snake_case.
func readLegacySession(data []byte) (*legacySessionState, error) {
	var fields legacySessionFields
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, fmt.Errorf("parse legacy session: %w", err)
	}
	if fields.Session == nil && fields.Settings.TopBarHidden == nil {
		return nil, nil
	}
	state := &legacySessionState{Session: fields.Session}
	if fields.Settings.TopBarHidden != nil {
		state.TopBarHidden = *fields.Settings.TopBarHidden
	}
	return state, nil
}

func (r *LocalRepository) sessionPath() string {
	return filepath.Join(filepath.Dir(r.configPath), session.FileName)
}

// migrateLegacySession writes the state config.json kept to session.json, before the caller saves
// config.json without it. A session.json that already exists keeps its own view and selections.
func (r *LocalRepository) migrateLegacySession(legacy legacySessionState) error {
	current, err := session.Load[domain.Session](r.sessionPath())
	if err != nil {
		return err
	}
	if current.View == "" && legacy.Session != nil {
		current = legacy.Session.toSession()
	}
	current.TopBarHidden = current.TopBarHidden || legacy.TopBarHidden
	if err := session.Save(r.sessionPath(), current); err != nil {
		return err
	}
	logger.Log("Moved the session and top bar state from %s to %s", r.configPath, r.sessionPath())
	return nil
}

func (s legacySession) toSession() domain.Session {
	migrated := domain.Session{
		PRListPaneOpen:       s.PRListPaneOpen,
		PipelineListPaneOpen: s.PipelineListPaneOpen,
		PipelineRunsPaneOpen: s.PipelineRunsPaneOpen,
	}
	migrated.SetView(domain.SessionView(s.View))
	if s.PRKey != "" {
		migrated.SetPRKey(s.PRKey)
	}
	if s.PipelineKey != "" {
		migrated.SetPipelineKey(s.PipelineKey)
	}
	if s.RunKey != "" {
		migrated.SetRunKey(s.RunKey)
	}
	return migrated
}

// GetSession reads session.json; without one there is no session yet.
func (r *LocalRepository) GetSession() (domain.Session, error) {
	return session.Load[domain.Session](r.sessionPath())
}

// SaveSession writes session.json owner-only.
func (r *LocalRepository) SaveSession(saved domain.Session) error {
	if err := session.Save(r.sessionPath(), saved); err != nil {
		logger.LogError("SAVE_SESSION", r.sessionPath(), err)
		return err
	}
	logger.Log("Saved session: view=%s", saved.View)
	return nil
}
