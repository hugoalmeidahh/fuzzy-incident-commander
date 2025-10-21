package modules

import (
	"net/http"
	"testing"

	"incident-commander/tests"
)

func TestIncident_Create(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:   "Create incident with valid data",
			Method: "POST",
			Path:   "/api/v1/incidents",
			Body: map[string]interface{}{
				"title":       "Test Incident",
				"description": "This is a test incident",
				"priority":    "high",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusCreated,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if _, ok := response["id"]; !ok {
					t.Error("Response should contain 'id' field")
				}
				if response["title"] != "Test Incident" {
					t.Errorf("Expected title 'Test Incident', got %s", response["title"])
				}
				if response["priority"] != "high" {
					t.Errorf("Expected priority 'high', got %s", response["priority"])
				}
			},
		},
		{
			Name:   "Create incident without token",
			Method: "POST",
			Path:   "/api/v1/incidents",
			Body: map[string]interface{}{
				"title":       "Test Incident",
				"description": "This is a test incident",
				"priority":    "high",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:   "Create incident with XSS attempt in title",
			Method: "POST",
			Path:   "/api/v1/incidents",
			Body: map[string]interface{}{
				"title":       "<script>alert('XSS')</script>",
				"description": "This is a test incident",
				"priority":    "high",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusBadRequest,
			ExpectedError:  "validation_error",
		},
		{
			Name:   "Create incident with invalid priority",
			Method: "POST",
			Path:   "/api/v1/incidents",
			Body: map[string]interface{}{
				"title":       "Test Incident",
				"description": "This is a test incident",
				"priority":    "invalid_priority",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusBadRequest,
			ExpectedError:  "validation_error",
		},
		{
			Name:   "Create incident with missing required fields",
			Method: "POST",
			Path:   "/api/v1/incidents",
			Body: map[string]interface{}{
				"description": "This is a test incident",
				"priority":    "high",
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

func TestIncident_GetAll(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:           "Get all incidents with valid token",
			Method:         "GET",
			Path:           "/api/v1/incidents",
			Body:           nil,
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusOK,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if _, ok := response["incidents"]; !ok {
					t.Error("Response should contain 'incidents' field")
				}
			},
		},
		{
			Name:           "Get all incidents without token",
			Method:         "GET",
			Path:           "/api/v1/incidents",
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

func TestIncident_GetByID(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	response := app.CreateIncident(t, token, "Test Incident", "Description", "high")
	incidentID := int64(response["id"].(float64))

	testCases := []tests.TestCase{
		{
			Name:           "Get incident by ID with valid token",
			Method:         "GET",
			Path:           "/api/v1/incidents/1", // Assumindo que o primeiro incidente tem ID 1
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
			Name:           "Get incident by ID without token",
			Method:         "GET",
			Path:           "/api/v1/incidents/1",
			Body:           nil,
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:           "Get incident by non-existent ID",
			Method:         "GET",
			Path:           "/api/v1/incidents/99999",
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

func TestIncident_Update(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:   "Update incident with valid data",
			Method: "PATCH",
			Path:   "/api/v1/incidents/1",
			Body: map[string]interface{}{
				"title":    "Updated Incident Title",
				"priority": "critical",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusOK,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if response["title"] != "Updated Incident Title" {
					t.Errorf("Expected title 'Updated Incident Title', got %s", response["title"])
				}
				if response["priority"] != "critical" {
					t.Errorf("Expected priority 'critical', got %s", response["priority"])
				}
			},
		},
		{
			Name:   "Update incident without token",
			Method: "PATCH",
			Path:   "/api/v1/incidents/1",
			Body: map[string]interface{}{
				"title": "Updated Incident Title",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:   "Update incident with XSS attempt",
			Method: "PATCH",
			Path:   "/api/v1/incidents/1",
			Body: map[string]interface{}{
				"title": "<script>alert('XSS')</script>",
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

func TestIncident_Delete(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:           "Delete incident with valid token",
			Method:         "DELETE",
			Path:           "/api/v1/incidents/1",
			Body:           nil,
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusNoContent,
		},
		{
			Name:           "Delete incident without token",
			Method:         "DELETE",
			Path:           "/api/v1/incidents/1",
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

func TestIncident_UpdateStatus(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	testCases := []tests.TestCase{
		{
			Name:   "Update incident status with valid data",
			Method: "PATCH",
			Path:   "/api/v1/incidents/1/status",
			Body: map[string]interface{}{
				"status": "in_progress",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusOK,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if response["status"] != "in_progress" {
					t.Errorf("Expected status 'in_progress', got %s", response["status"])
				}
			},
		},
		{
			Name:   "Update incident status without token",
			Method: "PATCH",
			Path:   "/api/v1/incidents/1/status",
			Body: map[string]interface{}{
				"status": "in_progress",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:   "Update incident status with invalid status",
			Method: "PATCH",
			Path:   "/api/v1/incidents/1/status",
			Body: map[string]interface{}{
				"status": "invalid_status",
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

func TestIncident_SecurityHeaders(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	rr := app.MakeRequest("GET", "/api/v1/incidents", nil, tests.GetAuthHeaders(token))
	tests.AssertSecurityHeaders(t, rr)
}

func TestIncident_CRUD_Flow(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	createResponse := app.CreateIncident(t, token, "Flow Test Incident", "Description", "high")
	incidentID := int64(createResponse["id"].(float64))

	rr := app.MakeRequest("GET", "/api/v1/incidents", nil, tests.GetAuthHeaders(token))
	response := tests.AssertSuccessResponse(t, rr, http.StatusOK)
	incidents := response["incidents"].([]interface{})
	if len(incidents) == 0 {
		t.Error("Should have at least one incident")
	}

	updateResponse := tests.TestCase{
		Name:   "Update incident in flow",
		Method: "PATCH",
		Path:   "/api/v1/incidents/1",
		Body: map[string]interface{}{
			"title": "Updated Flow Test Incident",
		},
		Headers:        tests.GetAuthHeaders(token),
		ExpectedStatus: http.StatusOK,
	}
	app.RunTestCase(t, updateResponse)

	deleteResponse := tests.TestCase{
		Name:           "Delete incident in flow",
		Method:         "DELETE",
		Path:           "/api/v1/incidents/1",
		Body:           nil,
		Headers:        tests.GetAuthHeaders(token),
		ExpectedStatus: http.StatusNoContent,
	}
	app.RunTestCase(t, deleteResponse)
}
