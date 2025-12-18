package main

import (
	"github.com/andyollylarkin/go-whypublic/whypublic"
	"golang.org/x/tools/go/analysis/unitchecker"
)

func main() {
	unitchecker.Main(whypublic.Analyzer)
}
