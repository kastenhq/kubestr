// Copyright 2020 Kubestr Developers

// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at

// 	http://www.apache.org/licenses/LICENSE-2.0

// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cmd

import (
	"strings"
	"testing"
)

func TestCSICheckInvalidPVCSize(t *testing.T) {
	flag := csiCheckCmd.Flags().Lookup("pvc-size")
	if flag == nil {
		t.Fatal("missing --pvc-size flag")
	}

	oldSize, changed := csiCheckPVCSize, flag.Changed
	t.Cleanup(func() {
		csiCheckPVCSize = oldSize
		flag.Changed = changed
	})

	t.Setenv("KUBECONFIG", t.TempDir()+"/missing")

	for _, size := range []string{"invalid", "0", "-1Gi", ""} {
		t.Run(size, func(t *testing.T) {
			if err := csiCheckCmd.Flags().Set("pvc-size", size); err != nil {
				t.Fatal(err)
			}

			err := csiCheckCmd.RunE(csiCheckCmd, nil)
			if err == nil || !strings.Contains(err.Error(), "invalid PVC size") {
				t.Fatalf("--pvc-size=%q: expected a validation error, got %v", size, err)
			}
		})
	}
}
