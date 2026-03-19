package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		want    int
		request string
	}{
		{want: 0, request: "/cafe?city=moscow&count=0"},
		{want: 1, request: "/cafe?city=moscow&count=1"},
		{want: 2, request: "/cafe?city=moscow&count=2"},
		{want: min(100, len(cafeList["moscow"])), request: "/cafe?city=moscow&count=100"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		strSplit := strings.Split(response.Body.String(), ",")
		result := len(strSplit)
		for _, value := range strSplit {
			if value == "" {
				result -= 1
			}
		}

		assert.Equal(t, v.want, result)
		require.Equal(t, http.StatusOK, response.Code)
	}

}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request   string
		wantCount int
		search    string
	}{
		{"/cafe?city=moscow&search=", 0, "фасоль"},
		{"/cafe?city=moscow&search=", 2, "кофе"},
		{"/cafe?city=moscow&search=", 1, "вилка"},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request+v.search, nil)
		handler.ServeHTTP(response, req)

		strSplit := strings.Split(response.Body.String(), ",")
		for _, name := range strSplit {
			nameLower := strings.ToLower(name)
			if checkSearch := strings.Contains(nameLower, v.search); checkSearch {
				count := len(strSplit)
				assert.Equal(t, v.wantCount, count)
				require.Equal(t, http.StatusOK, response.Code)
			} else {
				count := 0
				assert.Equal(t, v.wantCount, count)
				require.Equal(t, http.StatusOK, response.Code)
			}
		}
	}
}
