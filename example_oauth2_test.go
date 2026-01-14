package gitlab_test

import "fmt"

// Example_oauth2 demonstrates OAuth2 authentication flow.
// OAuth2 requires interactive browser authentication, so this example
// shows the general structure. See the gitlaboauth2 package for full implementation.
func Example_oauth2() {
	fmt.Println("OAuth2 authentication flow:")
	fmt.Println("1. Create OAuth2 config with your client ID and redirect URL")
	fmt.Println("2. Start callback server to receive authorization code")
	fmt.Println("3. User authorizes in browser")
	fmt.Println("4. Exchange code for access token")
	fmt.Println("5. Create GitLab client with the token")
	fmt.Println("")
	fmt.Println("For complete implementation, see:")
	fmt.Println("https://pkg.go.dev/gitlab.com/gitlab-org/api/client-go/gitlaboauth2")

	// Output:
	// OAuth2 authentication flow:
	// 1. Create OAuth2 config with your client ID and redirect URL
	// 2. Start callback server to receive authorization code
	// 3. User authorizes in browser
	// 4. Exchange code for access token
	// 5. Create GitLab client with the token
	//
	// For complete implementation, see:
	// https://pkg.go.dev/gitlab.com/gitlab-org/api/client-go/gitlaboauth2
}
