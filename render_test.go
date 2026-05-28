package commo_test

import (
	"html/template"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/commo"
)

func TestRender(t *testing.T) {
	names := allEmailTemplates(t)
	for _, name := range names {
		text, html, err := commo.Render(name, nil)
		require.NoError(t, err, "could not render %q", name)
		require.NotEmpty(t, text, "no text data returned for %q", name)
		require.NotEmpty(t, html, "no html data returned for %q", name)
	}
}

func TestRenderUnknown(t *testing.T) {
	commo.WithTemplates(loadTestTemplates())
	_, _, err := commo.Render("foo", nil)
	require.EqualError(t, err, "could not find \"foo.txt\" in templates", "expected unknown template")
}

// Ensures that an error is returned when the template is not found.
func TestRenderStringPropagatesError(t *testing.T) {
	templates := map[string]*template.Template{
		"broken.txt":  template.Must(template.New("broken.txt").Parse(`{{call .Fail}}`)),
		"broken.html": template.Must(template.New("broken.html").Parse(`{{call .Fail}}`)),
	}
	commo.WithTemplates(templates)

	_, _, err := commo.RenderString("broken", nil)
	require.Error(t, err)
}

func allEmailTemplates(t *testing.T) []string {
	paths := make(map[string]struct{})
	ls, err := filepath.Glob("templates/*.*")
	require.NoError(t, err, "could not ls templates directory")

	for _, path := range ls {
		base := filepath.Base(path)
		base = strings.TrimSuffix(base, filepath.Ext(base))
		paths[base] = struct{}{}
	}

	out := make([]string, 0, len(paths))
	for path := range paths {
		out = append(out, path)
	}

	return out
}
