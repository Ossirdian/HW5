package user

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/go-chi/chi"
)

type usersRepositoryMock struct {
	user           models.User
	err            error
	createUserErr  error
	requestedEmail string
}

func (m *usersRepositoryMock) CreateUser(context.Context, models.User) (int, error) {
	return 0, m.createUserErr
}

func (m *usersRepositoryMock) GetUserByEmail(_ context.Context, email string) (models.User, error) {
	m.requestedEmail = email
	return m.user, m.err
}

func (m *usersRepositoryMock) GetAllUsers(context.Context) ([]models.User, error) {
	return nil, nil
}

func TestGetUserByEmail_Success(t *testing.T) {
	want := models.User{ID: 1, Name: "Alex", Email: "alex@example.com"}
	repository := &usersRepositoryMock{user: want}
	handler := New(slog.Default(), repository)
	recorder := httptest.NewRecorder()

	handler.GetUserByEmail(recorder, requestWithUserEmail(want.Email))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	var got models.User
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got != want {
		t.Fatalf("expected user %+v, got %+v", want, got)
	}
	if repository.requestedEmail != want.Email {
		t.Fatalf("expected email %q, got %q", want.Email, repository.requestedEmail)
	}
}

func TestGetUserByEmail_EmptyEmail(t *testing.T) {
	handler := New(slog.Default(), &usersRepositoryMock{})
	recorder := httptest.NewRecorder()

	handler.GetUserByEmail(recorder, requestWithUserEmail(""))

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", recorder.Code)
	}
}

func TestGetUserByEmail_NotFound(t *testing.T) {
	handler := New(slog.Default(), &usersRepositoryMock{err: storage.ErrNotFound})
	recorder := httptest.NewRecorder()

	handler.GetUserByEmail(recorder, requestWithUserEmail("missing@example.com"))

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", recorder.Code)
	}
}

func TestGetUserByEmail_RepositoryError(t *testing.T) {
	handler := New(slog.Default(), &usersRepositoryMock{err: errors.New("database error")})
	recorder := httptest.NewRecorder()

	handler.GetUserByEmail(recorder, requestWithUserEmail("alex@example.com"))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", recorder.Code)
	}
}

func TestCreateUser_Created(t *testing.T) {
	handler := New(slog.Default(), &usersRepositoryMock{})
	request := httptest.NewRequest(http.MethodPost, "/users",
		strings.NewReader(`{"name":"Vlad","email":"vlad@example.com"}`))
	recorder := httptest.NewRecorder()

	handler.CreateUser(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", recorder.Code)
	}
}

func TestCreateUser_DuplicateEmail(t *testing.T) {
	handler := New(slog.Default(), &usersRepositoryMock{createUserErr: storage.ErrConflict})
	request := httptest.NewRequest(http.MethodPost, "/users",
		strings.NewReader(`{"name":"Vlad","email":"vlad@example.com"}`))
	recorder := httptest.NewRecorder()

	handler.CreateUser(recorder, request)

	if recorder.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d", recorder.Code)
	}
}

func requestWithUserEmail(email string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/users/"+email, nil)
	routeContext := chi.NewRouteContext()
	if email != "" {
		routeContext.URLParams.Add("email", email)
	}
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeContext))
}
