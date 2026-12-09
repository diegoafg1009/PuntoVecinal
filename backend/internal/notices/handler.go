package notices

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/diegoafg1009/PuntoVecinal/backend/internal/notices/api"
	platformauth "github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/auth"
	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/httperror"
)

// maxBodyBytes caps the bodies of the module: a push subscription is the
// largest, under 3 KiB.
const maxBodyBytes = 8 << 10

const unauthorized = "unauthorized"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

// FollowReport implements the followReport operation of the contract.
func (h *Handler) FollowReport(ctx context.Context, req api.FollowReportRequestObject) (api.FollowReportResponseObject, error) {
	err := h.service.Follow(ctx, req.Id)
	switch {
	case errors.Is(err, ErrNoCaller):
		return api.FollowReport401TextResponse(unauthorized), nil
	case errors.Is(err, ErrNotFound):
		return api.FollowReport404TextResponse(ErrNotFound.Error()), nil
	case err != nil:
		return nil, err
	}
	return api.FollowReport204Response{}, nil
}

// UnfollowReport implements the unfollowReport operation of the contract.
func (h *Handler) UnfollowReport(ctx context.Context, req api.UnfollowReportRequestObject) (api.UnfollowReportResponseObject, error) {
	err := h.service.Unfollow(ctx, req.Id)
	switch {
	case errors.Is(err, ErrNoCaller):
		return api.UnfollowReport401TextResponse(unauthorized), nil
	case errors.Is(err, ErrNotFound):
		return api.UnfollowReport404TextResponse(ErrNotFound.Error()), nil
	case err != nil:
		return nil, err
	}
	return api.UnfollowReport204Response{}, nil
}

// ListNotices implements the listNotices operation of the contract.
func (h *Handler) ListNotices(ctx context.Context, req api.ListNoticesRequestObject) (api.ListNoticesResponseObject, error) {
	var in ListNoticesInput
	if req.Params.Cursor != nil {
		in.Cursor = *req.Params.Cursor
	}
	if req.Params.Limit != nil {
		in.Limit = *req.Params.Limit
		if in.Limit == 0 {
			// An explicit 0 is out of range, not "the default".
			in.Limit = -1
		}
	}
	page, err := h.service.ListNotices(ctx, in)
	switch {
	case errors.Is(err, ErrNoCaller):
		return api.ListNotices401TextResponse(unauthorized), nil
	case errors.Is(err, ErrAccountRequired):
		return api.ListNotices403TextResponse(err.Error()), nil
	case errors.Is(err, ErrInvalidCursor), errors.Is(err, ErrInvalidLimit):
		return api.ListNotices400TextResponse(err.Error()), nil
	case err != nil:
		return nil, err
	}

	items := make([]api.Notice, len(page.Items))
	for i, n := range page.Items {
		items[i] = api.Notice{
			Id:             n.ID,
			Kind:           api.NoticeKind(n.Kind),
			Report:         api.NoticeReport{Id: n.ReportID, Title: n.ReportTitle, Category: n.ReportCategory, Mine: n.ReportMine},
			Count:          n.Count,
			Status:         optionalStatus(n.Status),
			AuthorName:     optional(n.AuthorName),
			DistanceMeters: n.DistanceM,
			CreatedAt:      n.CreatedAt,
			UpdatedAt:      n.UpdatedAt,
			Read:           n.Read,
		}
	}
	return api.ListNotices200JSONResponse(api.NoticePage{
		Items:       items,
		UnreadCount: page.UnreadCount,
		NextCursor:  optional(page.NextCursor),
	}), nil
}

// MarkNoticeRead implements the markNoticeRead operation of the contract.
func (h *Handler) MarkNoticeRead(ctx context.Context, req api.MarkNoticeReadRequestObject) (api.MarkNoticeReadResponseObject, error) {
	err := h.service.MarkNoticeRead(ctx, req.Id)
	switch {
	case errors.Is(err, ErrNoCaller):
		return api.MarkNoticeRead401TextResponse(unauthorized), nil
	case errors.Is(err, ErrAccountRequired):
		return api.MarkNoticeRead403TextResponse(err.Error()), nil
	case errors.Is(err, ErrNotFound):
		return api.MarkNoticeRead404TextResponse(ErrNotFound.Error()), nil
	case err != nil:
		return nil, err
	}
	return api.MarkNoticeRead204Response{}, nil
}

