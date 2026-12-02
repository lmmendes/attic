package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/lmmendes/attic/internal/domain"
)

// mockAssetRepo implements a minimal asset repository for testing
type mockAssetRepo struct {
	assets      map[uuid.UUID]*domain.Asset
	ListError   error
	GetError    error
	CreateError error
	UpdateError error
	DeleteError error
	LastFilter  domain.AssetFilter
}

func newMockAssetRepo() *mockAssetRepo {
	return &mockAssetRepo{
		assets: make(map[uuid.UUID]*domain.Asset),
	}
}

func (r *mockAssetRepo) addAsset(a *domain.Asset) {
	r.assets[a.ID] = a
}

func (r *mockAssetRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Asset, error) {
	if r.GetError != nil {
		return nil, r.GetError
	}
	return r.assets[id], nil
}

func (r *mockAssetRepo) GetByIDFull(_ context.Context, id uuid.UUID) (*domain.Asset, error) {
	if r.GetError != nil {
		return nil, r.GetError
	}
	return r.assets[id], nil
}

func (r *mockAssetRepo) List(_ context.Context, _ uuid.UUID, filter domain.AssetFilter, page domain.Pagination) ([]domain.Asset, int, error) {
	r.LastFilter = filter
	if r.ListError != nil {
		return nil, 0, r.ListError
	}
	assets := make([]domain.Asset, 0, len(r.assets))
	for _, a := range r.assets {
		assets = append(assets, *a)
	}
	total := len(assets)
	// Apply pagination
	start := page.Offset
	if start > len(assets) {
		start = len(assets)
	}
	end := start + page.Limit
	if end > len(assets) {
		end = len(assets)
	}
	return assets[start:end], total, nil
}

func (r *mockAssetRepo) Create(_ context.Context, a *domain.Asset) error {
	if r.CreateError != nil {
		return r.CreateError
	}
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	a.CreatedAt = time.Now().UTC()
	a.UpdatedAt = time.Now().UTC()
	r.assets[a.ID] = a
	return nil
}

func (r *mockAssetRepo) Update(_ context.Context, a *domain.Asset) error {
	if r.UpdateError != nil {
		return r.UpdateError
	}
	a.UpdatedAt = time.Now().UTC()
	r.assets[a.ID] = a
	return nil
}

func (r *mockAssetRepo) Delete(_ context.Context, id uuid.UUID) error {
	if r.DeleteError != nil {
		return r.DeleteError
	}
	delete(r.assets, id)
	return nil
}

func (r *mockAssetRepo) Search(_ context.Context, _ uuid.UUID, _ string, _ domain.Pagination) ([]domain.Asset, int, error) {
	return nil, 0, nil
}

func (r *mockAssetRepo) SetTags(_ context.Context, _ uuid.UUID, _ []uuid.UUID) error {
	return nil
}

func (r *mockAssetRepo) GetTotalValue(_ context.Context, _ uuid.UUID, filter domain.AssetFilter) (float64, error) {
	var total float64
	for _, a := range r.assets {
		if filter.LocationID != nil && (a.LocationID == nil || *a.LocationID != *filter.LocationID) {
			continue
		}
		if a.PurchasePrice != nil {
			total += *a.PurchasePrice * float64(a.Quantity)
		}
	}
	return total, nil
}

// testAssetHandler wraps asset handler logic for testing
type testAssetHandler struct {
	assetRepo *mockAssetRepo
	orgID     uuid.UUID
}

func newTestAssetHandler() *testAssetHandler {
	return &testAssetHandler{
		assetRepo: newMockAssetRepo(),
		orgID:     uuid.MustParse("00000000-0000-0000-0000-000000000001"),
	}
}

