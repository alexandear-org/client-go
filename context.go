//
// Copyright 2021, Sander van Harmelen
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package gitlab

import "context"

// contextKey is key of context used internal client-go
type contextKey struct{}

// retryableStatusCodesKey is context key of retryableStatusCodes.
// Value type of this key must be `[]int`
// This is used in [WithRetryForStatusCodes] and [retryHTTPCheck].
var retryableStatusCodesKey contextKey

// getRetryableStatusCodesFromContext returns retryableStatusCodes from Context.
// If retryableStatusCodes doesn't exist in context, return empty slice
func getRetryableStatusCodesFromContext(ctx context.Context) []int {
	val := ctx.Value(retryableStatusCodesKey)

	// initialize retryableStatusCodes in context
	if val == nil {
		return []int{}
	}

	return val.([]int)
}
