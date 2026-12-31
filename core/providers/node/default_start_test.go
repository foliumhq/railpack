package node

import (
	"os"
	"path/filepath"
	"testing"

	testingUtils "github.com/railwayapp/railpack/core/testing"
	"github.com/stretchr/testify/require"
)

func TestDeployWithoutStartScript(t *testing.T) {
	tests := []struct {
		name         string
		dependencies string
		build        string
		configFile   string
		config       string
		startCommand string
		outputDir    string
	}{
		{"sveltekit on node", `"svelte":"5","@sveltejs/kit":"2","@sveltejs/adapter-node":"5"`, "vite build", "", "", "node build", ""},
		{"sveltekit prerendered", `"svelte":"5","@sveltejs/kit":"2","@sveltejs/adapter-static":"3"`, "vite build", "", "", "", "build"},
		{"astro on node", `"astro":"5","@astrojs/node":"9"`, "astro build", "astro.config.mjs", "", "node dist/server/entry.mjs", ""},
		{"nuxt prerendered", `"nuxt":"4"`, "nuxt generate", "", "", "", ".output/public"},
		{"next", `"next":"16"`, "next build", "", "", "next start", ""},
		{"next exported without a space", `"next":"16"`, "next build", "next.config.mjs", `export default {output:"export"}`, "", "out"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			packageJson := `{"name":"app","scripts":{"build":"` + tt.build + `"},"dependencies":{` + tt.dependencies + `}}`
			require.NoError(t, os.WriteFile(filepath.Join(dir, "package.json"), []byte(packageJson), 0o600))
			if tt.configFile != "" {
				require.NoError(t, os.WriteFile(filepath.Join(dir, tt.configFile), []byte(tt.config), 0o600))
			}

			ctx := testingUtils.CreateGenerateContext(t, dir)
			provider := NodeProvider{}
			require.NoError(t, provider.Initialize(ctx))

			require.Equal(t, tt.outputDir != "", provider.isSPA(ctx))
			if tt.outputDir != "" {
				require.Equal(t, tt.outputDir, provider.getOutputDirectory(ctx))
				return
			}
			require.Equal(t, tt.startCommand, provider.GetStartCommand(ctx))
		})
	}
}
