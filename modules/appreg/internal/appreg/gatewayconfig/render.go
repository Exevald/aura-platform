package gatewayconfig

import (
	"fmt"
	"net"
	"regexp"
	"strings"
	"uuid"

	"go.yaml.in/yaml/v3"

	"appreg/internal/appreg/app"
)

var domainPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]*[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]*[a-z0-9])?)+$`)
var codePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func Render(apps []app.App, baseDomain string) ([]byte, error) {
	if len(apps) == 0 || !domainPattern.MatchString(baseDomain) {
		return nil, fmt.Errorf("invalid app catalogue or base domain")
	}
	doc := document{Kind: "gateway/service/v1", Name: "appreg-modules", Weight: -1}
	for _, module := range apps {
		if module.ID == uuid.Nil() || !codePattern.MatchString(module.Code) {
			return nil, fmt.Errorf("invalid app identity %q", module.Code)
		}
		if _, _, err := net.SplitHostPort(module.BackendTarget); err != nil {
			return nil, fmt.Errorf("invalid backend for %q: %w", module.Code, err)
		}
		interceptors := []invocation{{ID: "session"}}
		if module.WorkspaceRequired {
			interceptors = append(interceptors, invocation{ID: "workspace"})
		}
		interceptors = append(interceptors, invocation{ID: "access", Parameters: map[string]string{"moduleID": module.ID.String()}})
		doc.Routes = append(doc.Routes, route{Pattern: `^/api/` + regexp.QuoteMeta(module.Code) + `/.*$`, Target: module.BackendTarget, Interceptors: interceptors})
		for _, pattern := range module.PublicRoutes {
			if !strings.HasPrefix(pattern, "^/") || !strings.HasSuffix(pattern, "$") {
				return nil, fmt.Errorf("invalid public route for %q", module.Code)
			}
			doc.Routes = append(doc.Routes, route{Pattern: pattern, Target: module.BackendTarget,
				HeaderMatch: []headerMatch{{
					Header:     "Host",
					ValueRegex: `^(?:` + regexp.QuoteMeta(module.Code) + `\.)?` + regexp.QuoteMeta(baseDomain) + `(?::[0-9]+)?$`},
				}})
		}
	}
	return yaml.Marshal(doc)
}

type invocation struct {
	ID         string            `yaml:"id"`
	Parameters map[string]string `yaml:"parameters,omitempty"`
}

type headerMatch struct {
	Header     string `yaml:"header"`
	ValueRegex string `yaml:"valueRegex"`
}

type route struct {
	Pattern      string        `yaml:"pattern"`
	Target       string        `yaml:"target"`
	HeaderMatch  []headerMatch `yaml:"headerMatch,omitempty"`
	Interceptors []invocation  `yaml:"interceptors,omitempty"`
}

type document struct {
	Kind   string  `yaml:"kind"`
	Name   string  `yaml:"name"`
	Weight int     `yaml:"weight"`
	Routes []route `yaml:"routes"`
}