// GetNotificationSettings implements the getNotificationSettings operation of
// the contract.
func (h *Handler) GetNotificationSettings(ctx context.Context, _ api.GetNotificationSettingsRequestObject) (api.GetNotificationSettingsResponseObject, error) {
	st, err := h.service.GetSettings(ctx)
	switch {
	case errors.Is(err, ErrNoCaller):
		return api.GetNotificationSettings401TextResponse(unauthorized), nil
	case errors.Is(err, ErrAccountRequired):
		return api.GetNotificationSettings403TextResponse(err.Error()), nil
	case err != nil:
		return nil, err
	}
	return api.GetNotificationSettings200JSONResponse(settingsBody(st)), nil
}

// UpdateNotificationSettings implements the updateNotificationSettings
// operation of the contract.
func (h *Handler) UpdateNotificationSettings(ctx context.Context, req api.UpdateNotificationSettingsRequestObject) (api.UpdateNotificationSettingsResponseObject, error) {
	var in SettingsUpdateDTO
	if req.Body != nil {
		in = SettingsUpdateDTO{
			EmailEnabled:   req.Body.EmailEnabled,
			WebPushEnabled: req.Body.WebPushEnabled,
			WebPushAsked:   req.Body.WebPushAsked,
			NearbyEnabled:  req.Body.NearbyEnabled,
		}
	}
	st, err := h.service.UpdateSettings(ctx, in)
	switch {
	case errors.Is(err, ErrNoCaller):
		return api.UpdateNotificationSettings401TextResponse(unauthorized), nil
	case errors.Is(err, ErrAccountRequired):
		return api.UpdateNotificationSettings403TextResponse(err.Error()), nil
	case errors.Is(err, ErrNothingToUpdate):
		return api.UpdateNotificationSettings400TextResponse(err.Error()), nil
	case err != nil:
		return nil, err
	}
	return api.UpdateNotificationSettings200JSONResponse(settingsBody(st)), nil
}

// SetZone implements the setZone operation of the contract.
func (h *Handler) SetZone(ctx context.Context, req api.SetZoneRequestObject) (api.SetZoneResponseObject, error) {
	if req.Body == nil {
		return api.SetZone400TextResponse(ErrInvalidLocation.Error()), nil
	}
	err := h.service.SetZone(ctx, LocationDTO{Latitude: req.Body.Latitude, Longitude: req.Body.Longitude})
	switch {
	case errors.Is(err, ErrNoCaller):
		return api.SetZone401TextResponse(unauthorized), nil
	case errors.Is(err, ErrAccountRequired):
		return api.SetZone403TextResponse(err.Error()), nil
	case errors.Is(err, ErrInvalidLocation):
		return api.SetZone400TextResponse(err.Error()), nil
	case err != nil:
		return nil, err
	}
	return api.SetZone204Response{}, nil
}

// ClearZone implements the clearZone operation of the contract.
func (h *Handler) ClearZone(ctx context.Context, _ api.ClearZoneRequestObject) (api.ClearZoneResponseObject, error) {
	err := h.service.ClearZone(ctx)
	switch {
	case errors.Is(err, ErrNoCaller):
		return api.ClearZone401TextResponse(unauthorized), nil
	case errors.Is(err, ErrAccountRequired):
		return api.ClearZone403TextResponse(err.Error()), nil
	case err != nil:
		return nil, err
	}
	return api.ClearZone204Response{}, nil
}