func (h *testAssetHandler) listAssets(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit := 20
	if l := q.Get("limit"); l != "" {
		if parsed, err := parseInt(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	offset := 0
	if o := q.Get("offset"); o != "" {
		if parsed, err := parseInt(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	filter := domain.AssetFilter{
		Query: q.Get("q"),
	}

	if catID := q.Get("category_id"); catID != "" {
		if catID == uncategorizedCategoryFilter {
			filter.Uncategorized = true
		} else if id, err := uuid.Parse(catID); err == nil {
			filter.CategoryID = &id
		}
	}

	page := domain.Pagination{Limit: limit, Offset: offset}
	assets, total, err := h.assetRepo.List(r.Context(), h.orgID, filter, page)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list assets")
		return
	}

	if assets == nil {
		assets = []domain.Asset{}
	}

	// Convert to AssetWithImageURL
	assetsWithURLs := make([]AssetWithImageURL, len(assets))
	for i, asset := range assets {
		assetsWithURLs[i] = AssetWithImageURL{Asset: asset}
	}

	writeJSON(w, http.StatusOK, AssetListResponse{
		Assets: assetsWithURLs,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	})
}

func (h *testAssetHandler) getAsset(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid asset ID")
		return
	}

	asset, err := h.assetRepo.GetByIDFull(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get asset")
		return
	}
	if asset == nil {
		writeError(w, http.StatusNotFound, "asset not found")
		return
	}

	writeJSON(w, http.StatusOK, asset)
}

func (h *testAssetHandler) createAsset(w http.ResponseWriter, r *http.Request) {
	var req CreateAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	var categoryID *uuid.UUID
	if req.CategoryID != nil && *req.CategoryID != "" {
		id, err := uuid.Parse(*req.CategoryID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid category_id")
			return
		}
		categoryID = &id
	}

	asset := &domain.Asset{
		OrganizationID: h.orgID,
		CategoryID:     categoryID,
		Name:           req.Name,
		Description:    req.Description,
		Quantity:       1,
		Attributes:     req.Attributes,
	}

	if req.Quantity != nil {
		if err := req.Quantity.validate(); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		asset.Quantity = int(*req.Quantity)
	}

	if req.LocationID != nil {
		if id, err := uuid.Parse(*req.LocationID); err == nil {
			asset.LocationID = &id
		}
	}
	if req.PurchasePrice != nil {
		asset.PurchasePrice = req.PurchasePrice
	}

	if err := h.assetRepo.Create(r.Context(), asset); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create asset")
		return
	}

	writeJSON(w, http.StatusCreated, asset)
}

func (h *testAssetHandler) updateAsset(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid asset ID")
		return
	}

	var req UpdateAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	asset, err := h.assetRepo.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get asset")
		return
	}
	if asset == nil {
		writeError(w, http.StatusNotFound, "asset not found")
		return
	}

	var categoryID *uuid.UUID
	if req.CategoryID != nil && *req.CategoryID != "" {
		id, err := uuid.Parse(*req.CategoryID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid category_id")
			return
		}
		categoryID = &id
	}

	asset.CategoryID = categoryID
	asset.Name = req.Name
	asset.Description = req.Description
	asset.Attributes = req.Attributes
	if categoryID == nil {
		asset.Attributes = nil
	}
	if req.Quantity != nil {
		if err := req.Quantity.validate(); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		asset.Quantity = int(*req.Quantity)
	}

	if err := h.assetRepo.Update(r.Context(), asset); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update asset")
		return
	}

	writeJSON(w, http.StatusOK, asset)
}

func (h *testAssetHandler) deleteAsset(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid asset ID")
		return
	}

	if err := h.assetRepo.Delete(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete asset")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *testAssetHandler) getAssetStats(w http.ResponseWriter, r *http.Request) {
	filter := domain.AssetFilter{}
	if locID := r.URL.Query().Get("location_id"); locID != "" {
		id, err := uuid.Parse(locID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid location ID")
			return
		}
		filter.LocationID = &id
	}

	totalValue, err := h.assetRepo.GetTotalValue(r.Context(), h.orgID, filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get asset stats")
		return
	}

	writeJSON(w, http.StatusOK, AssetStatsResponse{
		TotalValue: totalValue,
	})
}

func parseInt(s string) (int, error) {
	var n int
	err := json.Unmarshal([]byte(s), &n)
	return n, err
}

// Helper to create test router with chi URL params
func withChiURLParam(r *http.Request, key, value string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, value)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func createTestAsset(name string, categoryID uuid.UUID, price *float64) *domain.Asset {
	return &domain.Asset{
		ID:             uuid.New(),
		OrganizationID: uuid.MustParse("00000000-0000-0000-0000-000000000001"),
		CategoryID:     &categoryID,
		Name:           name,
		Quantity:       1,
		PurchasePrice:  price,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}
}

// Tests

func Test_ListAssets_EmptyList_ReturnsEmptyArray(t *testing.T) {
	h := newTestAssetHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/assets", nil)
	rec := httptest.NewRecorder()
	h.listAssets(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var resp AssetListResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp.Assets) != 0 {
		t.Errorf("expected empty array, got %d items", len(resp.Assets))
	}
	if resp.Total != 0 {
		t.Errorf("expected total 0, got %d", resp.Total)
	}
}

