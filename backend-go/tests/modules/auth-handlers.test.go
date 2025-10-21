package modules

import (
	"net/http"
	"testing"

	"incident-commander/tests"
)

func TestAuth_Register(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	testCases := []tests.TestCase{
		{
			Name:   "Register with valid data",
			Method: "POST",
			Path:   "/api/v1/auth/register",
			Body: map[string]interface{}{
				"email":    "newuser@example.com",
				"password": "SecurePass123",
				"name":     "New User",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusCreated,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if _, ok := response["token"]; !ok {
					t.Error("Response should contain 'token' field")
				}

				if _, ok := response["user"]; !ok {
					t.Error("Response should contain 'user' field")
				}
			},
		},
		{
			Name:   "Register with invalid email",
			Method: "POST",
			Path:   "/api/v1/auth/register",
			Body: map[string]interface{}{
				"email":    "invalid-email",
				"password": "SecurePass123",
				"name":     "New User",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusBadRequest,
			ExpectedError:  "validation_error",
		},
		{
			Name:   "Register with weak password",
			Method: "POST",
			Path:   "/api/v1/auth/register",
			Body: map[string]interface{}{
				"email":    "user@example.com",
				"password": "123",
				"name":     "New User",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusBadRequest,
			ExpectedError:  "validation_error",
		},
		{
			Name:   "Register with XSS attempt in name",
			Method: "POST",
			Path:   "/api/v1/auth/register",
			Body: map[string]interface{}{
				"email":    "user@example.com",
				"password": "SecurePass123",
				"name":     "<script>alert('XSS')</script>",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusBadRequest,
			ExpectedError:  "validation_error",
		},
		{
			Name:   "Register with SQL injection attempt in email",
			Method: "POST",
			Path:   "/api/v1/auth/register",
			Body: map[string]interface{}{
				"email":    "user@example.com OR 1=1--",
				"password": "SecurePass123",
				"name":     "New User",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusBadRequest,
			ExpectedError:  "validation_error",
		},
		{
			Name:   "Register with missing fields",
			Method: "POST",
			Path:   "/api/v1/auth/register",
			Body: map[string]interface{}{
				"email": "user@example.com",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusBadRequest,
			ExpectedError:  "validation_error",
		},
	}

	for _, tc := range testCases {
		app.RunTestCase(t, tc)
	}
}

func TestAuth_Login(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	email := "loginuser@example.com"
	password := "SecurePass123"
	app.RegisterUser(t, email, password, "Login User")

	testCases := []tests.TestCase{
		{
			Name:   "Login with valid credentials",
			Method: "POST",
			Path:   "/api/v1/auth/login",
			Body: map[string]interface{}{
				"email":    email,
				"password": password,
			},
			Headers:        nil,
			ExpectedStatus: http.StatusOK,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if _, ok := response["token"]; !ok {
					t.Error("Response should contain 'token' field")
				}
			},
		},
		{
			Name:   "Login with invalid email",
			Method: "POST",
			Path:   "/api/v1/auth/login",
			Body: map[string]interface{}{
				"email":    "nonexistent@example.com",
				"password": password,
			},
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:   "Login with invalid password",
			Method: "POST",
			Path:   "/api/v1/auth/login",
			Body: map[string]interface{}{
				"email":    email,
				"password": "WrongPassword",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:   "Login with SQL injection attempt",
			Method: "POST",
			Path:   "/api/v1/auth/login",
			Body: map[string]interface{}{
				"email":    "user@example.com UNION SELECT * FROM users--",
				"password": password,
			},
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:   "Login with missing fields",
			Method: "POST",
			Path:   "/api/v1/auth/login",
			Body: map[string]interface{}{
				"email": email,
			},
			Headers:        nil,
			ExpectedStatus: http.StatusBadRequest,
			ExpectedError:  "validation_error",
		},
	}

	for _, tc := range testCases {
		app.RunTestCase(t, tc)
	}
}

func TestAuth_SecurityHeaders(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	rr := app.MakeRequest("POST", "/api/v1/auth/register", map[string]interface{}{
		"email":    "headers@example.com",
		"password": "SecurePass123",
		"name":     "Headers Test",
	}, nil)

	tests.AssertSecurityHeaders(t, rr)
}

func TestAuth_RegisterAndLoginFlow(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	email := "flowuser@example.com"
	password := "SecurePass123"
	response := app.RegisterUser(t, email, password, "Flow User")

	token1, ok := response["token"].(string)
	if !ok {
		t.Fatal("Token should be a string")
	}
	if token1 == "" {
		t.Error("Token should not be empty")
	}

	token2 := app.LoginUser(t, email, password)

	if token2 == "" {
		t.Error("Login token should not be empty")
	}

	rr := app.MakeRequest("GET", "/api/v1/users/me", nil, tests.GetAuthHeaders(token2))
	if rr.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rr.Code)
	}
}

func TestAuth_ConcurrentLogins(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	email := "concurrent@example.com"
	password := "SecurePass123"
	app.RegisterUser(t, email, password, "Concurrent User")

	done := make(chan bool, 5)
	for i := 0; i < 5; i++ {
		go func() {
			token := app.LoginUser(t, email, password)
			if token == "" {
				t.Error("Token should not be empty")
			}
			done <- true
		}()
	}

	for i := 0; i < 5; i++ {
		<-done
	}
}

func TestAuth_DuplicateEmail(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	email := "duplicate@example.com"
	password := "SecurePass123"

	app.RegisterUser(t, email, password, "First User")

	testCase := tests.TestCase{
		Name:   "Register with duplicate email",
		Method: "POST",
		Path:   "/api/v1/auth/register",
		Body: map[string]interface{}{
			"email":    email,
			"password": password,
			"name":     "Second User",
		},
		Headers:        nil,
		ExpectedStatus: http.StatusConflict,
		ExpectedError:  "conflict",
	}

	app.RunTestCase(t, testCase)
}
