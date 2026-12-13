package handler

import (
	"context"
	"errors"

	pb "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/dto"
	profileerrors "github.com/lasagna67/mirea-match/backend/services/profile/internal/errors"
	"github.com/lasagna67/mirea-match/backend/services/profile/internal/service"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	pb.UnimplementedProfileServiceServer
	service service.Service
}

func NewHandler(profiles service.Service) *Handler {
	return &Handler{service: profiles}
}

func (h *Handler) GetOwnProfile(ctx context.Context, req *pb.GetOwnProfileRequest) (*pb.GetOwnProfileResponse, error) {
	if err := requireCaller(req.GetUserId()); err != nil {
		return nil, err
	}
	profile, err := h.service.GetOwnProfile(ctx, req.GetUserId())
	if err != nil {
		return nil, rpcError(err)
	}
	return &pb.GetOwnProfileResponse{Profile: toOwnProfile(profile)}, nil
}

func (h *Handler) GetPublicProfile(ctx context.Context, req *pb.GetPublicProfileRequest) (*pb.GetPublicProfileResponse, error) {
	if err := requireCaller(req.GetViewerId()); err != nil {
		return nil, err
	}
	if !validUUID(req.GetProfileUserId()) {
		return nil, status.Error(codes.InvalidArgument, "profile_user_id must be a UUID")
	}
	profile, err := h.service.GetPublicProfile(ctx, req.GetViewerId(), req.GetProfileUserId())
	if err != nil {
		return nil, rpcError(err)
	}
	return &pb.GetPublicProfileResponse{Profile: toPublicProfile(profile)}, nil
}

func (h *Handler) ReplaceOwnProfile(ctx context.Context, req *pb.ReplaceOwnProfileRequest) (*pb.ReplaceOwnProfileResponse, error) {
	if err := requireCaller(req.GetUserId()); err != nil {
		return nil, err
	}
	changes, err := fromProfileChanges(req.GetChanges())
	if err != nil {
		return nil, err
	}
	profile, created, err := h.service.ReplaceOwnProfile(ctx, req.GetUserId(), changes)
	if err != nil {
		return nil, rpcError(err)
	}
	return &pb.ReplaceOwnProfileResponse{Profile: toOwnProfile(profile), Created: created}, nil
}

func (h *Handler) UpdateOwnProfile(ctx context.Context, req *pb.UpdateOwnProfileRequest) (*pb.UpdateOwnProfileResponse, error) {
	if err := requireCaller(req.GetUserId()); err != nil {
		return nil, err
	}
	changes, err := fromProfileChanges(req.GetChanges())
	if err != nil {
		return nil, err
	}
	profile, err := h.service.UpdateOwnProfile(ctx, req.GetUserId(), changes)
	if err != nil {
		return nil, rpcError(err)
	}
	return &pb.UpdateOwnProfileResponse{Profile: toOwnProfile(profile)}, nil
}

func (h *Handler) UpdatePrivacy(ctx context.Context, req *pb.UpdatePrivacyRequest) (*pb.UpdatePrivacyResponse, error) {
	if err := requireCaller(req.GetUserId()); err != nil {
		return nil, err
	}
	input := req.GetChanges()
	if input == nil {
		return nil, status.Error(codes.InvalidArgument, "privacy changes are required")
	}
	privacy, err := h.service.UpdatePrivacy(ctx, req.GetUserId(), dto.PrivacyChanges{
		DiscoveryEnabled:  input.DiscoveryEnabled,
		ShowAcademicGroup: input.ShowAcademicGroup,
		ProfileAccess:     input.ProfileAccess,
	})
	if err != nil {
		return nil, rpcError(err)
	}
	return &pb.UpdatePrivacyResponse{Privacy: toPrivacy(privacy)}, nil
}

func (h *Handler) UploadAvatar(ctx context.Context, req *pb.UploadAvatarRequest) (*pb.UploadAvatarResponse, error) {
	if err := requireCaller(req.GetUserId()); err != nil {
		return nil, err
	}
	if req.Position != nil {
		if err := h.service.UploadPhoto(ctx, req.GetUserId(), int(req.GetPosition()), req.GetObjectKey()); err != nil {
			return nil, rpcError(err)
		}
		return &pb.UploadAvatarResponse{ObjectKey: req.GetObjectKey()}, nil
	}
	key, err := h.service.UploadAvatar(ctx, req.GetUserId(), req.GetObjectKey())
	if err != nil {
		return nil, rpcError(err)
	}
	return &pb.UploadAvatarResponse{ObjectKey: key}, nil
}

