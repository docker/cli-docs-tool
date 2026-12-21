// Copyright 2021 cli-docs-tool authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	mdDir := t.TempDir()
	targetDir := t.TempDir()
	if err := generate(mdDir, targetDir); err != nil {
		t.Fatal(err)
	}

	t.Run("markdown", func(t *testing.T) {
		files, err := filepath.Glob(filepath.Join(mdDir, "*.md"))
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 0 {
			t.Fatal("no Markdown files generated")
		}

		for _, file := range files {
			name := filepath.Base(file)
			t.Run(name, func(t *testing.T) {
				expected, err := os.ReadFile(filepath.Join("docs", name))
				if err != nil {
					t.Fatal(err)
				}
				actual, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(expected, actual) {
					t.Error("Markdown is out of date; run 'go run .' in the example directory")
				}
			})
		}
	})

	for file, want := range map[string]string{
		"docker_demo_create.yaml":  "docker demo create --replicas 3 web",
		"docker-demo-config-get.1": "Print a default value",
	} {
		t.Run(file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(targetDir, file))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), want) {
				t.Errorf("expected %s to contain %q", file, want)
			}
		})
	}

	// Plugin mode skips the root command.
	for _, file := range []string{
		filepath.Join(mdDir, "docker.md"),
		filepath.Join(targetDir, "docker.yaml"),
		filepath.Join(targetDir, "docker.1"),
	} {
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			t.Errorf("expected %s to be absent, got %v", file, err)
		}
	}

	// Hidden commands are excluded from Markdown.
	if _, err := os.Stat(filepath.Join(mdDir, "demo_diagnose.md")); !os.IsNotExist(err) {
		t.Errorf("expected demo_diagnose.md to be absent, got %v", err)
	}
}
