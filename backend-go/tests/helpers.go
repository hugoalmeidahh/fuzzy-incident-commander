package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type TestApp struct {
	router  *chi.Mux
	db      *sqlx.DB
	cleanup func()
	baseURL string
}

func SetupTestApp(t *testing.T) *TestApp {
	return &TestApp{
		router: nil, // Será nil para testes E2E reais
		db:     nil, // Não temos acesso direto ao DB em testes E2E
		cleanup: func() {
		},
		baseURL: "http://localhost:8080",
	}
}

func (ta *TestApp) Cleanup() {
	if ta.cleanup != nil {
		ta.cleanup()
	}
}

func (ta *TestApp) MakeRequest(method, path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	var reqBody []byte
	if body != nil {
		var err error
		reqBody, err = json.Marshal(body)
		if err != nil {
			panic(fmt.Sprintf("Failed to marshal request body: %v", err))
		}
	}

	fullURL := ta.baseURL + path
	req, err := http.NewRequest(method, fullURL, bytes.NewBuffer(reqBody))
	if err != nil {
		panic(fmt.Sprintf("Failed to create request: %v", err))
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(fmt.Sprintf("Failed to execute request: %v", err))
	}
	defer resp.Body.Close()

	respBody := &bytes.Buffer{}
	_, err = respBody.ReadFrom(resp.Body)
	if err != nil {
		panic(fmt.Sprintf("Failed to read response body: %v", err))
	}

	rr := httptest.NewRecorder()
	rr.Code = resp.StatusCode
	rr.HeaderMap = resp.Header
	rr.Body = respBody

	return rr
}

func AssertJSONResponse(t *testing.T, rr *httptest.ResponseRecorder, expectedStatus int) map[string]interface{} {
	assert.Equal(t, expectedStatus, rr.Code, "Expected status %d, got %d", expectedStatus, rr.Code)
	assert.Equal(t, "application/json", rr.Header().Get("Content-Type"))

	var response map[string]interface{}
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err, "Failed to unmarshal response: %s", rr.Body.String())

	return response
}

func AssertErrorResponse(t *testing.T, rr *httptest.ResponseRecorder, expectedStatus int, expectedError string) {
	response := AssertJSONResponse(t, rr, expectedStatus)

	assert.Contains(t, response, "error", "Response should contain 'error' field")
	assert.Contains(t, response, "message", "Response should contain 'message' field")

	if expectedError != "" {
		assert.Equal(t, expectedError, response["error"], "Expected error '%s', got '%s'", expectedError, response["error"])
	}
}

func AssertSuccessResponse(t *testing.T, rr *httptest.ResponseRecorder, expectedStatus int) map[string]interface{} {
	return AssertJSONResponse(t, rr, expectedStatus)
}

func (ta *TestApp) RegisterUser(t *testing.T, email, password, name string) map[string]interface{} {
	reqBody := map[string]interface{}{
		"email":    email,
		"password": password,
		"name":     name,
	}

	rr := ta.MakeRequest("POST", "/api/v1/auth/register", reqBody, nil)
	response := AssertSuccessResponse(t, rr, http.StatusCreated)

	assert.Contains(t, response, "token", "Response should contain 'token' field")
	assert.Contains(t, response, "user", "Response should contain 'user' field")

	return response
}

func (ta *TestApp) LoginUser(t *testing.T, email, password string) string {
	reqBody := map[string]interface{}{
		"email":    email,
		"password": password,
	}

	rr := ta.MakeRequest("POST", "/api/v1/auth/login", reqBody, nil)
	response := AssertSuccessResponse(t, rr, http.StatusOK)

	assert.Contains(t, response, "token", "Response should contain 'token' field")

	token, ok := response["token"].(string)
	require.True(t, ok, "Token should be a string")

	return token
}

func GetAuthHeaders(token string) map[string]string {
	return map[string]string{
		"Authorization": "Bearer " + token,
	}
}

func (ta *TestApp) CreateTestUser(t *testing.T) (string, string) {
	email := fmt.Sprintf("test_%d@example.com", time.Now().UnixNano())
	password := "Test123456"
	name := "Test User"

	ta.RegisterUser(t, email, password, name)

	token := ta.LoginUser(t, email, password)

	return token, email
}

func (ta *TestApp) CreateIncident(t *testing.T, token string, title, description, priority string) map[string]interface{} {
	reqBody := map[string]interface{}{
		"title":       title,
		"description": description,
		"priority":    priority,
	}

	rr := ta.MakeRequest("POST", "/api/v1/incidents", reqBody, GetAuthHeaders(token))
	return AssertSuccessResponse(t, rr, http.StatusCreated)
}

func (ta *TestApp) CreateComment(t *testing.T, token string, incidentID int64, content string) map[string]interface{} {
	reqBody := map[string]interface{}{
		"content": content,
	}

	path := fmt.Sprintf("/api/v1/incidents/%d/comments", incidentID)
	rr := ta.MakeRequest("POST", path, reqBody, GetAuthHeaders(token))
	return AssertSuccessResponse(t, rr, http.StatusCreated)
}

func AssertSecurityHeaders(t *testing.T, rr *httptest.ResponseRecorder) {
	assert.Equal(t, "nosniff", rr.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY", rr.Header().Get("X-Frame-Options"))
	assert.Equal(t, "1; mode=block", rr.Header().Get("X-XSS-Protection"))
	assert.NotEmpty(t, rr.Header().Get("Content-Security-Policy"))
	assert.NotEmpty(t, rr.Header().Get("Strict-Transport-Security"))
}

type TestCase struct {
	Name           string
	Method         string
	Path           string
	Body           interface{}
	Headers        map[string]string
	ExpectedStatus int
	ExpectedError  string
	ValidateFunc   func(*testing.T, map[string]interface{})
}

func (ta *TestApp) RunTestCase(t *testing.T, tc TestCase) {
	t.Run(tc.Name, func(t *testing.T) {
		rr := ta.MakeRequest(tc.Method, tc.Path, tc.Body, tc.Headers)

		if tc.ExpectedError != "" {
			AssertErrorResponse(t, rr, tc.ExpectedStatus, tc.ExpectedError)
		} else {
			response := AssertSuccessResponse(t, rr, tc.ExpectedStatus)
			if tc.ValidateFunc != nil {
				tc.ValidateFunc(t, response)
			}
		}
	})
}
