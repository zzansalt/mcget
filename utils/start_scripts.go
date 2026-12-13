package util

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type StartScriptOptions struct {
	Create      bool
	Flags       string
	AutoInstall bool
}

// IsInstallerServer reports whether the server distributes an installer JAR
// rather than a directly runnable server JAR.
func IsInstallerServer(server string) bool {
	return server == "forge" || server == "neoforge"
}

// FormatJavaCommand builds the java invocation written into run.bat / run.sh.
func FormatJavaCommand(server, jarName string, opts StartScriptOptions) string {
	parts := []string{"java"}
	if flags := strings.TrimSpace(opts.Flags); flags != "" {
		parts = append(parts, flags)
	}
	parts = append(parts, "-jar", fmt.Sprintf("%q", jarName))
	if server != "velocity" {
		parts = append(parts, "nogui")
	}
	return strings.Join(parts, " ")
}

// CreateStartScripts writes run.bat and run.sh next to the downloaded server JAR.
func CreateStartScripts(server, jarPath string, opts StartScriptOptions) ([]string, error) {
	dir := filepath.Dir(jarPath)
	jarName := filepath.Base(jarPath)
	javaCmd := FormatJavaCommand(server, jarName, opts)

	batContent := fmt.Sprintf(
		"@echo off\r\nchcp 65001 >nul\r\ncd /d \"%%~dp0\"\r\n%s\r\npause\r\n",
		javaCmd,
	)
	shContent := fmt.Sprintf(
		"#!/usr/bin/env sh\ncd \"$(dirname \"$0\")\" || exit 1\nexec %s\n",
		javaCmd,
	)

	if err := os.WriteFile(filepath.Join(dir, "run.bat"), []byte(batContent), 0644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "run.sh"), []byte(shContent), 0755); err != nil {
		return nil, err
	}
	return []string{"run.bat", "run.sh"}, nil
}