// AddPushSubscription implements the addPushSubscription operation of the
// contract.
func (h *Handler) AddPushSubscription(ctx context.Context, req api.AddPushSubscriptionRequestObject) (api.AddPushSubscriptionResponseObject, error) {
	if req.Body == nil {
		return api.AddPushSubscription400TextResponse(ErrInvalidSubscription.Error()), nil
	}
	err := h.service.AddPushSubscription(ctx, PushSubscriptionDTO{
		Endpoint: req.Body.Endpoint,
		P256dh:   req.Body.Keys.P256dh,
		Auth:     req.Body.Keys.Auth,
	})
	switch {
	case errors.Is(err, ErrNoCaller):
		return api.AddPushSubscription401TextResponse(unauthorized), nil
	case errors.Is(err, ErrAccountRequired):
		return api.AddPushSubscription403TextResponse(err.Error()), nil
	case errors.Is(err, ErrInvalidSubscription):
		return api.AddPushSubscription400TextResponse(err.Error()), nil
	case err != nil:
		return nil, err
	}
	return api.AddPushSubscription204Response{}, nil
}

// RemovePushSubscription implements the removePushSubscription operation of
// the contract.
func (h *Handler) RemovePushSubscription(ctx context.Context, req api.RemovePushSubscriptionRequestObject) (api.RemovePushSubscriptionResponseObject, error) {
	err := h.service.RemovePushSubscription(ctx, req.Params.Endpoint)
	switch {
	case errors.Is(err, ErrNoCaller):
		return api.RemovePushSubscription401TextResponse(unauthorized), nil
	case errors.Is(err, ErrAccountRequired):
		return api.RemovePushSubscription403TextResponse(err.Error()), nil
	case errors.Is(err, ErrInvalidSubscription):
		return api.RemovePushSubscription400TextResponse(err.Error()), nil
	case err != nil:
		return nil, err
	}
	return api.RemovePushSubscription204Response{}, nil
}

// UnsubscribeEmail implements the unsubscribeEmail operation of the contract.
// It is public: the signed token is the credential.
func (h *Handler) UnsubscribeEmail(ctx context.Context, req api.UnsubscribeEmailRequestObject) (api.UnsubscribeEmailResponseObject, error) {
	err := h.service.UnsubscribeEmail(ctx, req.Params.Token)
	switch {
	case errors.Is(err, ErrInvalidToken):
		return api.UnsubscribeEmail400TextResponse(ErrInvalidToken.Error()), nil
	case err != nil:
		return nil, err
	}
	return api.UnsubscribeEmail204Response{}, nil
}

func settingsBody(st SettingsDTO) api.NotificationSettings {
	body := api.NotificationSettings{
		EmailEnabled:   st.EmailEnabled,
		WebPushEnabled: st.WebPushEnabled,
		WebPushAsked:   st.WebPushAsked,
		NearbyEnabled:  st.NearbyEnabled,
		HasEmail:       st.HasEmail,
		WebPushKey:     optional(st.WebPushKey),
	}
	if st.Zone != nil {
		body.Zone = &api.Location{Latitude: st.Zone.Latitude, Longitude: st.Zone.Longitude}
	}
	return body
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func optionalStatus(s string) *api.ReportStatus {
	if s == "" {
		return nil
	}
	status := api.ReportStatus(s)
	return &status
}

// limitBody caps the request body so a large one cannot exhaust memory.
func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(w, r)
	})
}

// Register mounts the module routes on r, protected as the module's contract
// declares: every operation needs a valid token except unsubscribeEmail.
func Register(r chi.Router, verifier platformauth.RequestVerifier, repo Repository, opts Options) error {
	spec, err := api.GetSpec()
	if err != nil {
		return err
	}
	strict := api.NewStrictHandlerWithOptions(NewHandler(NewService(repo, opts)), nil, api.StrictHTTPServerOptions{
		ResponseErrorHandlerFunc: httperror.Handle,
	})
	api.HandlerWithOptions(strict, api.ChiServerOptions{
		BaseRouter:  r,
		Middlewares: []api.MiddlewareFunc{platformauth.Middleware(spec, verifier), limitBody},
	})
	return nil
}

var _ api.StrictServerInterface = (*Handler)(nil)
