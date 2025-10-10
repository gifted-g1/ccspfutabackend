package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"ccsp-futa-alumni/db"
	"ccsp-futa-alumni/handlers"
)

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	_ = db.Init()
	_ = db.CreateDefaultUser()
	r := gin.New()
	r.POST("/register", handlers.RegisterHandler)
	r.POST("/login", handlers.LoginHandler)
	return r
}

func TestLoginDefaultUser(t *testing.T) {
	r := setupRouter()

	payload := map[string]string{"email": "test@gmail.com", "password": "12345678"}
	b, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/login", bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d body: %s", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if _, ok := resp["access_token"]; !ok {
		t.Fatalf("expected access_token in response")
	}
}