func Test_ListAssets_WithAssets_ReturnsAll(t *testing.T) {
	h := newTestAssetHandler()
	catID := uuid.New()
	h.assetRepo.addAsset(createTestAsset("Asset 1", catID, nil))
	h.assetRepo.addAsset(createTestAsset("Asset 2", catID, nil))
	h.assetRepo.addAsset(createTestAsset("Asset 3", catID, nil))

	req := httptest.NewRequest(http.MethodGet, "/api/assets", nil)
	rec := httptest.NewRecorder()
	h.listAssets(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var resp AssetListResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp.Assets) != 3 {
		t.Errorf("expected 3 assets, got %d", len(resp.Assets))
	}
	if resp.Total != 3 {
		t.Errorf("expected total 3, got %d", resp.Total)
	}
}

func Test_ListAssets_DefaultPagination(t *testing.T) {
	h := newTestAssetHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/assets", nil)
	rec := httptest.NewRecorder()
	h.listAssets(rec, req)

	var resp AssetListResponse
	json.NewDecoder(rec.Body).Decode(&resp)

	if resp.Limit != 20 {
		t.Errorf("expected default limit 20, got %d", resp.Limit)
	}
	if resp.Offset != 0 {
		t.Errorf("expected default offset 0, got %d", resp.Offset)
	}
}

