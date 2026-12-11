package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestSuccessAndPaginatedResponses(t *testing.T) {
	app := fiber.New()
	app.Get("/ok", func(c fiber.Ctx) error {
		return OK(c, fiber.Map{"id": 1}, "Success")
	})
	app.Get("/list", func(c fiber.Ctx) error {
		return Paginated(c, []string{"a", "b"}, NewMeta(1, 10, 21))
	})

	reqOK := httptest.NewRequest(http.MethodGet, "/ok", nil)
	respOK, err := app.Test(reqOK)
	if err != nil {
		t.Fatalf("GET /ok failed: %v", err)
	}
	defer respOK.Body.Close()

	if respOK.StatusCode != http.StatusOK {
		t.Fatalf("GET /ok status = %d, want %d", respOK.StatusCode, http.StatusOK)
	}

	var okBody SuccessResponse
	if err := json.NewDecoder(respOK.Body).Decode(&okBody); err != nil {
		t.Fatalf("decode /ok: %v", err)
	}
	if okBody.Message != "Success" {
		t.Fatalf("message = %q, want %q", okBody.Message, "Success")
	}

	reqList := httptest.NewRequest(http.MethodGet, "/list", nil)
	respList, err := app.Test(reqList)
	if err != nil {
		t.Fatalf("GET /list failed: %v", err)
	}
	defer respList.Body.Close()

	var listBody PaginatedResponse
	if err := json.NewDecoder(respList.Body).Decode(&listBody); err != nil {
		t.Fatalf("decode /list: %v", err)
	}
	if listBody.Meta.Total != 21 || listBody.Meta.Page != 1 || listBody.Meta.Limit != 10 || listBody.Meta.TotalPages != 3 {
		t.Fatalf("unexpected meta: %+v", listBody.Meta)
	}
}

func TestErrorResponse(t *testing.T) {
	app := fiber.New()
	app.Get("/conflict", func(c fiber.Ctx) error {
		return Conflict(c, "INSUFFICIENT_STOCK", "Insufficient stock", fiber.Map{"product_id": 1})
	})

	req := httptest.NewRequest(http.MethodGet, "/conflict", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("GET /conflict failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusConflict)
	}

	var errBody ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode /conflict: %v", err)
	}
	if errBody.Error.Code != "INSUFFICIENT_STOCK" || errBody.Error.Message != "Insufficient stock" {
		t.Fatalf("unexpected error payload: %+v", errBody)
	}
}
