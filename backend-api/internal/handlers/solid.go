package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/andreistefanciprian/yauli/backend-api/internal/store"
)

const eventTypeSolid = "solid"

// These values form the stored API vocabulary for a solids event.
type SolidServingMethod string

const (
	SolidServingMethodFruitFeeder SolidServingMethod = "fruit_feeder"
	SolidServingMethodPuree       SolidServingMethod = "puree"
	SolidServingMethodMashed      SolidServingMethod = "mashed"
	SolidServingMethodFingerFood  SolidServingMethod = "finger_food"
	SolidServingMethodOther       SolidServingMethod = "other"
)

func (m SolidServingMethod) Valid() bool {
	switch m {
	case SolidServingMethodFruitFeeder, SolidServingMethodPuree, SolidServingMethodMashed, SolidServingMethodFingerFood, SolidServingMethodOther:
		return true
	default:
		return false
	}
}

type SolidAmount string

const (
	SolidAmountTaste  SolidAmount = "taste"
	SolidAmountLittle SolidAmount = "little"
	SolidAmountSome   SolidAmount = "some"
	SolidAmountMost   SolidAmount = "most"
	SolidAmountAll    SolidAmount = "all"
)

func (a SolidAmount) Valid() bool {
	switch a {
	case "", SolidAmountTaste, SolidAmountLittle, SolidAmountSome, SolidAmountMost, SolidAmountAll:
		return true
	default:
		return false
	}
}

type SolidResponse string

const (
	SolidResponseLiked    SolidResponse = "liked"
	SolidResponseUnsure   SolidResponse = "unsure"
	SolidResponseDisliked SolidResponse = "disliked"
)

func (r SolidResponse) Valid() bool {
	switch r {
	case "", SolidResponseLiked, SolidResponseUnsure, SolidResponseDisliked:
		return true
	default:
		return false
	}
}

type createSolidRequest struct {
	Food          string `json:"food"`
	ServingMethod string `json:"serving_method"`
	Amount        string `json:"amount"`
	Response      string `json:"response"`
	FirstTime     bool   `json:"first_time"`
	Notes         string `json:"notes"`
	OccurredAt    string `json:"occurred_at"`
}

type solidResponse struct {
	ID            uuid.UUID          `json:"id"`
	BabyID        uuid.UUID          `json:"baby_id"`
	Food          string             `json:"food"`
	ServingMethod SolidServingMethod `json:"serving_method"`
	Amount        SolidAmount        `json:"amount,omitempty"`
	Response      SolidResponse      `json:"response,omitempty"`
	FirstTime     bool               `json:"first_time"`
	Notes         string             `json:"notes,omitempty"`
	OccurredAt    time.Time          `json:"occurred_at"`
	CreatedAt     time.Time          `json:"created_at"`
}

func (h *Handlers) CreateSolid(w http.ResponseWriter, r *http.Request) {
	// Validate and normalize here so every client stores the same attributes.
	var req createSolidRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	occurredAt, ok := parseOccurredAt(w, req.OccurredAt)
	if !ok {
		return
	}
	attributes, ok := solidEventAttributes(w, req.Food, SolidServingMethod(req.ServingMethod), SolidAmount(req.Amount), SolidResponse(req.Response), req.FirstTime, req.Notes)
	if !ok {
		return
	}
	createAndRespond(w, r, h, eventTypeSolid, attributes, occurredAt, solidFromEvent)
}

func solidEventAttributes(w http.ResponseWriter, food string, method SolidServingMethod, amount SolidAmount, response SolidResponse, firstTime bool, notes string) (map[string]any, bool) {
	food = strings.TrimSpace(food)
	if food == "" {
		writeError(w, http.StatusBadRequest, "food is required")
		return nil, false
	}
	if !method.Valid() {
		writeError(w, http.StatusBadRequest, "serving_method must be one of: fruit_feeder, puree, mashed, finger_food, other")
		return nil, false
	}
	if !amount.Valid() {
		writeError(w, http.StatusBadRequest, "amount must be one of: taste, little, some, most, all")
		return nil, false
	}
	if !response.Valid() {
		writeError(w, http.StatusBadRequest, "response must be one of: liked, unsure, disliked")
		return nil, false
	}

	attributes := map[string]any{"food": food, "serving_method": string(method)}
	if amount != "" {
		attributes["amount"] = string(amount)
	}
	if response != "" {
		attributes["response"] = string(response)
	}
	// Keep first_time as an opt-in tag: omit it unless the parent explicitly
	// marked this event as the baby's first taste of the food.
	if firstTime {
		attributes["first_time"] = true
	}
	if notes = strings.TrimSpace(notes); notes != "" {
		attributes["notes"] = notes
	}
	return attributes, true
}

func optionalSolidBool(w http.ResponseWriter, attributes map[string]any, key string) (bool, bool) {
	// Generic event updates arrive as map[string]any. A missing value is valid
	// for this optional tag, but a supplied value must be a JSON boolean.
	value, exists := attributes[key]
	if !exists || value == nil {
		return false, true
	}
	result, ok := value.(bool)
	if !ok {
		writeError(w, http.StatusBadRequest, key+" must be a boolean")
		return false, false
	}
	return result, true
}

func solidFromEvent(ev store.Event) solidResponse {
	// Convert the generic event record back into the typed Solids API response.
	firstTime, _ := ev.Attributes["first_time"].(bool)
	return solidResponse{
		ID: ev.ID, BabyID: ev.BabyID, Food: attributeString(ev.Attributes, "food"),
		ServingMethod: SolidServingMethod(attributeString(ev.Attributes, "serving_method")),
		Amount:        SolidAmount(attributeString(ev.Attributes, "amount")), Response: SolidResponse(attributeString(ev.Attributes, "response")),
		FirstTime: firstTime, Notes: attributeString(ev.Attributes, "notes"), OccurredAt: ev.OccurredAt, CreatedAt: ev.CreatedAt,
	}
}
