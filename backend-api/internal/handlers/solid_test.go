package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/andreistefanciprian/yauli/backend-api/internal/store"
)

type solidCreateStore struct {
	*aiReportFakeStore
	createdEventType  string
	createdAttributes map[string]any
	createdAt         time.Time
	updatedID         uuid.UUID
}

func (s *solidCreateStore) UpdateEvent(_ context.Context, _, _ uuid.UUID, id uuid.UUID, eventType string, attributes map[string]any, occurredAt time.Time) (store.Event, error) {
	s.updatedID = id
	s.createdEventType = eventType
	s.createdAttributes = attributes
	s.createdAt = occurredAt
	return store.Event{
		ID: id, BabyID: s.baby.ID, EventType: eventType,
		Attributes: attributes, OccurredAt: occurredAt, CreatedAt: occurredAt,
	}, nil
}

func (s *solidCreateStore) CreateEvent(_ context.Context, _, _ uuid.UUID, eventType string, attributes map[string]any, occurredAt time.Time) (store.Event, error) {
	s.createdEventType = eventType
	s.createdAttributes = attributes
	s.createdAt = occurredAt
	return store.Event{
		ID: uuid.New(), BabyID: s.baby.ID, EventType: eventType,
		Attributes: attributes, OccurredAt: occurredAt, CreatedAt: occurredAt,
	}, nil
}

func TestNormalizeSolidAttributes(t *testing.T) {
	attrs, ok := normalizeEventAttributes(httptest.NewRecorder(), eventTypeSolid, map[string]any{
		"food": "  Strawberry  ", "serving_method": "fruit_feeder", "amount": "little",
		"response": "liked", "first_time": true, "notes": "  Enjoyed it.  ",
	})
	if !ok {
		t.Fatal("normalizeEventAttributes rejected valid solids event")
	}
	if attrs["food"] != "Strawberry" || attrs["serving_method"] != "fruit_feeder" || attrs["amount"] != "little" || attrs["response"] != "liked" || attrs["first_time"] != true || attrs["notes"] != "Enjoyed it." {
		t.Fatalf("attributes = %#v", attrs)
	}
}

func TestNormalizeSolidAttributesRequiresFoodAndServingMethod(t *testing.T) {
	for _, attributes := range []map[string]any{
		{"serving_method": "mashed"},
		{"food": "Banana"},
		{"food": "Banana", "serving_method": "spoon"},
	} {
		if _, ok := normalizeEventAttributes(httptest.NewRecorder(), eventTypeSolid, attributes); ok {
			t.Fatalf("normalizeEventAttributes accepted %#v", attributes)
		}
	}
}

func TestNormalizeSolidAttributesRejectsInvalidOptionalValues(t *testing.T) {
	for _, attributes := range []map[string]any{
		{"food": "Oats", "serving_method": "puree", "amount": "bowl"},
		{"food": "Oats", "serving_method": "puree", "response": "loved"},
	} {
		if _, ok := normalizeEventAttributes(httptest.NewRecorder(), eventTypeSolid, attributes); ok {
			t.Fatalf("normalizeEventAttributes accepted %#v", attributes)
		}
	}
}

func TestNormalizeSolidAttributesRejectsNonBooleanFirstTime(t *testing.T) {
	recorder := httptest.NewRecorder()
	if _, ok := normalizeEventAttributes(recorder, eventTypeSolid, map[string]any{
		"food": "Oats", "serving_method": "puree", "first_time": "yes",
	}); ok {
		t.Fatal("normalizeEventAttributes accepted non-boolean first_time")
	}
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestCreateSolidStoresValidatedEvent(t *testing.T) {
	familyID := uuid.New()
	babyID := uuid.New()
	fake := &solidCreateStore{aiReportFakeStore: &aiReportFakeStore{baby: store.Baby{
		ID: babyID, FamilyID: familyID, Timezone: "Australia/Adelaide",
	}}}
	h := &Handlers{Store: fake}
	req := authenticatedAIReportRequest(t, familyID, `{
		"food":" Strawberry ",
		"serving_method":"fruit_feeder",
		"amount":"taste",
		"response":"liked",
		"first_time":true,
		"notes":" Enjoyed it ",
		"occurred_at":"2026-12-14T16:30:00+10:30"
	}`)
	req.Method = http.MethodPost
	recorder := httptest.NewRecorder()

	h.CreateSolid(recorder, req)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if fake.createdEventType != eventTypeSolid || fake.createdAttributes["food"] != "Strawberry" || fake.createdAttributes["first_time"] != true {
		t.Fatalf("created event = %q %#v", fake.createdEventType, fake.createdAttributes)
	}
	if fake.createdAt.Format(time.RFC3339) != "2026-12-14T16:30:00+10:30" {
		t.Fatalf("createdAt = %s", fake.createdAt.Format(time.RFC3339))
	}

	var response solidResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.ID == uuid.Nil || response.Food != "Strawberry" || !response.FirstTime || response.Amount != SolidAmountTaste || response.Response != SolidResponseLiked {
		t.Fatalf("response = %#v", response)
	}
}

func TestUpdateEventAcceptsValidatedSolidAttributes(t *testing.T) {
	familyID := uuid.New()
	babyID := uuid.New()
	eventID := uuid.New()
	fake := &solidCreateStore{aiReportFakeStore: &aiReportFakeStore{baby: store.Baby{
		ID: babyID, FamilyID: familyID, Timezone: "Australia/Adelaide",
	}}}
	h := &Handlers{Store: fake}
	req := authenticatedAIReportRequest(t, familyID, `{
		"event_type":"solid",
		"attributes":{"food":"Banana","serving_method":"mashed","amount":"some","response":"liked","first_time":true},
		"occurred_at":"2026-12-14T17:00:00+10:30"
	}`)
	req.Method = http.MethodPatch
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("id", eventID.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeContext))
	recorder := httptest.NewRecorder()

	h.UpdateEvent(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if fake.updatedID != eventID || fake.createdEventType != eventTypeSolid || fake.createdAttributes["amount"] != "some" || fake.createdAttributes["first_time"] != true {
		t.Fatalf("updated event = %s %q %#v", fake.updatedID, fake.createdEventType, fake.createdAttributes)
	}
}
