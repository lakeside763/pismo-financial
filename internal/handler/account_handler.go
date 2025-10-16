package handler

import (
	"encoding/json"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/lakeside763/pismo/internal/model"
	"github.com/lakeside763/pismo/internal/service"
	"github.com/lakeside763/pismo/pkg/logger"
	"github.com/lakeside763/pismo/pkg/util"
)

type AccountHandler struct {
	service *service.AccountService
}

func NewAccountHandler(service *service.AccountService) *AccountHandler {
	return &AccountHandler{
		service: service,
	}
}

func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	logger.Log.Infof("%s %s - CreateAccount", r.Method, r.URL.Path)

	var req model.AccountRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Validate document number
	if err := util.ValidateDocumentNumber(req.DocumentNumber); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	account, err := h.service.CreateAccount(req.DocumentNumber)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := model.AccountResponse{
		AccountID:      account.AccountID,
		DocumentNumber: account.DocumentNumber,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	logger.Log.Infof("%s %s - GetAccount", r.Method, r.URL.Path)

	accountIDStr := ps.ByName("accountId")
	accountID, err := util.ParseAndValidateAccountID(accountIDStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	account, err := h.service.GetAccount(accountID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	resp := model.AccountResponse{
		AccountID:      account.AccountID,
		DocumentNumber: account.DocumentNumber,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
