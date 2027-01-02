package python

import (
	"os"
	"path/filepath"
	"testing"

	testingUtils "github.com/railwayapp/railpack/core/testing"
	"github.com/stretchr/testify/require"
)

func TestStreamlitStartCommand(t *testing.T) {
	const streamlit = "import streamlit as st\n"
	run := func(file string) string {
		return "streamlit run \"" + file + "\" --server.address 0.0.0.0 --server.port ${PORT:-8000} --server.headless true"
	}

	tests := []struct {
		name         string
		requirements string
		files        map[string]string
		want         string
	}{
		{"main file", "streamlit>=1.50", map[string]string{"main.py": streamlit}, run("main.py")},
		{"one folder deep", "streamlit", map[string]string{"My App/streamlit_app.py": streamlit}, run("My App/streamlit_app.py")},
		{"two apps", "streamlit", map[string]string{"a/streamlit_app.py": streamlit, "b/streamlit_app.py": streamlit}, ""},
		{"a main file that is something else", "streamlit", map[string]string{"main.py": "print(1)\n"}, "python main.py"},
		{"fastapi next to streamlit", "fastapi\nuvicorn\nstreamlit", map[string]string{"main.py": "import fastapi\n", "streamlit_app.py": streamlit}, "uvicorn main:app --host 0.0.0.0 --port ${PORT:-8000}"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			tt.files["requirements.txt"] = tt.requirements
			for file, contents := range tt.files {
				require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, file)), 0o700))
				require.NoError(t, os.WriteFile(filepath.Join(dir, file), []byte(contents), 0o600))
			}

			provider := PythonProvider{}
			require.Equal(t, tt.want, provider.GetStartCommand(testingUtils.CreateGenerateContext(t, dir)))
		})
	}
}