func (h *Handler) RemoveAvatar(ctx context.Context, req *pb.RemoveAvatarRequest) (*pb.RemoveAvatarResponse, error) {
	if err := requireCaller(req.GetUserId()); err != nil {
		return nil, err
	}
	if req.Position != nil {
		if err := h.service.RemovePhoto(ctx, req.GetUserId(), int(req.GetPosition())); err != nil {
			return nil, rpcError(err)
		}
		return &pb.RemoveAvatarResponse{}, nil
	}
	if err := h.service.RemoveAvatar(ctx, req.GetUserId()); err != nil {
		return nil, rpcError(err)
	}
	return &pb.RemoveAvatarResponse{}, nil
}

func (h *Handler) UploadResume(ctx context.Context, req *pb.UploadResumeRequest) (*pb.UploadResumeResponse, error) {
	if err := requireCaller(req.GetUserId()); err != nil {
		return nil, err
	}
	key, err := h.service.UploadResume(ctx, req.GetUserId(), req.GetObjectKey())
	if err != nil {
		return nil, rpcError(err)
	}
	return &pb.UploadResumeResponse{ObjectKey: key}, nil
}

func (h *Handler) RemoveResume(ctx context.Context, req *pb.RemoveResumeRequest) (*pb.RemoveResumeResponse, error) {
	if err := requireCaller(req.GetUserId()); err != nil {
		return nil, err
	}
	if err := h.service.RemoveResume(ctx, req.GetUserId()); err != nil {
		return nil, rpcError(err)
	}
	return &pb.RemoveResumeResponse{}, nil
}

func (h *Handler) ListCatalog(ctx context.Context, req *pb.ListCatalogRequest) (*pb.ListCatalogResponse, error) {
	if err := requireCaller(req.GetUserId()); err != nil {
		return nil, err
	}
	kind, err := fromCatalogKind(req.GetKind())
	if err != nil {
		return nil, err
	}
	page, err := h.service.ListCatalog(ctx, req.GetUserId(), kind, dto.CatalogQuery{
		Query:   req.GetQuery(),
		EventID: req.GetEventId(),
		Cursor:  req.GetCursor(),
		Limit:   int(req.GetLimit()),
		TagType: dto.TagType(req.GetTagType()),
	})
	if err != nil {
		return nil, rpcError(err)
	}
	return &pb.ListCatalogResponse{Items: toCatalogTerms(page.Items), NextCursor: page.NextCursor}, nil
}

func (h *Handler) CreateCatalogTerm(ctx context.Context, req *pb.CreateCatalogTermRequest) (*pb.CreateCatalogTermResponse, error) {
	if err := requireCaller(req.GetUserId()); err != nil {
		return nil, err
	}
	kind, err := fromCatalogKind(req.GetKind())
	if err != nil {
		return nil, err
	}
	term, created, err := h.service.CreateCatalogTerm(ctx, req.GetUserId(), req.GetRole(), kind, dto.CatalogTermInput{
		Title:   req.GetTitle(),
		Scope:   req.GetScope(),
		EventID: req.EventId,
		TagType: dto.TagType(req.GetTagType()),
	})
	if err != nil {
		return nil, rpcError(err)
	}
	return &pb.CreateCatalogTermResponse{Term: toCatalogTerm(term), Created: created}, nil
}

func requireCaller(id string) error {
	if id == "" {
		return status.Error(codes.Unauthenticated, "profile caller is required")
	}
	if !validUUID(id) {
		return status.Error(codes.InvalidArgument, "caller ID must be a UUID")
	}
	return nil
}

