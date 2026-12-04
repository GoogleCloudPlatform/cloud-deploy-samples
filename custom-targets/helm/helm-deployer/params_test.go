// Copyright 2026 Google LLC

// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at

//     https://www.apache.org/licenses/LICENSE-2.0

// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestDetermineParams(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want *params
	}{
		{
			name: "required cluster only",
			env: map[string]string{
				gkeClusterEnvkey: "projects/p/locations/us-central1/clusters/c",
			},
			want: &params{
				gkeCluster: "projects/p/locations/us-central1/clusters/c",
			},
		},
		{
			name: "templateLookup true only",
			env: map[string]string{
				gkeClusterEnvkey:     "projects/p/locations/us-central1/clusters/c",
				templateLookupEnvKey: "true",
			},
			want: &params{
				gkeCluster:     "projects/p/locations/us-central1/clusters/c",
				templateLookup: true,
			},
		},
		{
			name: "templateValidate true only",
			env: map[string]string{
				gkeClusterEnvkey:       "projects/p/locations/us-central1/clusters/c",
				templateValidateEnvKey: "true",
			},
			want: &params{
				gkeCluster:       "projects/p/locations/us-central1/clusters/c",
				templateValidate: true,
			},
		},
		{
			name: "templateLookup true and templateValidate false",
			env: map[string]string{
				gkeClusterEnvkey:       "projects/p/locations/us-central1/clusters/c",
				templateLookupEnvKey:   "true",
				templateValidateEnvKey: "false",
			},
			want: &params{
				gkeCluster:       "projects/p/locations/us-central1/clusters/c",
				templateLookup:   true,
				templateValidate: false,
			},
		},
		{
			name: "all parameters set",
			env: map[string]string{
				gkeClusterEnvkey:       "projects/p/locations/us-central1/clusters/c",
				configPathEnvKey:       "charts/app",
				namespaceEnvKey:        "prod",
				templateLookupEnvKey:   "true",
				templateValidateEnvKey: "true",
				upgradeTimeoutEnvKey:   "10m",
			},
			want: &params{
				gkeCluster:       "projects/p/locations/us-central1/clusters/c",
				configPath:       "charts/app",
				namespace:        "prod",
				templateLookup:   true,
				templateValidate: true,
				upgradeTimeout:   "10m",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v)
			}

			got, err := determineParams()
			if err != nil {
				t.Fatalf("determineParams() unexpected error: %v", err)
			}
			if diff := cmp.Diff(tc.want, got, cmp.AllowUnexported(params{})); diff != "" {
				t.Errorf("determineParams() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDetermineParamsErrors(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{
			name: "missing gkeCluster",
			env:  map[string]string{},
		},
		{
			name: "invalid templateLookup",
			env: map[string]string{
				gkeClusterEnvkey:     "projects/p/locations/us-central1/clusters/c",
				templateLookupEnvKey: "notabool",
			},
		},
		{
			name: "invalid templateValidate",
			env: map[string]string{
				gkeClusterEnvkey:       "projects/p/locations/us-central1/clusters/c",
				templateValidateEnvKey: "notabool",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v)
			}

			if _, err := determineParams(); err == nil {
				t.Errorf("determineParams() got error = nil, want non-nil error")
			}
		})
	}
}
