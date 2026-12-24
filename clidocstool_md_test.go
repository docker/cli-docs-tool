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

package clidocstool

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestGenMarkdownTreeShorterSource(t *testing.T) {
	const before = "# Handwritten title\n\n<!---MARKER_GEN_START-->\n"
	const after = "<!---MARKER_GEN_END-->\n\nHandwritten notes.\n"

	sourceDir := t.TempDir()
	targetDir := t.TempDir()
	source := filepath.Join(sourceDir, "demo.md")
	target := filepath.Join(targetDir, "demo.md")
	if err := os.WriteFile(source, []byte(before+after), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(before+after+"obsolete text"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := &cobra.Command{Use: "demo", Short: "Demo command"}
	c, err := New(Options{
		Root:      cmd,
		SourceDir: sourceDir,
		TargetDir: targetDir,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.GenMarkdownTree(cmd); err != nil {
		t.Fatal(err)
	}

	actual, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	const want = before + "Demo command\n\n\n" + after
	if string(actual) != want {
		t.Errorf("expected:\n%s\ngot:\n%s", want, actual)
	}
}

func TestGenMarkdownTreeInvalidMarkers(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			// TODO(thaJeztah); consider supporting (skipping) markdown without markers (only manual content).
			name:   "no markers",
			source: "# Demo\n\nSome handwritten content.\n",
			want:   "no start marker in demo.md",
		},
		{
			name:   "missing start marker",
			source: "<!---MARKER_GEN_END-->\n",
			want:   "no start marker in demo.md",
		},
		{
			name:   "missing end marker",
			source: "<!---MARKER_GEN_START-->\n",
			want:   "no end marker after the start marker in demo.md",
		},
		{
			name:   "reversed markers",
			source: "<!---MARKER_GEN_END-->\n<!---MARKER_GEN_START-->\n",
			want:   "no end marker after the start marker in demo.md",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "demo.md")
			if err := os.WriteFile(path, []byte(tc.source), 0o644); err != nil {
				t.Fatal(err)
			}

			cmd := &cobra.Command{Use: "demo", Short: "Demo command"}
			c, err := New(Options{
				Root:      cmd,
				SourceDir: dir,
			})
			if err != nil {
				t.Fatal(err)
			}

			err = c.GenMarkdownTree(cmd)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("expected error %q, got %v", tc.want, err)
			}

			// Invalid markers should leave the original document untouched.
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != tc.source {
				t.Errorf("source was modified:\n%s", data)
			}
		})
	}
}

func TestGenMarkdownTree(t *testing.T) {
	setup()
	tmpdir := t.TempDir()

	err := copyFile(filepath.Join("fixtures", "buildx_stop.pre.md"), filepath.Join(tmpdir, "buildx_stop.md"))
	if err != nil {
		t.Fatal(err)
	}

	c, err := New(Options{
		Root:      dockerCmd,
		SourceDir: tmpdir,
		Plugin:    false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.GenMarkdownTree(dockerCmd); err != nil {
		t.Fatal(err)
	}

	compareFixtures(t, tmpdir, func(name string) bool {
		return strings.HasSuffix(name, ".md") && !strings.HasSuffix(name, ".pre.md")
	})
}
