package node

import "regexp"

const DefaultNuxtStaticOutputDirectory = ".output/public"

var nuxtGenerateRegex = regexp.MustCompile(`\bnux[it] generate\b`)

func (p *NodeProvider) isNuxt() bool {
	return p.hasDependency("nuxt")
}

func (p *NodeProvider) isNuxtSPA() bool {
	return p.isNuxt() && nuxtGenerateRegex.MatchString(p.getScripts(p.packageJson, "build"))
}
