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

import (
	"context"
	"github.com/hashicorp/go-retryablehttp"
)

// contextKey is key of context used internal client-go
type contextKey struct{}

// retryableStatusCodesKey is context key of retryableStatusCodes.
// Value type of this key must be `[]int`
// This is used in [WithRetryForStatusCodes] and [RetryHTTPCheck].
var retryableStatusCodesKey contextKey

// checkRetryKey is context key of requestRetry.
// Value type of this key must be `retryablehttp.CheckRetry`
// This is used in [WithRequestRetry].
var checkRetryKey contextKey

// retryableStatusCodesFromContext returns retryableStatusCodes from Context.
// If retryableStatusCodes doesn't exist in context, return nil
func retryableStatusCodesFromContext(ctx context.Context) []int {
	val := ctx.Value(retryableStatusCodesKey)

	// There is no retryableStatusCodes in context
	if val == nil {
		return nil
	}

	return val.([]int)
}

// checkRetryFromContext returns checkRetry from Context.
// If checkRetry doesn't exist in context, return nil
func checkRetryFromContext(ctx context.Context) *retryablehttp.CheckRetry {
	val := ctx.Value(checkRetryKey)

	// There is no checkRetry in context
	if val == nil {
		return nil
	}

	fun := val.(retryablehttp.CheckRetry)

	return &fun
}
