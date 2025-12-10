package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab-hiring.cabify.tech/cabify/interviewing/car-pooling-challenge-go/service"
)

func TestStatus(t *testing.T) {
	router := NewController(service.NewCarPool())

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/status", nil)
	router.engine.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
	assert.Equal(t, `{"status":"ok"}`, w.Body.String())
}

func TestAPI(t *testing.T) {
	router := NewController(service.NewCarPool())

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/cars", strings.NewReader(`
	[
		{ "id": 1, "maxSeats": 4 },
		{ "id": 2, "maxSeats": 6 }
	]`))
	req.Header = map[string][]string{"Content-Type": {"application/json"}}
	router.engine.ServeHTTP(w, req)
	assert.Equal(t, 200, w.Code)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/journey", strings.NewReader(`
	{ "id": 1, "passengers": 4 }
	`))
	req.Header = map[string][]string{"Content-Type": {"application/json"}}
	router.engine.ServeHTTP(w, req)
	assert.Equal(t, 200, w.Code)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/locate", strings.NewReader("ID=1"))
	req.Header = map[string][]string{"Content-Type": {"application/x-www-form-urlencoded"}}
	router.engine.ServeHTTP(w, req)
	assert.Equal(t, 200, w.Code)
	assert.Equal(t, `{"id":1,"maxSeats":4,"availableSeats":0}`, string(w.Body.Bytes()))

	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/dropoff", strings.NewReader("ID=1"))
	req.Header = map[string][]string{"Content-Type": {"application/x-www-form-urlencoded"}}
	router.engine.ServeHTTP(w, req)
	assert.Equal(t, 200, w.Code)
}

func TestCars(t *testing.T) {
	t.Run("invalidJSON", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("PUT", "/cars", strings.NewReader(`{ invalid json ]`))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}

		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("duplicatedIDs", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		body := `
		[
			{"id": 1, "maxSeats": 4},
			{"id": 1, "maxSeats": 5}
		]
		`

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("PUT", "/cars", strings.NewReader(body))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}

		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("seatsOutOfRange", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		body := `
		[
			{"id": 1, "maxSeats": 3}
		]
		`

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("PUT", "/cars", strings.NewReader(body))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}

		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("success", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		body := `
		[
			{"id": 1, "maxSeats": 4},
			{"id": 2, "maxSeats": 6}
		]
		`

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("PUT", "/cars", strings.NewReader(body))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}

		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestJourney(t *testing.T) {
	t.Run("invalidJSON", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/journey", strings.NewReader(`{ invalid json ]`))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}

		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("duplicatedID", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		body := `
		{
			"id": 1,
			"passengers": 4
		}
		`
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/journey", strings.NewReader(body))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusAccepted, w.Code)

		w = httptest.NewRecorder()
		req, _ = http.NewRequest("POST", "/journey", strings.NewReader(body))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("invalidPassengers", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		body := `
		{
			"id": 1,
			"passengers": 0
		}
		`

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/journey", strings.NewReader(body))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("noCarAvailableReturns202", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		body := `
		{
			"id": 1,
			"passengers": 4
		}
		`

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/journey", strings.NewReader(body))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusAccepted, w.Code)
	})

	t.Run("carAvailable_returns200", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("PUT", "/cars", strings.NewReader(`
		[
			{ "id": 1, "maxSeats": 4 },
			{ "id": 2, "maxSeats": 6 }
		]`))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		w = httptest.NewRecorder()
		req, _ = http.NewRequest("POST", "/journey", strings.NewReader(`
		{
			"id": 1,
			"passengers": 4
		}`))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestLocate(t *testing.T) {
	t.Run("invalidForm_missingID", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		w := httptest.NewRecorder()

		req, _ := http.NewRequest("POST", "/locate", strings.NewReader(""))
		req.Header = map[string][]string{"Content-Type": {"application/x-www-form-urlencoded"}}

		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("journeyNotFound", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		w := httptest.NewRecorder()

		req, _ := http.NewRequest("POST", "/locate", strings.NewReader("ID=1"))
		req.Header = map[string][]string{"Content-Type": {"application/x-www-form-urlencoded"}}

		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("journeyPendingNoCarAssignedReturns204", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/journey", strings.NewReader(`
		{
			"id": 1,
			"passengers": 4
		}`))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusAccepted, w.Code)

		w = httptest.NewRecorder()
		req, _ = http.NewRequest("POST", "/locate", strings.NewReader("ID=1"))
		req.Header = map[string][]string{"Content-Type": {"application/x-www-form-urlencoded"}}
		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
	})

	t.Run("journeyWithAssignedCar_returns200", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("PUT", "/cars", strings.NewReader(`
		[
			{ "id": 1, "maxSeats": 4 },
			{ "id": 2, "maxSeats": 6 }
		]`))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		w = httptest.NewRecorder()
		req, _ = http.NewRequest("POST", "/journey", strings.NewReader(`
		{
			"id": 1,
			"passengers": 4
		}`))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		w = httptest.NewRecorder()
		req, _ = http.NewRequest("POST", "/locate", strings.NewReader("ID=1"))
		req.Header = map[string][]string{"Content-Type": {"application/x-www-form-urlencoded"}}
		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, `{"id":1,"maxSeats":4,"availableSeats":0}`, w.Body.String())
	})
}

func TestDropoff(t *testing.T) {
	t.Run("invalidForm", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/dropoff", strings.NewReader("ID=foo"))
		req.Header = map[string][]string{"Content-Type": {"application/x-www-form-urlencoded"}}

		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("journeyNotFound", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/dropoff", strings.NewReader("ID=1"))
		req.Header = map[string][]string{"Content-Type": {"application/x-www-form-urlencoded"}}

		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("pendingJourneyReturns204", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/journey", strings.NewReader(`
		{
			"id": 1,
			"passengers": 4
		}`))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusAccepted, w.Code)

		w = httptest.NewRecorder()
		req, _ = http.NewRequest("POST", "/dropoff", strings.NewReader("ID=1"))
		req.Header = map[string][]string{"Content-Type": {"application/x-www-form-urlencoded"}}
		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
	})

	t.Run("assignedJourney_returns200", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("PUT", "/cars", strings.NewReader(`
		[
			{ "id": 1, "maxSeats": 4 }
		]`))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		w = httptest.NewRecorder()
		req, _ = http.NewRequest("POST", "/journey", strings.NewReader(`
		{
			"id": 1,
			"passengers": 4
		}`))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		w = httptest.NewRecorder()
		req, _ = http.NewRequest("POST", "/dropoff", strings.NewReader("ID=1"))
		req.Header = map[string][]string{"Content-Type": {"application/x-www-form-urlencoded"}}
		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("dropoffReassignsPendingJourney", func(t *testing.T) {
		router := NewController(service.NewCarPool())

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("PUT", "/cars", strings.NewReader(`
		[
			{ "id": 1, "maxSeats": 4 }
		]`))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		w = httptest.NewRecorder()
		req, _ = http.NewRequest("POST", "/journey", strings.NewReader(`
		{
			"id": 1,
			"passengers": 4
		}`))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		w = httptest.NewRecorder()
		req, _ = http.NewRequest("POST", "/journey", strings.NewReader(`
		{
			"id": 2,
			"passengers": 4
		}`))
		req.Header = map[string][]string{"Content-Type": {"application/json"}}
		router.engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusAccepted, w.Code)

		w = httptest.NewRecorder()
		req, _ = http.NewRequest("POST", "/dropoff", strings.NewReader("ID=1"))
		req.Header = map[string][]string{"Content-Type": {"application/x-www-form-urlencoded"}}
		router.engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		w = httptest.NewRecorder()
		req, _ = http.NewRequest("POST", "/locate", strings.NewReader("ID=2"))
		req.Header = map[string][]string{"Content-Type": {"application/x-www-form-urlencoded"}}
		router.engine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, `{"id":1,"maxSeats":4,"availableSeats":0}`, w.Body.String())
	})
}
