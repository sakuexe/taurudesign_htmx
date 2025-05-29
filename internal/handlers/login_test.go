package handlers_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sakuexe/taurudesign/internal/handlers"
	"github.com/sakuexe/taurudesign/internal/httperrors"
)

func TestEmptyLogin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(httperrors.ErrorHandler(handlers.LoginHandler)))
	defer server.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	defer writer.Close()

	req, err := http.NewRequest(http.MethodPost, server.URL, body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("expected status code of 422, got %d", resp.StatusCode)
	}
}