func Test_ListAssets_UncategorizedFilter(t *testing.T) {
	h := newTestAssetHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/assets?category_id=uncategorized", nil)
	rec := httptest.NewRecorder()
	h.listAssets(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if !h.assetRepo.LastFilter.Uncategorized || h.assetRepo.LastFilter.CategoryID != nil {
		t.Fatalf("expected uncategorized filter, got %#v", h.assetRepo.LastFilter)
	}
}

func Test_GetAsset_ExistingAsset_ReturnsAsset(t *testing.T) {
	h := newTestAssetHandler()
	catID := uuid.New()
	asset := createTestAsset("My Asset", catID, nil)
	h.assetRepo.addAsset(asset)

	req := httptest.NewRequest(http.MethodGet, "/api/assets/"+asset.ID.String(), nil)
	req = withChiURLParam(req, "id", asset.ID.String())
	rec := httptest.NewRecorder()
	h.getAsset(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var resp domain.Asset
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Name != "My Asset" {
		t.Errorf("expected name 'My Asset', got '%s'", resp.Name)
	}
}

func Test_GetAsset_NonExistentAsset_ReturnsNotFound(t *testing.T) {
	h := newTestAssetHandler()

	nonExistentID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/assets/"+nonExistentID.String(), nil)
	req = withChiURLParam(req, "id", nonExistentID.String())
	rec := httptest.NewRecorder()
	h.getAsset(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rec.Code)
	}
}

func Test_GetAsset_InvalidID_ReturnsBadRequest(t *testing.T) {
	h := newTestAssetHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/assets/not-a-uuid", nil)
	req = withChiURLParam(req, "id", "not-a-uuid")
	rec := httptest.NewRecorder()
	h.getAsset(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func Test_CreateAsset_ValidRequest_ReturnsCreated(t *testing.T) {
	h := newTestAssetHandler()
	catID := uuid.New()

	body := strings.NewReader(`{
		"name": "New Asset",
		"category_id": "` + catID.String() + `",
		"quantity": 5
	}`)

	req := httptest.NewRequest(http.MethodPost, "/api/assets", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.createAsset(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d; body: %s", rec.Code, rec.Body.String())
	}

	var resp domain.Asset
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Name != "New Asset" {
		t.Errorf("expected name 'New Asset', got '%s'", resp.Name)
	}
	if resp.Quantity != 5 {
		t.Errorf("expected quantity 5, got %d", resp.Quantity)
	}
	if resp.ID == uuid.Nil {
		t.Error("expected ID to be generated")
	}
}

func Test_CreateAsset_MissingName_ReturnsBadRequest(t *testing.T) {
	h := newTestAssetHandler()
	catID := uuid.New()

	body := strings.NewReader(`{
		"category_id": "` + catID.String() + `"
	}`)

	req := httptest.NewRequest(http.MethodPost, "/api/assets", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.createAsset(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func Test_CreateAsset_MissingCategoryID_CreatesUncategorizedAsset(t *testing.T) {
	h := newTestAssetHandler()

	body := strings.NewReader(`{
		"name": "Asset without category"
	}`)

	req := httptest.NewRequest(http.MethodPost, "/api/assets", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.createAsset(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", rec.Code)
	}
	var resp domain.Asset
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp.CategoryID != nil {
		t.Errorf("expected category_id to be nil, got %s", *resp.CategoryID)
	}
}

func Test_CreateAsset_InvalidCategoryID_ReturnsBadRequest(t *testing.T) {
	h := newTestAssetHandler()

	body := strings.NewReader(`{
		"name": "Asset",
		"category_id": "not-a-uuid"
	}`)

	req := httptest.NewRequest(http.MethodPost, "/api/assets", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.createAsset(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func Test_CreateAsset_Quantity(t *testing.T) {
	for _, tt := range []struct {
		name     string
		field    string
		status   int
		quantity int
	}{
		{name: "omitted", status: http.StatusCreated, quantity: 1},
		{name: "zero", field: `,"quantity":0`, status: http.StatusCreated, quantity: 0},
		{name: "negative", field: `,"quantity":-1`, status: http.StatusBadRequest},
		{name: "fractional", field: `,"quantity":1.5`, status: http.StatusBadRequest},
		{name: "over maximum", field: `,"quantity":1000001`, status: http.StatusBadRequest},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestAssetHandler()
			body := strings.NewReader(`{"name":"Asset","category_id":"` + uuid.NewString() + `"` + tt.field + `}`)
			req := httptest.NewRequest(http.MethodPost, "/api/assets", body)
			rec := httptest.NewRecorder()
			h.createAsset(rec, req)
			if rec.Code != tt.status {
				t.Fatalf("got status %d, want %d: %s", rec.Code, tt.status, rec.Body)
			}
			if tt.status != http.StatusCreated {
				return
			}
			var asset domain.Asset
			if err := json.NewDecoder(rec.Body).Decode(&asset); err != nil {
				t.Fatal(err)
			}
			if asset.Quantity != tt.quantity {
				t.Errorf("got quantity %d, want %d", asset.Quantity, tt.quantity)
			}
		})
	}
}

func Test_CreateAsset_InvalidJSON_ReturnsBadRequest(t *testing.T) {
	h := newTestAssetHandler()

	body := strings.NewReader(`not json`)
	req := httptest.NewRequest(http.MethodPost, "/api/assets", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.createAsset(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func Test_UpdateAsset_ValidRequest_ReturnsUpdated(t *testing.T) {
	h := newTestAssetHandler()
	catID := uuid.New()
	asset := createTestAsset("Original Name", catID, nil)
	h.assetRepo.addAsset(asset)

	newCatID := uuid.New()
	body := strings.NewReader(`{
		"name": "Updated Name",
		"category_id": "` + newCatID.String() + `",
		"quantity": 10
	}`)

	req := httptest.NewRequest(http.MethodPut, "/api/assets/"+asset.ID.String(), body)
	req = withChiURLParam(req, "id", asset.ID.String())
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.updateAsset(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d; body: %s", rec.Code, rec.Body.String())
	}

	var resp domain.Asset
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp.Name != "Updated Name" {
		t.Errorf("expected name 'Updated Name', got '%s'", resp.Name)
	}
	if resp.Quantity != 10 {
		t.Errorf("expected quantity 10, got %d", resp.Quantity)
	}
}

func Test_UpdateAsset_MissingCategoryID_ClearsCategoryAndAttributes(t *testing.T) {
	h := newTestAssetHandler()
	catID := uuid.New()
	asset := createTestAsset("Categorized", catID, nil)
	asset.Attributes = json.RawMessage(`{"platform":"PS5"}`)
	h.assetRepo.addAsset(asset)

	body := strings.NewReader(`{"name":"Uncategorized","quantity":1}`)
	req := httptest.NewRequest(http.MethodPut, "/api/assets/"+asset.ID.String(), body)
	req = withChiURLParam(req, "id", asset.ID.String())
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.updateAsset(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d; body: %s", rec.Code, rec.Body.String())
	}
	if asset.CategoryID != nil {
		t.Errorf("expected category_id to be cleared, got %s", *asset.CategoryID)
	}
	if asset.Attributes != nil {
		t.Errorf("expected category attributes to be cleared, got %s", asset.Attributes)
	}
}

func Test_MissingRequiredCategoryAttributes_IncludesInheritedFields(t *testing.T) {
	category := &domain.Category{Attributes: []domain.CategoryAttribute{
		{
			Required:  true,
			Inherited: true,
			Attribute: &domain.Attribute{Name: "Vendor", Key: "vendor", DataType: domain.AttributeTypeString},
		},
		{
			Required:  true,
			Inherited: true,
			Attribute: &domain.Attribute{Name: "Refurbished", Key: "refurbished", DataType: domain.AttributeTypeBoolean},
		},
	}}

	missing, err := missingRequiredCategoryAttributes(category, json.RawMessage(`{"vendor":"  ","refurbished":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) != 1 || missing[0] != "Vendor" {
		t.Fatalf("missing attributes = %v; want [Vendor]", missing)
	}
}

func Test_UpdateAsset_NonExistentAsset_ReturnsNotFound(t *testing.T) {
	h := newTestAssetHandler()
	nonExistentID := uuid.New()
	catID := uuid.New()

	body := strings.NewReader(`{
		"name": "Updated",
		"category_id": "` + catID.String() + `"
	}`)

	req := httptest.NewRequest(http.MethodPut, "/api/assets/"+nonExistentID.String(), body)
	req = withChiURLParam(req, "id", nonExistentID.String())
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.updateAsset(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rec.Code)
	}
}

func Test_UpdateAsset_InvalidID_ReturnsBadRequest(t *testing.T) {
	h := newTestAssetHandler()

	req := httptest.NewRequest(http.MethodPut, "/api/assets/not-a-uuid", nil)
	req = withChiURLParam(req, "id", "not-a-uuid")
	rec := httptest.NewRecorder()
	h.updateAsset(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func Test_DeleteAsset_ExistingAsset_ReturnsNoContent(t *testing.T) {
	h := newTestAssetHandler()
	catID := uuid.New()
	asset := createTestAsset("To Delete", catID, nil)
	h.assetRepo.addAsset(asset)

	req := httptest.NewRequest(http.MethodDelete, "/api/assets/"+asset.ID.String(), nil)
	req = withChiURLParam(req, "id", asset.ID.String())
	rec := httptest.NewRecorder()
	h.deleteAsset(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("expected status 204, got %d", rec.Code)
	}

	// Verify asset is deleted
	if _, exists := h.assetRepo.assets[asset.ID]; exists {
		t.Error("expected asset to be deleted from repository")
	}
}

func Test_DeleteAsset_InvalidID_ReturnsBadRequest(t *testing.T) {
	h := newTestAssetHandler()

	req := httptest.NewRequest(http.MethodDelete, "/api/assets/not-a-uuid", nil)
	req = withChiURLParam(req, "id", "not-a-uuid")
	rec := httptest.NewRecorder()
	h.deleteAsset(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func Test_GetAssetStats_ReturnsCorrectTotalValue(t *testing.T) {
	h := newTestAssetHandler()
	catID := uuid.New()

	price1 := 100.50
	price2 := 200.75
	price3 := 50.25

	h.assetRepo.addAsset(createTestAsset("Asset 1", catID, &price1))
	h.assetRepo.addAsset(createTestAsset("Asset 2", catID, &price2))
	h.assetRepo.addAsset(createTestAsset("Asset 3", catID, &price3))
	h.assetRepo.addAsset(createTestAsset("Asset without price", catID, nil))

	req := httptest.NewRequest(http.MethodGet, "/api/assets/stats", nil)
	rec := httptest.NewRecorder()
	h.getAssetStats(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var resp AssetStatsResponse
	json.NewDecoder(rec.Body).Decode(&resp)

	expectedTotal := price1 + price2 + price3
	if resp.TotalValue != expectedTotal {
		t.Errorf("expected total value %.2f, got %.2f", expectedTotal, resp.TotalValue)
	}
}

func Test_GetAssetStats_NoAssets_ReturnsZero(t *testing.T) {
	h := newTestAssetHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/assets/stats", nil)
	rec := httptest.NewRecorder()
	h.getAssetStats(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var resp AssetStatsResponse
	json.NewDecoder(rec.Body).Decode(&resp)

	if resp.TotalValue != 0 {
		t.Errorf("expected total value 0, got %.2f", resp.TotalValue)
	}
}

func Test_GetAssetStats_FiltersByLocation(t *testing.T) {
	h := newTestAssetHandler()
	catID := uuid.New()
	selectedLocationID := uuid.New()
	otherLocationID := uuid.New()
	selectedPrice := 125.0
	otherPrice := 300.0

	selectedAsset := createTestAsset("Selected asset", catID, &selectedPrice)
	selectedAsset.LocationID = &selectedLocationID
	h.assetRepo.addAsset(selectedAsset)

	otherAsset := createTestAsset("Other asset", catID, &otherPrice)
	otherAsset.LocationID = &otherLocationID
	h.assetRepo.addAsset(otherAsset)

	req := httptest.NewRequest(http.MethodGet, "/api/assets/stats?location_id="+selectedLocationID.String(), nil)
	rec := httptest.NewRecorder()
	h.getAssetStats(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var resp AssetStatsResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.TotalValue != selectedPrice {
		t.Errorf("expected total value %.2f, got %.2f", selectedPrice, resp.TotalValue)
	}
}

func Test_GetAssetStats_InvalidLocation_ReturnsBadRequest(t *testing.T) {
	h := newTestAssetHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/assets/stats?location_id=not-a-uuid", nil)
	rec := httptest.NewRecorder()

	h.getAssetStats(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}
