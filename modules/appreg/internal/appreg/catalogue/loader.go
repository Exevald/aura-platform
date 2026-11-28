package catalogue

import (
	"appreg/internal/appreg/app"
	"errors"
	"os"
	"regexp"
	"strings"
	"uuid"

	"go.yaml.in/yaml/v3"
)

type file struct {
	Apps []struct {
		ID                string   `yaml:"id"`
		Code              string   `yaml:"code"`
		Name              string   `yaml:"name"`
		FrontendRoute     string   `yaml:"frontendRoute"`
		BackendTarget     string   `yaml:"backendTarget"`
		DefaultEnabled    bool     `yaml:"defaultEnabled"`
		WorkspaceRequired bool     `yaml:"workspaceRequired"`
		PublicRoutes      []string `yaml:"publicRoutes"`
	} `yaml:"apps"`
}

func Load(path string) ([]app.App, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var source file
	if err := yaml.Unmarshal(data, &source); err != nil {
		return nil, err
	}
	if len(source.Apps) == 0 {
		return nil, errors.New("application catalogue is empty")
	}

	seenID := make(map[uuid.UUID]bool, len(source.Apps))
	seenCode := make(map[string]bool, len(source.Apps))
	seenRoute := make(map[string]bool, len(source.Apps))
	validCode := regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	out := make([]app.App, 0, len(source.Apps))
	for _, raw := range source.Apps {
		id, err := uuid.Parse(raw.ID)
		code := strings.TrimSpace(raw.Code)
		if err != nil || !validCode.MatchString(code) || raw.Name == "" || !strings.HasPrefix(raw.FrontendRoute, "/") ||
			raw.BackendTarget == "" || seenID[id] || seenCode[code] || seenRoute[raw.FrontendRoute] {
			return nil, errors.New("invalid or duplicate application catalogue entry")
		}

		seenID[id] = true
		seenCode[code] = true
		seenRoute[raw.FrontendRoute] = true
		out = append(out, app.App{
			ID:                id,
			Code:              code,
			Name:              raw.Name,
			FrontendRoute:     raw.FrontendRoute,
			BackendTarget:     raw.BackendTarget,
			DefaultEnabled:    raw.DefaultEnabled,
			WorkspaceRequired: raw.WorkspaceRequired,
			PublicRoutes:      raw.PublicRoutes,
		})
	}

	return out, nil
}
