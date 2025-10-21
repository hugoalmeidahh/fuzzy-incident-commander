package modules

import (
	"net/http"
	"testing"

	"incident-commander/tests"
)

func TestUser_GetMe(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, email := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:           "Get current user with valid token",
			Method:         "GET",
			Path:           "/api/v1/users/me",
			Body:           nil,
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusOK,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if _, ok := response["id"]; !ok {
					t.Error("Response should contain 'id' field")
				}
				if _, ok := response["email"]; !ok {
					t.Error("Response should contain 'email' field")
				}
				if _, ok := response["name"]; !ok {
					t.Error("Response should contain 'name' field")
				}

				if response["email"] != email {
					t.Errorf("Expected email %s, got %s", email, response["email"])
				}
			},
		},
		{
			Name:           "Get current user without token",
			Method:         "GET",
			Path:           "/api/v1/users/me",
			Body:           nil,
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:           "Get current user with invalid token",
			Method:         "GET",
			Path:           "/api/v1/users/me",
			Body:           nil,
			Headers:        tests.GetAuthHeaders("invalid-token"),
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
	}

	for _, tc := range testCases {
		app.RunTestCase(t, tc)
	}
}

func TestUser_GetAll(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:           "Get all users with valid token",
			Method:         "GET",
			Path:           "/api/v1/users",
			Body:           nil,
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusOK,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if _, ok := response["users"]; !ok {
					t.Error("Response should contain 'users' field")
				}
			},
		},
		{
			Name:           "Get all users without token",
			Method:         "GET",
			Path:           "/api/v1/users",
			Body:           nil,
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
	}

	for _, tc := range testCases {
		app.RunTestCase(t, tc)
	}
}

func TestUser_GetByID(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	rr := app.MakeRequest("GET", "/api/v1/users/me", nil, tests.GetAuthHeaders(token))
	response := tests.AssertSuccessResponse(t, rr, http.StatusOK)
	userID := int64(response["id"].(float64))

	testCases := []tests.TestCase{
		{
			Name:           "Get user by ID with valid token",
			Method:         "GET",
			Path:           "/api/v1/users/1", // Assumindo que o primeiro usuário tem ID 1
			Body:           nil,
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusOK,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if _, ok := response["id"]; !ok {
					t.Error("Response should contain 'id' field")
				}
			},
		},
		{
			Name:           "Get user by ID without token",
			Method:         "GET",
			Path:           "/api/v1/users/1",
			Body:           nil,
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:           "Get user by non-existent ID",
			Method:         "GET",
			Path:           "/api/v1/users/99999",
			Body:           nil,
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusNotFound,
			ExpectedError:  "not_found",
		},
	}

	for _, tc := range testCases {
		app.RunTestCase(t, tc)
	}
}

func TestUser_Update(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:   "Update user with valid data",
			Method: "PATCH",
			Path:   "/api/v1/users/me",
			Body: map[string]interface{}{
				"name": "Updated Name",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusOK,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if response["name"] != "Updated Name" {
					t.Errorf("Expected name 'Updated Name', got %s", response["name"])
				}
			},
		},
		{
			Name:   "Update user without token",
			Method: "PATCH",
			Path:   "/api/v1/users/me",
			Body: map[string]interface{}{
				"name": "Updated Name",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:   "Update user with XSS attempt",
			Method: "PATCH",
			Path:   "/api/v1/users/me",
			Body: map[string]interface{}{
				"name": "<script>alert('XSS')</script>",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusBadRequest,
			ExpectedError:  "validation_error",
		},
	}

	for _, tc := range testCases {
		app.RunTestCase(t, tc)
	}
}

func TestUser_Delete(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:           "Delete user with valid token",
			Method:         "DELETE",
			Path:           "/api/v1/users/me",
			Body:           nil,
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusNoContent,
		},
		{
			Name:           "Delete user without token",
			Method:         "DELETE",
			Path:           "/api/v1/users/me",
			Body:           nil,
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
	}

	for _, tc := range testCases {
		app.RunTestCase(t, tc)
	}
}

func TestUser_SecurityHeaders(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	rr := app.MakeRequest("GET", "/api/v1/users/me", nil, tests.GetAuthHeaders(token))
	tests.AssertSecurityHeaders(t, rr)
}

func TestUser_Authorization(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token1, _ := app.CreateTestUser(t)
	token2, _ := app.CreateTestUser(t)

	rr := app.MakeRequest("GET", "/api/v1/users/me", nil, tests.GetAuthHeaders(token1))
	response1 := tests.AssertSuccessResponse(t, rr, http.StatusOK)
	user1ID := int64(response1["id"].(float64))

	rr = app.MakeRequest("GET", "/api/v1/users/me", nil, tests.GetAuthHeaders(token2))
	response2 := tests.AssertSuccessResponse(t, rr, http.StatusOK)
	user2ID := int64(response2["id"].(float64))

	if user1ID == user2ID {
		t.Error("Users should have different IDs")
	}
}
