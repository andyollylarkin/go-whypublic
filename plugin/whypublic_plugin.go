package main

import (
	"github.com/andyollylarkin/go-whypublic/whypublic"
	"golang.org/x/tools/go/analysis"
)

// AnalyzerPlugin exposes the whypublic analyzer to golangci-lint via Go plugins.
type AnalyzerPlugin struct{}

// GetAnalyzers satisfies golangci-lint's plugin contract.
func (*AnalyzerPlugin) GetAnalyzers() []*analysis.Analyzer {
	return []*analysis.Analyzer{whypublic.Analyzer}
}
