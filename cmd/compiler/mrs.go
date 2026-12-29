package main

import (
	"os"

	P "github.com/metacubex/mihomo/constant/provider"
	RP "github.com/metacubex/mihomo/rules/provider"
)

// saveMetaRuleSet compiles a text rule list into a .mrs file.
func saveMetaRuleSet(buf []byte, behavior string, outputPath string) error {
	b, err := P.ParseBehavior(behavior)
	if err != nil {
		return err
	}
	f, err := P.ParseRuleFormat("text")
	if err != nil {
		return err
	}
	targetFile, err := os.OpenFile(outputPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer targetFile.Close()
	return RP.ConvertToMrs(buf, b, f, targetFile)
}