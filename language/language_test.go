package language

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type stubGoodStorage struct{}

func (stubGoodStorage) SaveLanguage(language) error {
	return nil
}

func TestSaveLanguageHandler(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	body := bytes.NewBufferString(`{
		"name":"Go",
		"imageUrl":"http://go.png"
		}`)
	req := httptest.NewRequest(http.MethodPost, "/laguages", body)
	c.Request = req

	handler := NewHandler(stubGoodStorage{})
	handler.SaveLanguage(c)

	if w.Result().StatusCode != http.StatusOK {
		t.Errorf("")
	}
}
