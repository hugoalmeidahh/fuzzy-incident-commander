package modules

import (
	"net/http"
	"testing"

	"incident-commander/tests"
)

func TestComment_Create(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	incidentResponse := app.CreateIncident(t, token, "Test Incident", "Description", "high")
	incidentID := int64(incidentResponse["id"].(float64))

	testCases := []tests.TestCase{
		{
			Name:   "Create comment with valid data",
			Method: "POST",
			Path:   "/api/v1/incidents/1/comments",
			Body: map[string]interface{}{
				"content": "This is a test comment",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusCreated,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if _, ok := response["id"]; !ok {
					t.Error("Response should contain 'id' field")
				}
				if response["content"] != "This is a test comment" {
					t.Errorf("Expected content 'This is a test comment', got %s", response["content"])
				}
			},
		},
		{
			Name:   "Create comment without token",
			Method: "POST",
			Path:   "/api/v1/incidents/1/comments",
			Body: map[string]interface{}{
				"content": "This is a test comment",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:   "Create comment with XSS attempt",
			Method: "POST",
			Path:   "/api/v1/incidents/1/comments",
			Body: map[string]interface{}{
				"content": "<script>alert('XSS')</script>",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusBadRequest,
			ExpectedError:  "validation_error",
		},
		{
			Name:   "Create comment with missing content",
			Method: "POST",
			Path:   "/api/v1/incidents/1/comments",
			Body: map[string]interface{}{
				"content": "",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusBadRequest,
			ExpectedError:  "validation_error",
		},
		{
			Name:   "Create comment on non-existent incident",
			Method: "POST",
			Path:   "/api/v1/incidents/99999/comments",
			Body: map[string]interface{}{
				"content": "This is a test comment",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusNotFound,
			ExpectedError:  "not_found",
		},
	}

	for _, tc := range testCases {
		app.RunTestCase(t, tc)
	}
}

func TestComment_GetAll(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	incidentResponse := app.CreateIncident(t, token, "Test Incident", "Description", "high")
	incidentID := int64(incidentResponse["id"].(float64))

	app.CreateComment(t, token, incidentID, "Test comment")

	testCases := []tests.TestCase{
		{
			Name:           "Get all comments with valid token",
			Method:         "GET",
			Path:           "/api/v1/incidents/1/comments",
			Body:           nil,
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusOK,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if _, ok := response["comments"]; !ok {
					t.Error("Response should contain 'comments' field")
				}
			},
		},
		{
			Name:           "Get all comments without token",
			Method:         "GET",
			Path:           "/api/v1/incidents/1/comments",
			Body:           nil,
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:           "Get comments for non-existent incident",
			Method:         "GET",
			Path:           "/api/v1/incidents/99999/comments",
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

func TestComment_GetByID(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	incidentResponse := app.CreateIncident(t, token, "Test Incident", "Description", "high")
	incidentID := int64(incidentResponse["id"].(float64))

	commentResponse := app.CreateComment(t, token, incidentID, "Test comment")
	commentID := int64(commentResponse["id"].(float64))

	testCases := []tests.TestCase{
		{
			Name:           "Get comment by ID with valid token",
			Method:         "GET",
			Path:           "/api/v1/incidents/1/comments/1",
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
			Name:           "Get comment by ID without token",
			Method:         "GET",
			Path:           "/api/v1/incidents/1/comments/1",
			Body:           nil,
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:           "Get comment by non-existent ID",
			Method:         "GET",
			Path:           "/api/v1/incidents/1/comments/99999",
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

func TestComment_Update(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	incidentResponse := app.CreateIncident(t, token, "Test Incident", "Description", "high")
	incidentID := int64(incidentResponse["id"].(float64))

	app.CreateComment(t, token, incidentID, "Test comment")

	testCases := []tests.TestCase{
		{
			Name:   "Update comment with valid data",
			Method: "PATCH",
			Path:   "/api/v1/incidents/1/comments/1",
			Body: map[string]interface{}{
				"content": "Updated comment content",
			},
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusOK,
			ValidateFunc: func(t *testing.T, response map[string]interface{}) {
				if response["content"] != "Updated comment content" {
					t.Errorf("Expected content 'Updated comment content', got %s", response["content"])
				}
			},
		},
		{
			Name:   "Update comment without token",
			Method: "PATCH",
			Path:   "/api/v1/incidents/1/comments/1",
			Body: map[string]interface{}{
				"content": "Updated comment content",
			},
			Headers:        nil,
			ExpectedStatus: http.StatusUnauthorized,
			ExpectedError:  "unauthorized",
		},
		{
			Name:   "Update comment with XSS attempt",
			Method: "PATCH",
			Path:   "/api/v1/incidents/1/comments/1",
			Body: map[string]interface{}{
				"content": "<script>alert('XSS')</script>",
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

func TestComment_Delete(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	incidentResponse := app.CreateIncident(t, token, "Test Incident", "Description", "high")
	incidentID := int64(incidentResponse["id"].(float64))

	app.CreateComment(t, token, incidentID, "Test comment")

	testCases := []tests.TestCase{
		{
			Name:           "Delete comment with valid token",
			Method:         "DELETE",
			Path:           "/api/v1/incidents/1/comments/1",
			Body:           nil,
			Headers:        tests.GetAuthHeaders(token),
			ExpectedStatus: http.StatusNoContent,
		},
		{
			Name:           "Delete comment without token",
			Method:         "DELETE",
			Path:           "/api/v1/incidents/1/comments/1",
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

func TestComment_SecurityHeaders(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	incidentResponse := app.CreateIncident(t, token, "Test Incident", "Description", "high")
	incidentID := int64(incidentResponse["id"].(float64))

	rr := app.MakeRequest("GET", "/api/v1/incidents/1/comments", nil, tests.GetAuthHeaders(token))
	tests.AssertSecurityHeaders(t, rr)
}

func TestComment_CRUD_Flow(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	incidentResponse := app.CreateIncident(t, token, "Test Incident", "Description", "high")
	incidentID := int64(incidentResponse["id"].(float64))

	createResponse := app.CreateComment(t, token, incidentID, "Flow test comment")
	commentID := int64(createResponse["id"].(float64))

	rr := app.MakeRequest("GET", "/api/v1/incidents/1/comments", nil, tests.GetAuthHeaders(token))
	response := tests.AssertSuccessResponse(t, rr, http.StatusOK)
	comments := response["comments"].([]interface{})
	if len(comments) == 0 {
		t.Error("Should have at least one comment")
	}

	updateResponse := tests.TestCase{
		Name:   "Update comment in flow",
		Method: "PATCH",
		Path:   "/api/v1/incidents/1/comments/1",
		Body: map[string]interface{}{
			"content": "Updated flow test comment",
		},
		Headers:        tests.GetAuthHeaders(token),
		ExpectedStatus: http.StatusOK,
	}
	app.RunTestCase(t, updateResponse)

	deleteResponse := tests.TestCase{
		Name:           "Delete comment in flow",
		Method:         "DELETE",
		Path:           "/api/v1/incidents/1/comments/1",
		Body:           nil,
		Headers:        tests.GetAuthHeaders(token),
		ExpectedStatus: http.StatusNoContent,
	}
	app.RunTestCase(t, deleteResponse)
}

func TestComment_MultipleComments(t *testing.T) {
	app := tests.SetupTestApp(t)
	defer app.Cleanup()

	token, _ := app.CreateTestUser(t)

	incidentResponse := app.CreateIncident(t, token, "Test Incident", "Description", "high")
	incidentID := int64(incidentResponse["id"].(float64))

	for i := 1; i <= 5; i++ {
		app.CreateComment(t, token, incidentID, "Comment "+string(rune(i)))
	}

	rr := app.MakeRequest("GET", "/api/v1/incidents/1/comments", nil, tests.GetAuthHeaders(token))
	response := tests.AssertSuccessResponse(t, rr, http.StatusOK)
	comments := response["comments"].([]interface{})

	if len(comments) < 5 {
		t.Errorf("Expected at least 5 comments, got %d", len(comments))
	}
}
