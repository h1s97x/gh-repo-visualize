package visualize

import (
	"html/template"
	"testing"
)

func TestMarshalJSONReturnsError(t *testing.T) {
	out, err := marshalJSON(make(chan int))
	if err == nil {
		t.Fatal("marshalJSON should reject unsupported values")
	}
	if out != "" {
		t.Errorf("marshalJSON returned partial output on error: %q", out)
	}
	if _, err := MarshalJSON(make(chan int)); err == nil {
		t.Fatal("MarshalJSON should propagate marshal errors")
	}
}

func TestRenderHTMLTemplateReturnsError(t *testing.T) {
	tmpl := template.Must(template.New("broken").Parse(`{{.Missing}}`))
	out, err := renderHTMLTemplate(tmpl, 1)
	if err == nil {
		t.Fatal("renderHTMLTemplate should propagate template execution errors")
	}
	if out != "" {
		t.Errorf("renderHTMLTemplate returned partial output on error: %q", out)
	}
}
