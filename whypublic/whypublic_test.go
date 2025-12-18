package whypublic_test

import (
	"testing"

	"github.com/andyollylarkin/go-whypublic/whypublic"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), whypublic.Analyzer, "a")
}