func rpcError(err error) error {
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	case errors.Is(err, profileerrors.ErrProfileNotFound):
		return status.Error(codes.NotFound, profileerrors.ErrProfileNotFound.Error())
	case errors.Is(err, profileerrors.ErrViewerRequired):
		return status.Error(codes.Unauthenticated, profileerrors.ErrViewerRequired.Error())
	case errors.Is(err, profileerrors.ErrCatalogAdminRequired):
		return status.Error(codes.PermissionDenied, profileerrors.ErrCatalogAdminRequired.Error())
	case errors.Is(err, profileerrors.ErrInvalidCatalogInput):
		return status.Error(codes.InvalidArgument, profileerrors.ErrInvalidCatalogInput.Error())
	case errors.Is(err, profileerrors.ErrInvalidPrivacyChanges):
		return status.Error(codes.InvalidArgument, profileerrors.ErrInvalidPrivacyChanges.Error())
	case errors.Is(err, profileerrors.ErrUnknownProfileTag):
		return invalidProfileField("tagIds", profileerrors.ErrUnknownProfileTag)
	case errors.Is(err, profileerrors.ErrUnknownProfileGoal):
		return invalidProfileField("goalIds", profileerrors.ErrUnknownProfileGoal)
	case errors.Is(err, profileerrors.ErrInvalidTelegram), errors.Is(err, profileerrors.ErrInvalidPortfolioURL):
		violations := &errdetails.BadRequest{}
		if errors.Is(err, profileerrors.ErrInvalidTelegram) {
			violations.FieldViolations = append(violations.FieldViolations, &errdetails.BadRequest_FieldViolation{Field: "telegram"})
		}
		if errors.Is(err, profileerrors.ErrInvalidPortfolioURL) {
			violations.FieldViolations = append(violations.FieldViolations, &errdetails.BadRequest_FieldViolation{Field: "portfolioUrl"})
		}
		base := status.New(codes.InvalidArgument, "invalid profile contacts")
		withDetails, detailErr := base.WithDetails(violations)
		if detailErr != nil {
			return base.Err()
		}
		return withDetails.Err()
	case errors.Is(err, profileerrors.ErrInvalidAvatarLink):
		return status.Error(codes.InvalidArgument, profileerrors.ErrInvalidAvatarLink.Error())
	case errors.Is(err, profileerrors.ErrInvalidProfilePhoto):
		return status.Error(codes.InvalidArgument, profileerrors.ErrInvalidProfilePhoto.Error())
	case errors.Is(err, profileerrors.ErrPhotoPositionUnavailable), errors.Is(err, profileerrors.ErrPhotoObjectChanged):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, profileerrors.ErrInvalidPhotoSize), errors.Is(err, profileerrors.ErrInvalidPhotoFormat):
		invalid := status.New(codes.InvalidArgument, "invalid photo")
		details, detailErr := invalid.WithDetails(&errdetails.BadRequest{
			FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: "objectKey", Description: err.Error()}},
		})
		if detailErr != nil {
			return invalid.Err()
		}
		return details.Err()
	case errors.Is(err, profileerrors.ErrInvalidResumeLink):
		return status.Error(codes.InvalidArgument, profileerrors.ErrInvalidResumeLink.Error())
	case errors.Is(err, profileerrors.ErrInvalidMediaObjectKey):
		return status.Error(codes.InvalidArgument, profileerrors.ErrInvalidMediaObjectKey.Error())
	case errors.Is(err, profileerrors.ErrMediaObjectNotFound):
		return status.Error(codes.NotFound, profileerrors.ErrMediaObjectNotFound.Error())
	case errors.Is(err, profileerrors.ErrAvatarStorageUnavailable):
		return status.Error(codes.Unavailable, profileerrors.ErrAvatarStorageUnavailable.Error())
	case errors.Is(err, profileerrors.ErrDatabaseUnavailable):
		return status.Error(codes.Unavailable, profileerrors.ErrDatabaseUnavailable.Error())
	case errors.Is(err, profileerrors.ErrMatchCheckUnavailable):
		return status.Error(codes.Unavailable, profileerrors.ErrMatchCheckUnavailable.Error())
	default:
		return status.Error(codes.Internal, "profile operation failed")
	}
}

func invalidProfileField(field string, err error) error {
	base := status.New(codes.InvalidArgument, err.Error())
	withDetails, detailErr := base.WithDetails(&errdetails.BadRequest{
		FieldViolations: []*errdetails.BadRequest_FieldViolation{{Field: field}},
	})
	if detailErr != nil {
		return base.Err()
	}
	return withDetails.Err()
}
