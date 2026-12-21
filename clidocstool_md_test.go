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
	"path/filepath"
	"strings"
	"testing"
)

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
