package assets

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetTemplates(t *testing.T) {
	templates = nil

	tmpls, err := getTemplates()
	require.NoError(t, err)
	require.NotNil(t, tmpls)

	assert.NotNil(t, tmpls.Lookup("metrics_list.tmpl"))

	tmplsCached, err := getTemplates()
	require.NoError(t, err)
	assert.Same(t, tmpls, tmplsCached)
}

func TestExecuteGetAllMetricsTemplate(t *testing.T) {
	templates = nil
	var buf bytes.Buffer

	data := []*GetAlMetricsTemplateData{
		{Name: "Alloc", Value: "1024"},
		{Name: "Sys", Value: "2048"},
	}

	err := ExecuteGetAllMetricsTemplate(&buf, data)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "Alloc")
	assert.Contains(t, output, "1024")
	assert.Contains(t, output, "Sys")
	assert.Contains(t, output, "2048")
}
