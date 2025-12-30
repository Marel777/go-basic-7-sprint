package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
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
	// Тест будет работать не корректно при наличии запятой в имени кафе

	handler := http.HandlerFunc(mainHandle)
	const city = "moscow" // Можно указывать любой город в запросах
	maxCount := 100
	if len(cafeList[city]) < 100 {
		maxCount = len(cafeList[city])
	}
	requests := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое количество кафе в ответе
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, maxCount},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(
			"GET",
			"/cafe?city="+city+"&count="+strconv.Itoa(v.count),
			nil)
		handler.ServeHTTP(response, req)
		resultString := strings.TrimSpace(response.Body.String())
		var resultCount int // количество кафе в ответе

		if resultString != "" { // split пустого ответа даёт slice из одной пустой строки
			resultSlice := strings.Split(resultString, ",")
			resultCount = len(resultSlice)
		}
		assert.Equal(t, v.want, resultCount)
		require.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	const city = "moscow"
	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(
			"GET",
			"/cafe?city="+city+"&search="+v.search,
			nil)
		handler.ServeHTTP(response, req)
		resultString := strings.TrimSpace(response.Body.String())
		var resultCount int
		if resultString != "" { // split пустого ответа даёт slice из одной пустой строки
			resultSlice := strings.Split(resultString, ",")
			for _, s := range resultSlice {
				if strings.Contains(strings.ToLower(s), strings.ToLower(v.search)) {
					resultCount += 1
				}
			}
		}
		assert.Equal(t, v.wantCount, resultCount)
		require.Equal(t, http.StatusOK, response.Code)
	}
}
