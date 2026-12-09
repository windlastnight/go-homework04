package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"homework04/project/app"
	"homework04/project/models"
)

const testJWTSecret = "integration-test-secret"

type apiEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func newTestAPI(t *testing.T) (*gorm.DB, *gin.Engine) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "integration.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get test database connection: %v", err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	if err := db.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{}); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	return db, app.NewRouter(db, []byte(testJWTSecret))
}

func requestAPI(router *gin.Engine, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}

func requireResponse(t *testing.T, recorder *httptest.ResponseRecorder, status int) apiEnvelope {
	t.Helper()
	if recorder.Code != status {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, status, recorder.Body.String())
	}

	var response apiEnvelope
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, recorder.Body.String())
	}
	if response.Code != status {
		t.Errorf("response code = %d, want %d", response.Code, status)
	}
	return response
}

func decodeData(t *testing.T, data json.RawMessage, target interface{}) {
	t.Helper()
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("decode response data: %v; data: %s", err, data)
	}
}

func TestAllAPIEndpointsIntegration(t *testing.T) {
	db, router := newTestAPI(t)

	t.Run("health", func(t *testing.T) {
		response := requireResponse(t, requestAPI(router, http.MethodGet, "/health", "", ""), http.StatusOK)
		var data struct {
			Status string `json:"status"`
		}
		decodeData(t, response.Data, &data)
		if data.Status != "ok" {
			t.Errorf("health status = %q, want %q", data.Status, "ok")
		}
	})

	t.Run("register", func(t *testing.T) {
		response := requireResponse(t, requestAPI(router, http.MethodPost, "/api/v1/users/register",
			`{"username":"integration-user","email":"integration@example.com","password":"password123"}`, ""),
			http.StatusOK)
		var user models.UserResponse
		decodeData(t, response.Data, &user)
		if user.ID == 0 || user.Username != "integration-user" {
			t.Errorf("registered user = %+v, want a persisted integration user", user)
		}

		requireResponse(t, requestAPI(router, http.MethodPost, "/api/v1/users/register",
			`{"username":"integration-user","email":"integration@example.com","password":"password123"}`, ""),
			http.StatusConflict)
		requireResponse(t, requestAPI(router, http.MethodPost, "/api/v1/users/register",
			`{"username":"x","email":"bad-email","password":"1"}`, ""),
			http.StatusUnprocessableEntity)
	})

	var token string
	t.Run("login", func(t *testing.T) {
		response := requireResponse(t, requestAPI(router, http.MethodPost, "/api/v1/users/login",
			`{"username":"integration-user","password":"password123"}`, ""), http.StatusOK)
		var data struct {
			Token string `json:"token"`
		}
		decodeData(t, response.Data, &data)
		if data.Token == "" {
			t.Fatal("login response did not contain a token")
		}
		token = data.Token

		requireResponse(t, requestAPI(router, http.MethodPost, "/api/v1/users/login",
			`{"username":"integration-user","password":"wrong-password"}`, ""), http.StatusUnauthorized)
	})

	t.Run("user profile", func(t *testing.T) {
		response := requireResponse(t, requestAPI(router, http.MethodGet, "/api/v1/users/me", "", token), http.StatusOK)
		var user models.UserResponse
		decodeData(t, response.Data, &user)
		if user.Email != "integration@example.com" {
			t.Errorf("profile email = %q, want integration@example.com", user.Email)
		}

		response = requireResponse(t, requestAPI(router, http.MethodPut, "/api/v1/users/me",
			`{"email":"updated@example.com"}`, token), http.StatusOK)
		decodeData(t, response.Data, &user)
		if user.Email != "updated@example.com" {
			t.Errorf("updated profile email = %q, want updated@example.com", user.Email)
		}
	})

	var postID uint
	t.Run("posts", func(t *testing.T) {
		response := requireResponse(t, requestAPI(router, http.MethodPost, "/api/v1/posts/create",
			`{"title":"integration post","content":"original content"}`, token), http.StatusOK)
		var post models.PostResponse
		decodeData(t, response.Data, &post)
		if post.ID == 0 {
			t.Fatal("created post has no ID")
		}
		postID = post.ID

		response = requireResponse(t, requestAPI(router, http.MethodGet,
			fmt.Sprintf("/api/v1/posts/%d", postID), "", ""), http.StatusOK)
		decodeData(t, response.Data, &post)
		if post.Title != "integration post" {
			t.Errorf("post title = %q, want integration post", post.Title)
		}

		response = requireResponse(t, requestAPI(router, http.MethodGet,
			"/api/v1/posts/list?page=1&size=10", "", ""), http.StatusOK)
		var postList models.PostListResponse
		decodeData(t, response.Data, &postList)
		if postList.Total != 1 || len(postList.Posts) != 1 {
			t.Errorf("post list = total %d, %d posts; want 1, 1", postList.Total, len(postList.Posts))
		}

		updateBody := fmt.Sprintf(`{"post_id":%d,"title":"updated post","content":"updated content"}`, postID)
		response = requireResponse(t, requestAPI(router, http.MethodPut, "/api/v1/posts", updateBody, token), http.StatusOK)
		decodeData(t, response.Data, &post)
		if post.Title != "updated post" || post.Content != "updated content" {
			t.Errorf("updated post = %+v", post)
		}
	})

	t.Run("comments", func(t *testing.T) {
		commentBody := fmt.Sprintf(`{"post_id":%d,"content":"integration comment"}`, postID)
		requireResponse(t, requestAPI(router, http.MethodPost, "/api/v1/comments/create", commentBody, token), http.StatusOK)

		response := requireResponse(t, requestAPI(router, http.MethodGet,
			fmt.Sprintf("/api/v1/comments/%d", postID), "", ""), http.StatusOK)
		var comments []models.Comment
		decodeData(t, response.Data, &comments)
		if len(comments) != 1 || comments[0].Content != "integration comment" {
			t.Errorf("comments = %+v, want one integration comment", comments)
		}
	})

	t.Run("delete post and comments", func(t *testing.T) {
		requireResponse(t, requestAPI(router, http.MethodDelete,
			fmt.Sprintf("/api/v1/posts/%d", postID), "", token), http.StatusOK)

		var postCount, commentCount int64
		if err := db.Model(&models.Post{}).Count(&postCount).Error; err != nil {
			t.Fatalf("count posts: %v", err)
		}
		if err := db.Model(&models.Comment{}).Count(&commentCount).Error; err != nil {
			t.Fatalf("count comments: %v", err)
		}
		if postCount != 0 || commentCount != 0 {
			t.Errorf("remaining posts/comments = %d/%d, want 0/0", postCount, commentCount)
		}

		requireResponse(t, requestAPI(router, http.MethodGet,
			fmt.Sprintf("/api/v1/posts/%d", postID), "", ""), http.StatusNotFound)
		response := requireResponse(t, requestAPI(router, http.MethodGet,
			fmt.Sprintf("/api/v1/comments/%d", postID), "", ""), http.StatusOK)
		var comments []models.Comment
		decodeData(t, response.Data, &comments)
		if len(comments) != 0 {
			t.Errorf("comments after deleting post = %+v, want empty", comments)
		}
	})
}

func TestProtectedEndpointsRequireAuthentication(t *testing.T) {
	_, router := newTestAPI(t)

	tests := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/v1/users/me", ""},
		{http.MethodPut, "/api/v1/users/me", `{"email":"new@example.com"}`},
		{http.MethodPost, "/api/v1/posts/create", `{"title":"post","content":"content"}`},
		{http.MethodPut, "/api/v1/posts", `{"post_id":1,"title":"post","content":"content"}`},
		{http.MethodDelete, "/api/v1/posts/1", ""},
		{http.MethodPost, "/api/v1/comments/create", `{"post_id":1,"content":"comment"}`},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			requireResponse(t, requestAPI(router, tt.method, tt.path, tt.body, ""), http.StatusUnauthorized)
		})
	}
}

func TestRequestBodyUsesJSON(t *testing.T) {
	_, router := newTestAPI(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users/register", bytes.NewBufferString("not-json"))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	requireResponse(t, recorder, http.StatusUnprocessableEntity)
}
