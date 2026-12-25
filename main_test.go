// Copyright 2026 Chaos Mesh Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package main

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSizeArguments(t *testing.T) {
	for _, tc := range []struct {
		args  []string
		valid bool
	}{
		{[]string{"--size", "100MiB"}, true},
		{[]string{"-size", "100"}, true},
		{[]string{"--size", "25%", "--workers", "2", "--time", "0s", "--client"}, true},
		{[]string{"--size", "100 MiB"}, false},
		{[]string{"--size", "100", "MiB"}, false},
		{[]string{"--size=100MiB "}, false},
		{[]string{"--size", "100\tMiB"}, false},
	} {
		fs := flag.NewFlagSet("memStress", flag.ContinueOnError)
		if err := parseFlags(fs, tc.args); (err == nil) != tc.valid {
			t.Errorf("args %q: expected valid=%t, got %v", tc.args, tc.valid, err)
		}
	}
}

func TestLinearGrowSubMillisecond(t *testing.T) {
	pageSize := os.Getpagesize()
	data := make([]byte, 2*pageSize)
	for i := 0; i < len(data); i += pageSize {
		data[i] = 1
	}

	linearGrow(data, uint64(len(data)), 500*time.Microsecond)

	for i := 0; i < len(data); i += pageSize {
		if data[i] != 0 {
			t.Errorf("page %d was not touched", i/pageSize)
		}
	}
}

func TestCgroupMemoryLimitAt(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  uint64
		ok    bool
	}{
		{
			name: "v2 finite limit",
			files: map[string]string{
				"cgroup.controllers": "memory\n",
				"memory.max":         "67108864\n",
			},
			want: 67108864,
			ok:   true,
		},
		{
			name: "v2 unlimited",
			files: map[string]string{
				"cgroup.controllers": "memory\n",
				"memory.max":         "max\n",
			},
			ok: false,
		},
		{
			name: "v1 finite limit",
			files: map[string]string{
				"memory/memory.limit_in_bytes": "67108864\n",
			},
			want: 67108864,
			ok:   true,
		},
		{
			name: "v1 unlimited sentinel",
			files: map[string]string{
				"memory/memory.limit_in_bytes": "9221111107710807807\n",
			},
			ok: false,
		},
		{
			name:  "no cgroup files",
			files: map[string]string{},
			ok:    false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for name, content := range tc.files {
				path := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			got, ok := cgroupMemoryLimitAt(root)
			if ok != tc.ok || (ok && got != tc.want) {
				t.Errorf("cgroupMemoryLimitAt() = (%d, %t), want (%d, %t)", got, ok, tc.want, tc.ok)
			}
		})
	}
}
