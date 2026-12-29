package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	baseURL = "https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/meta/geo"
)

// download downloads a URL and returns the body as bytes.
func download(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GET %s: status %d", url, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// expandFile reads a source file (e.g. src/geosite/us), resolves include: lines
// by downloading the referenced .list from meta-rules-dat, and returns all domain
// rules as plain text (one per line, with +. prefix for suffix match).
func expandFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "include:") {
			name := strings.TrimSpace(strings.TrimPrefix(line, "include:"))
			url := fmt.Sprintf("%s/geosite/%s.list", baseURL, name)
			data, err := download(url)
			if err != nil {
				return nil, fmt.Errorf("include %s: %w", name, err)
			}
			fmt.Printf("    ↓ include:%s (%d bytes)\n", name, len(data))
			lines = append(lines, string(data))
		} else {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return []byte(strings.Join(lines, "\n") + "\n"), nil
}

// expandGeoIP downloads the upstream .list for a geoip category.
func expandGeoIP(name string) ([]byte, error) {
	url := fmt.Sprintf("%s/geoip/%s.list", baseURL, name)
	data, err := download(url)
	if err != nil {
		return nil, err
	}
	fmt.Printf("    ↓ %s (%d bytes)\n", url, len(data))
	return data, nil
}

func main() {
	srcDir := "src"
	outDir := "out"

	// --- Geosite ---
	geositeSrc := filepath.Join(srcDir, "geosite")
	geositeOut := filepath.Join(outDir, "geo", "geosite")
	os.MkdirAll(geositeOut, 0755)

	entries, err := os.ReadDir(geositeSrc)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading %s: %v\n", geositeSrc, err)
		os.Exit(1)
	}

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		if name == "" {
			name = e.Name()
		}
		fmt.Printf("[geosite] %s\n", name)

		expanded, err := expandFile(filepath.Join(geositeSrc, e.Name()))
		if err != nil {
			fmt.Fprintf(os.Stderr, "  ERROR: %v\n", err)
			os.Exit(1)
		}

		outPath := filepath.Join(geositeOut, name+".mrs")
		if err := saveMetaRuleSet(expanded, "domain", outPath); err != nil {
			fmt.Fprintf(os.Stderr, "  ERROR compiling: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  ✓ %s (%d bytes)\n", outPath, len(expanded))
	}

	// --- GeoIP ---
	geoipSrc := filepath.Join(srcDir, "geoip")
	geoipOut := filepath.Join(outDir, "geo", "geoip")
	os.MkdirAll(geoipOut, 0755)

	entries, err = os.ReadDir(geoipSrc)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading %s: %v\n", geoipSrc, err)
		os.Exit(1)
	}

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		if name == "" {
			name = e.Name()
		}
		fmt.Printf("[geoip] %s\n", name)

		data, err := expandGeoIP(name)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  ERROR: %v\n", err)
			os.Exit(1)
		}

		outPath := filepath.Join(geoipOut, name+".mrs")
		if err := saveMetaRuleSet(data, "ipcidr", outPath); err != nil {
			fmt.Fprintf(os.Stderr, "  ERROR compiling: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("  ✓ %s (%d bytes)\n", outPath, len(data))
	}

	fmt.Println("\nDone! Output in:", outDir)
}