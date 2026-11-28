package gatewayconfig

import (
	"appreg/internal/appreg/app"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func TestRenderRoutes(t *testing.T) {
	const code = "example"
	id, err := uuid.Parse("00000000-0000-4000-8000-000000000001")
	require.NoError(t, err)
	anotherID, err := uuid.Parse("00000000-0000-4000-8000-000000000002")
	require.NoError(t, err)
	data, err := Render([]app.App{
		{ID: id, Code: code, BackendTarget: "example-service:8082", WorkspaceRequired: true, PublicRoutes: []string{"^/p/[a-z]+$"}},
		{ID: anotherID, Code: "another", BackendTarget: "another-service:8082"},
	}, "aura-platform.test")
	require.NoError(t, err)
	var generated document
	require.NoError(t, yaml.Unmarshal(data, &generated))
	require.Equal(t, "gateway/service/v1", generated.Kind)
	require.Equal(t, -1, generated.Weight)
	require.Len(t, generated.Routes, 3)
	require.Equal(t, "^/api/example/.*$", generated.Routes[0].Pattern)
	require.Equal(t, "example-service:8082", generated.Routes[0].Target)
	require.Equal(t, []string{"session", "workspace", "access"}, []string{
		generated.Routes[0].Interceptors[0].ID, generated.Routes[0].Interceptors[1].ID, generated.Routes[0].Interceptors[2].ID,
	})
	require.Equal(t, id.String(), generated.Routes[0].Interceptors[2].Parameters["moduleID"])
	require.Empty(t, generated.Routes[1].Interceptors)
	require.Equal(t, "^(?:example\\.)?aura-platform\\.test(?::[0-9]+)?$", generated.Routes[1].HeaderMatch[0].ValueRegex)
	hostPattern := regexp.MustCompile(generated.Routes[1].HeaderMatch[0].ValueRegex)
	require.True(t, hostPattern.MatchString("aura-platform.test"))
	require.True(t, hostPattern.MatchString("example.aura-platform.test"))
	require.True(t, hostPattern.MatchString("example.aura-platform.test:8080"))
	require.False(t, hostPattern.MatchString("another.aura-platform.test"))
	require.Equal(t, []string{"session", "access"}, []string{generated.Routes[2].Interceptors[0].ID, generated.Routes[2].Interceptors[1].ID})

	_, err = Render([]app.App{{ID: id, Code: code, BackendTarget: "example-service:8082"}}, "bad/domain")
	require.Error(t, err)
	_, err = Render([]app.App{{ID: id, Code: code, BackendTarget: "bad"}}, "aura-platform.test")
	require.Error(t, err)
}

func TestWriteReplacesCompleteFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "modules.yaml")
	require.NoError(t, os.WriteFile(path, []byte("old"), 0o600))
	require.NoError(t, Write(path, []byte("new")))
	contents, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "new", string(contents))
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o644), info.Mode().Perm())
	require.Error(t, Write(filepath.Join(t.TempDir(), "missing", "modules.yaml"), []byte("no")))
}
