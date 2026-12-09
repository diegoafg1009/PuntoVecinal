package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/diegoafg1009/PuntoVecinal/backend/internal/auth/api"
	platformauth "github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/auth"
	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/httperror"
)

// maxBodyBytes caps the only body of the module, a ticket of 128 characters.
const maxBodyBytes = 1 << 10

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

// GetMe implements the getMe operation of the contract.
func (h *Handler) GetMe(ctx context.Context, _ api.GetMeRequestObject) (api.GetMeResponseObject, error) {
	caller, err := h.service.Me(ctx)
	if errors.Is(err, ErrNoCaller) {
		return api.GetMe401TextResponse("unauthorized"), nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetMe200JSONResponse{Id: caller.ID, IsAnonymous: caller.IsAnonymous}, nil
}

// CreateGuestTransfer implements the createGuestTransfer operation of the
// contract.
func (h *Handler) CreateGuestTransfer(ctx context.Context, _ api.CreateGuestTransferRequestObject) (api.CreateGuestTransferResponseObject, error) {
	transfer, err := h.service.CreateGuestTransfer(ctx)
	switch {
	case errors.Is(err, ErrNoCaller):
		return api.CreateGuestTransfer401TextResponse("unauthorized"), nil
	case errors.Is(err, ErrHasAccount):
		return api.CreateGuestTransfer403TextResponse(ErrHasAccount.Error()), nil
	case err != nil:
		return nil, err
	}
	return api.CreateGuestTransfer201JSONResponse{Ticket: transfer.Ticket, ExpiresAt: transfer.ExpiresAt}, nil
}

// ClaimGuestTransfer implements the claimGuestTransfer operation of the
// contract.
func (h *Handler) ClaimGuestTransfer(ctx context.Context, request api.ClaimGuestTransferRequestObject) (api.ClaimGuestTransferResponseObject, error) {
	if request.Body == nil {
		return api.ClaimGuestTransfer400TextResponse(ErrInvalidTicket.Error()), nil
	}
	err := h.service.ClaimGuestTransfer(ctx, request.Body.Ticket)
	switch {
	case errors.Is(err, ErrNoCaller):
		return api.ClaimGuestTransfer401TextResponse("unauthorized"), nil
	case errors.Is(err, ErrAnonymousCaller):
		return api.ClaimGuestTransfer403TextResponse(ErrAnonymousCaller.Error()), nil
	case errors.Is(err, ErrInvalidTicket):
		return api.ClaimGuestTransfer400TextResponse(ErrInvalidTicket.Error()), nil
	case errors.Is(err, ErrTransferNotFound):
		return api.ClaimGuestTransfer404TextResponse(ErrTransferNotFound.Error()), nil
	case err != nil:
		return nil, err
	}
	return api.ClaimGuestTransfer204Response{}, nil
}

// limitBody caps the request body so a large one cannot exhaust memory.
func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(w, r)
	})
}

// Register mounts the module routes on r, protected as the module's contract
// declares.
func Register(r chi.Router, verifier platformauth.RequestVerifier, repo Repository) error {
	spec, err := api.GetSpec()
	if err != nil {
		return err
	}
	strict := api.NewStrictHandlerWithOptions(NewHandler(NewService(repo)), nil, api.StrictHTTPServerOptions{
		ResponseErrorHandlerFunc: httperror.Handle,
	})
	api.HandlerWithOptions(strict, api.ChiServerOptions{
		BaseRouter:  r,
		Middlewares: []api.MiddlewareFunc{platformauth.Middleware(spec, verifier), limitBody},
	})
	return nil
}

var _ api.StrictServerInterface = (*Handler)(nil)
