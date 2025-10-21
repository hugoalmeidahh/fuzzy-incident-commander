package modules

import (
	"net/http"
	"testing"

	"incident-commander/tests"
)

func TestAccount_GetAll(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:           "Get all accounts with valid token",
			Method:         "GET",
			Path:           "/api/v1/accounts",
			Body:           nil,
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusOK,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if _, ok := response["accounts"]; !ok {
					t.Error("Response should contain 'accounts' field")
				}
			},
		},
		{
			Name:           "Get all accounts without token",
			Method:         "GET",
			Path:           "/api/v1/accounts",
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

func TestAccount_GetByID(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	rr := app.MakeRequest("GET", "/api/v1/accounts", nil, tests.GetAuthHeaders(token))
	response := tests.AssertSuccessResponse(t, rr, http.StatusOK)
	accounts := response["accounts"].([]interface{})
	if len(accounts) == 0 {
		t.Fatal("User should have at least one account")
	}
	firstAccount := accounts[0].(map[string]interface{})
	accountID := int64(firstAccount["id"].(float64))

	testCases := []tests.TestCase{
		{
			Name:           "Get account by ID with valid token",
			Method:         "GET",
			Path:           "/api/v1/accounts/1", // Assumindo que a primeira conta tem ID 1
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
			Name:           "Get account by ID without token",
			Method:         "GET",
			Path:           "/api/v1/accounts/1",
			Body:           nil,
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:           "Get account by non-existent ID",
			Method:         "GET",
			Path:           "/api/v1/accounts/99999",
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

func TestAccount_Update(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:   "Update account with valid data",
			Method: "PATCH",
			Path:   "/api/v1/accounts/1",
			Body: map[string]interface{}{
				"name": "Updated Account Name",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusOK,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if response["name"] != "Updated Account Name" {
					t.Errorf("Expected name 'Updated Account Name', got %s", response["name"])
				}
			},
		},
		{
			Name:   "Update account without token",
			Method: "PATCH",
			Path:   "/api/v1/accounts/1",
			Body: map[string]interface{}{
				"name": "Updated Account Name",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:   "Update account with XSS attempt",
			Method: "PATCH",
			Path:   "/api/v1/accounts/1",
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

func TestAccount_Delete(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:           "Delete account with valid token",
			Method:         "DELETE",
			Path:           "/api/v1/accounts/1",
			Body:           nil,
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusNoContent,
		},
		{
			Name:           "Delete account without token",
			Method:         "DELETE",
			Path:           "/api/v1/accounts/1",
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

func TestAccount_AddMember(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	token2, _ := app.CreateTestUser(t)

	rr := app.MakeRequest("GET", "/api/v1/users/me", nil, tests.GetAuthHeaders(token2))
	response := tests.AssertSuccessResponse(t, rr, http.StatusOK)
	userID := int64(response["id"].(float64))

	testCases := []tests.TestCase{
		{
			Name:   "Add member with valid data",
			Method: "POST",
			Path:   "/api/v1/accounts/1/members",
			Body: map[string]interface{}{
				"user_id": userID,
				"role":    "member",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusCreated,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if _, ok := response["id"]; !ok {
					t.Error("Response should contain 'id' field")
				}
			},
		},
		{
			Name:   "Add member without token",
			Method: "POST",
			Path:   "/api/v1/accounts/1/members",
			Body: map[string]interface{}{
				"user_id": userID,
				"role":    "member",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:   "Add member with invalid role",
			Method: "POST",
			Path:   "/api/v1/accounts/1/members",
			Body: map[string]interface{}{
				"user_id": userID,
				"role":    "invalid_role",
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

func TestAccount_GetMembers(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:           "Get members with valid token",
			Method:         "GET",
			Path:           "/api/v1/accounts/1/members",
			Body:           nil,
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusOK,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if _, ok := response["members"]; !ok {
					t.Error("Response should contain 'members' field")
				}
			},
		},
		{
			Name:           "Get members without token",
			Method:         "GET",
			Path:           "/api/v1/accounts/1/members",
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

func TestAccount_UpdateMemberRole(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:   "Update member role with valid data",
			Method: "PATCH",
			Path:   "/api/v1/accounts/1/members/1",
			Body: map[string]interface{}{
				"role": "admin",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusOK,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if response["role"] != "admin" {
					t.Errorf("Expected role 'admin', got %s", response["role"])
				}
			},
		},
		{
			Name:   "Update member role without token",
			Method: "PATCH",
			Path:   "/api/v1/accounts/1/members/1",
			Body: map[string]interface{}{
				"role": "admin",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:   "Update member role with invalid role",
			Method: "PATCH",
			Path:   "/api/v1/accounts/1/members/1",
			Body: map[string]interface{}{
				"role": "invalid_role",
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

func TestAccount_RemoveMember(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:           "Remove member with valid token",
			Method:         "DELETE",
			Path:           "/api/v1/accounts/1/members/1",
			Body:           nil,
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusNoContent,
		},
		{
			Name:           "Remove member without token",
			Method:         "DELETE",
			Path:           "/api/v1/accounts/1/members/1",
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

func TestAccount_SecurityHeaders(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	rr := app.MakeRequest("GET", "/api/v1/accounts", nil, tests.GetAuthHeaders(token))
	tests.AssertSecurityHeaders(t, rr)
}
