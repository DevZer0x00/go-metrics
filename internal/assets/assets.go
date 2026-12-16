// Package assets предоставляет встроенные HTML-шаблоны и функции для их рендеринга.
package assets

import (
	"embed"
	"html/template"
	"io"
	"sync"
)

// templatesFS содержит встроенные HTML-шаблоны из каталога html.
//
//go:embed html/**/*.tmpl
var templatesFS embed.FS

var getTemplates = sync.OnceValues(func() (*template.Template, error) {
	return template.ParseFS(templatesFS, "html/**/*.tmpl")
})

// GetAllMetricsTemplateData описывает данные одной метрики для отображения
// в HTML-шаблоне списка всех метрик.
type GetAllMetricsTemplateData struct {
	Name  string
	Value string
}

// ExecuteGetAllMetricsTemplate рендерит HTML-шаблон `metrics_list.tmpl` со списком метрик data
// и записывает результат в w.
func ExecuteGetAllMetricsTemplate(w io.Writer, data []*GetAllMetricsTemplateData) error {
	tmpls, err := getTemplates()
	if err != nil {
		return err
	}

	return tmpls.ExecuteTemplate(w, "metrics_list.tmpl", data)
}
